package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/bailicode/baili-desk/internal/httpx"
	"github.com/bailicode/baili-desk/internal/music"
	"github.com/bailicode/baili-desk/internal/music/dlna"
	"github.com/bailicode/baili-desk/internal/music/streamproxy"
)

// 音乐模块 DLNA 投屏绑定结构。
//
// 字段统一 snake_case，与 Wails 生成的 TS 绑定一致。这里只暴露设备名与
// 播放状态，音频地址、曲库凭证等敏感信息不越过绑定边界。

// MusicDLNADevice 局域网内发现的 DLNA 渲染设备（小爱音箱等）。
type MusicDLNADevice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Host string `json:"host"`
}

// MusicDLNADevicesResult 设备搜索结果。
// Reason: ok / empty / unavailable。
type MusicDLNADevicesResult struct {
	Devices []MusicDLNADevice `json:"devices"`
	Reason  string            `json:"reason"`
	Message string            `json:"message"`
}

// MusicDLNAResult 投屏控制结果，前端据此更新界面或给出恢复动作。
// Reason: ok / empty / no_devices / not_casting / device_not_found /
// stream_unreachable / playback_stalled / logged_out / credential_invalid /
// track_unavailable / unavailable。
type MusicDLNAResult struct {
	OK              bool   `json:"ok"`
	Reason          string `json:"reason"`
	Message         string `json:"message"`
	DeviceID        string `json:"device_id"`
	DeviceName      string `json:"device_name"`
	TrackID         string `json:"track_id"`
	Volume          int    `json:"volume"`
	TransportState  string `json:"transport_state"`
	TransportStatus string `json:"transport_status"`
	PositionSec     int    `json:"position_sec"`
	DurationSec     int    `json:"duration_sec"`
}

// MusicDLNAStatus 当前投屏会话状态，供播放器条定时同步进度。
type MusicDLNAStatus struct {
	Active          bool   `json:"active"`
	DeviceID        string `json:"device_id"`
	DeviceName      string `json:"device_name"`
	TrackID         string `json:"track_id"`
	Volume          int    `json:"volume"`
	TransportState  string `json:"transport_state"`
	TransportStatus string `json:"transport_status"`
	PositionSec     int    `json:"position_sec"`
	DurationSec     int    `json:"duration_sec"`
}

const (
	musicDLNAReasonNoDevices         = "no_devices"
	musicDLNAReasonNotCasting        = "not_casting"
	musicDLNAReasonDeviceMissing     = "device_not_found"
	musicDLNAReasonStreamUnreachable = "stream_unreachable"
	musicDLNAReasonPlaybackStalled   = "playback_stalled"

	dlnaDirectProbeTimeout = 2 * time.Second
	dlnaCastTimeout        = 12 * time.Second
)

// musicDLNAErrReason 把 DLNA 领域错误映射成前端可理解的原因码。
func musicDLNAErrReason(err error) string {
	switch {
	case errors.Is(err, dlna.ErrNoDevices):
		return musicDLNAReasonNoDevices
	case errors.Is(err, dlna.ErrNotCasting):
		return musicDLNAReasonNotCasting
	case errors.Is(err, dlna.ErrDeviceNotFound):
		return musicDLNAReasonDeviceMissing
	case errors.Is(err, dlna.ErrStreamUnreachable):
		return musicDLNAReasonStreamUnreachable
	case errors.Is(err, dlna.ErrPlaybackStalled):
		return musicDLNAReasonPlaybackStalled
	default:
		return musicReasonUnavailable
	}
}

// musicDLNAFail 构造一条失败结果，统一文案与原因码。
func musicDLNAFail(reason string, err error) MusicDLNAResult {
	message := musicMessageFromReason(reason)
	if err != nil && reason == musicReasonUnavailable {
		// 只使用自己包装过的简短文案，不把底层网络异常原文抛给用户。
		message = "投屏设备暂不可用，请确认音箱在线后重试"
	}
	return MusicDLNAResult{Reason: reason, Message: message}
}

// musicDLNAOK 把设备状态映射为成功结果。
func musicDLNAOK(status dlna.Status, message string) MusicDLNAResult {
	return MusicDLNAResult{
		OK:              true,
		Reason:          musicReasonOK,
		Message:         message,
		DeviceID:        status.DeviceID,
		DeviceName:      status.DeviceName,
		TrackID:         status.TrackID,
		Volume:          status.Volume,
		TransportState:  status.TransportState,
		TransportStatus: status.TransportStatus,
		PositionSec:     status.PositionSec,
		DurationSec:     status.DurationSec,
	}
}

func cleanDLNAMime(raw, rawURL string) string {
	mime := strings.ToLower(strings.TrimSpace(raw))
	if idx := strings.IndexByte(mime, ';'); idx >= 0 {
		mime = strings.TrimSpace(mime[:idx])
	}
	if mime != "" && mime != "application/octet-stream" {
		return mime
	}
	switch streamproxy.AudioExtension(rawURL) {
	case ".flac":
		return "audio/flac"
	case ".m4a":
		return "audio/mp4"
	case ".ogg":
		return "audio/ogg"
	case ".wav":
		return "audio/wav"
	default:
		return "audio/mpeg"
	}
}

func hasKnownAudioExt(rawURL string) bool {
	path := strings.ToLower(rawURL)
	if idx := strings.IndexByte(path, '?'); idx >= 0 {
		path = path[:idx]
	}
	for _, ext := range []string{".mp3", ".flac", ".m4a", ".ogg", ".wav"} {
		if strings.HasSuffix(path, ext) {
			return true
		}
	}
	return false
}

var (
	dlnaProbeTransportOnce sync.Once
	dlnaProbeTransport     *http.Transport
)

func getDLNAProbeTransport() *http.Transport {
	dlnaProbeTransportOnce.Do(func() {
		tr := httpx.DefaultTransport().Clone()
		tr.Proxy = nil
		tr.MaxIdleConnsPerHost = 4
		tr.IdleConnTimeout = 30 * time.Second
		dlnaProbeTransport = tr
	})
	return dlnaProbeTransport
}

// probeDirectDLNAURL 探测 HTTP 音频直链在无 Referer/Cookie 条件下是否可被音箱直接拉取。
func probeDirectDLNAURL(ctx context.Context, rawURL string) (bool, string) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme != "http" || u.Hostname() == "" {
		return false, ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" {
		return false, ""
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return false, ""
	}

	probeCtx, cancel := context.WithTimeout(ctx, dlnaDirectProbeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false, ""
	}
	req.Header.Set("Range", "bytes=0-0")
	req.Header.Set("User-Agent", "Lavf/58.76.100")

	client := &http.Client{Timeout: dlnaDirectProbeTimeout, Transport: getDLNAProbeTransport()}

	resp, err := client.Do(req)
	if err != nil {
		return false, ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return false, ""
	}
	ct := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))
	if idx := strings.IndexByte(ct, ';'); idx >= 0 {
		ct = strings.TrimSpace(ct[:idx])
	}
	if strings.HasPrefix(ct, "audio/") || ct == "application/octet-stream" || (ct == "" && hasKnownAudioExt(rawURL)) {
		return true, cleanDLNAMime(ct, rawURL)
	}
	return false, ""
}

// MusicDLNADevices 搜索局域网内的 DLNA 渲染设备（SSDP）。
func (a *App) MusicDLNADevices() MusicDLNADevicesResult {
	out := MusicDLNADevicesResult{Devices: []MusicDLNADevice{}}
	renderer := a.ensureMusicDLNA()
	if renderer == nil {
		out.Reason = musicReasonUnavailable
		out.Message = musicMessageFromReason(musicReasonUnavailable)
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	devices, err := dlna.Discover(ctx, a.log)
	if err != nil {
		out.Reason = musicDLNAErrReason(err)
		out.Message = err.Error()
		return out
	}
	// 缓存设备：后续 Cast 只用 ID 定位，前端不回传控制地址。
	renderer.SetDevices(devices)
	for _, dev := range devices {
		out.Devices = append(out.Devices, MusicDLNADevice{ID: dev.ID, Name: dev.Name, Host: dev.Host})
	}
	out.Reason = musicReasonOK
	out.Message = fmt.Sprintf("发现 %d 台设备", len(out.Devices))
	return out
}

// MusicDLNACast 把当前曲目投到指定设备并开始播放。
//
// 优先探测上游 HTTP 直链（无 Referer 即可播放时绕过本机防火墙入站限制）；
// 直链不可用或被拒播时自动回退到本地音频转发端点，并检查音箱是否真正连入与开播。
// 凭证与真实音频地址绝不越过绑定边界。
func (a *App) MusicDLNACast(deviceID, trackID string) MusicDLNAResult {
	renderer := a.ensureMusicDLNA()
	if renderer == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if strings.TrimSpace(deviceID) == "" {
		return musicDLNAFail(musicDLNAReasonDeviceMissing, dlna.ErrDeviceNotFound)
	}
	if strings.TrimSpace(trackID) == "" {
		return musicDLNAFail(musicReasonTrackUnavailable, music.ErrTrackUnavailable)
	}
	credential, reason := a.loadMusicCredentialForBinding()
	if reason != "" {
		return musicDLNAFail(reason, nil)
	}

	dev, ok := renderer.DeviceByID(deviceID)
	if !ok {
		// 设备列表可能已过期（音箱重启换 UDN 或离开网络），重试一次搜索。
		search := a.MusicDLNADevices()
		if search.Reason != musicReasonOK {
			return musicDLNAFail(musicDLNAReasonDeviceMissing, dlna.ErrDeviceNotFound)
		}
		dev, ok = renderer.DeviceByID(deviceID)
		if !ok {
			return musicDLNAFail(musicDLNAReasonDeviceMissing, dlna.ErrDeviceNotFound)
		}
	}

	var playURL *music.PlayURL
	proxy := a.ensureMusicStreamProxy()
	if cat := a.ensureMusicCatalog(); cat != nil {
		reqCtx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
		resolved, err := cat.GetPlayURL(reqCtx, credential, trackID)
		cancel()
		if err != nil {
			r := musicReasonFromErr(err)
			a.log.Warn().Err(err).Str("track_id", trackID).Msg("DLNA 解析播放地址失败")
			return musicDLNAFail(r, err)
		}
		playURL = resolved
		if proxy != nil && playURL != nil {
			proxy.CachePlayURL(trackID, playURL)
		}
	}

	var upstreamURL string
	meta := dlna.TrackMeta{Title: "Track " + trackID}
	if playURL != nil {
		upstreamURL = playURL.URL
		if playURL.Duration > 0 {
			meta.DurationSec = playURL.Duration / 1000
		}
		meta.MimeType = cleanDLNAMime("", upstreamURL)
	}

	// 尝试 1：无 Referer 可直连的 HTTP 音频地址（规避 Windows 公用网络防火墙拦截入站）。
	if upstreamURL != "" {
		probeFn := a.dlnaDirectProbe
		if probeFn == nil {
			probeFn = probeDirectDLNAURL
		}
		if directOK, mime := probeFn(context.Background(), upstreamURL); directOK {
			if mime != "" {
				meta.MimeType = mime
			}
			castCtx, cancel := context.WithTimeout(context.Background(), dlnaCastTimeout)
			err := renderer.PlayWithMeta(castCtx, dev, trackID, upstreamURL, meta, nil)
			cancel()
			if err == nil {
				if proxy != nil {
					proxy.StopDLNASession()
				}
				a.log.Info().
					Str("device_id", dev.ID).
					Str("device_name", dev.Name).
					Str("track_id", trackID).
					Str("mode", "direct").
					Msg("DLNA 投屏已启动")
				return musicDLNAOK(renderer.Status(context.Background()), "已投屏到 "+dev.Name)
			}
			a.log.Warn().Err(err).Str("device_id", deviceID).Str("track_id", trackID).Msg("DLNA 直链投屏失败，回退本地转发")
		}
	}

	// 尝试 2：回退到按需开启的局域网音频转发端点（带 128-bit 一次性令牌与 IP/曲目白名单），并检查音箱是否真正拉流与开播。
	if proxy == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	ext := streamproxy.AudioExtension(upstreamURL)
	proxyURL, startErr := proxy.StartDLNASession(dev.Host, trackID, ext)
	if startErr != nil {
		return MusicDLNAResult{
			Reason:  musicReasonUnavailable,
			Message: "无法获取本机局域网地址，请确认音箱与电脑处于同一网络后重试",
		}
	}
	base := proxyURL
	if parsed, pErr := url.Parse(proxyURL); pErr == nil && parsed.Host != "" {
		base = parsed.Scheme + "://" + parsed.Host
	}
	castStart := time.Now()
	castCtx, cancel := context.WithTimeout(context.Background(), dlnaCastTimeout)
	err := renderer.PlayWithMeta(castCtx, dev, trackID, proxyURL, meta, func() bool {
		return proxy.HasLANHit(trackID, castStart)
	})
	cancel()
	if err != nil {
		proxy.StopDLNASession()
		a.log.Warn().Err(err).Str("device_id", deviceID).Str("track_id", trackID).Str("mode", "proxy").Msg("DLNA 投屏失败")
		if errors.Is(err, dlna.ErrStreamUnreachable) {
			return MusicDLNAResult{
				OK:     false,
				Reason: musicDLNAReasonStreamUnreachable,
				Message: fmt.Sprintf(
					"音箱无法连接到本机音频地址（%s），可能被 Windows 防火墙拦截（当前网络若为「公用网络」会默认阻止入站）。请在 Windows 防火墙中允许本应用访问「专用和公用网络」，或将当前网络切换为「专用网络」后重试。",
					base,
				),
			}
		}
		if errors.Is(err, dlna.ErrPlaybackStalled) {
			return MusicDLNAResult{
				OK:      false,
				Reason:  musicDLNAReasonPlaybackStalled,
				Message: "音箱已收到曲目但未开始播放，请换一首曲目或检查音箱 DLNA 状态后重试",
			}
		}
		return musicDLNAFail(musicReasonUnavailable, err)
	}
	a.log.Info().
		Str("device_id", dev.ID).
		Str("device_name", dev.Name).
		Str("track_id", trackID).
		Str("mode", "proxy").
		Msg("DLNA 投屏已启动")
	return musicDLNAOK(renderer.Status(context.Background()), "已投屏到 "+dev.Name)
}

// MusicDLNAControl 遥控当前设备：action 取 play / pause / stop。
func (a *App) MusicDLNAControl(action string) MusicDLNAResult {
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if err := a.musicDLNA.Control(context.Background(), action); err != nil {
		a.log.Warn().Err(err).Str("action", action).Msg("DLNA 遥控失败")
		return musicDLNAFail(musicDLNAErrReason(err), err)
	}
	status := a.musicDLNA.Status(context.Background())
	message := "已发送控制指令"
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "play":
		message = "已继续播放"
	case "pause":
		message = "已暂停"
	case "stop":
		message = "已停止播放"
	}
	return musicDLNAOK(status, message)
}

// MusicDLNASetVolume 设置音箱音量（0-100）。
func (a *App) MusicDLNASetVolume(volume int) MusicDLNAResult {
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if err := a.musicDLNA.SetVolume(context.Background(), volume); err != nil {
		a.log.Warn().Err(err).Int("volume", volume).Msg("设置 DLNA 音量失败")
		return musicDLNAFail(musicDLNAErrReason(err), err)
	}
	return musicDLNAOK(a.musicDLNA.Status(context.Background()), "音量已更新")
}

// MusicDLNASeek 让音箱跳转到指定秒数。
func (a *App) MusicDLNASeek(seconds int) MusicDLNAResult {
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if err := a.musicDLNA.Seek(context.Background(), seconds); err != nil {
		a.log.Warn().Err(err).Int("seconds", seconds).Msg("DLNA 跳转进度失败")
		return musicDLNAFail(musicDLNAErrReason(err), err)
	}
	return musicDLNAOK(a.musicDLNA.Status(context.Background()), "进度已更新")
}

// MusicDLNAStatus 读取当前投屏状态（含设备上报的播放位置与总时长）。
func (a *App) MusicDLNAStatus() MusicDLNAStatus {
	if a.musicDLNA == nil {
		return MusicDLNAStatus{}
	}
	st := a.musicDLNA.Status(context.Background())
	return MusicDLNAStatus{
		Active:          st.Active,
		DeviceID:        st.DeviceID,
		DeviceName:      st.DeviceName,
		TrackID:         st.TrackID,
		Volume:          st.Volume,
		TransportState:  st.TransportState,
		TransportStatus: st.TransportStatus,
		PositionSec:     st.PositionSec,
		DurationSec:     st.DurationSec,
	}
}

// MusicDLNADisconnect 停止音箱播放并结束投屏会话。
func (a *App) MusicDLNADisconnect() MusicDLNAResult {
	if a.musicStreamProxy != nil {
		a.musicStreamProxy.StopDLNASession()
	}
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if err := a.musicDLNA.Disconnect(context.Background()); err != nil {
		a.log.Warn().Err(err).Msg("结束 DLNA 投屏失败")
		return musicDLNAFail(musicDLNAErrReason(err), err)
	}
	return MusicDLNAResult{OK: true, Reason: musicReasonOK, Message: "已结束投屏"}
}

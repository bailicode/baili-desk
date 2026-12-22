package dlna

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

const (
	defaultVerifyTimeout  = 4 * time.Second
	defaultVerifyInterval = 300 * time.Millisecond
)

// PlayCheck 用于在验证设备是否真正开播时判断本机音频转发端点是否收到过音箱请求。
type PlayCheck func() bool

// Renderer 持有最近一次发现的设备与当前投屏会话。
//
// Wails 绑定可能被前端连续触发（切歌 / 拖动音量），因此所有会话字段都在
// mutex 下读写；网络调用不使用锁，避免慢设备阻塞其它读取。
type Renderer struct {
	log            zerolog.Logger
	soap           *soapClient
	verifyTimeout  time.Duration
	verifyInterval time.Duration
	mu             sync.Mutex
	devices        []Device
	active         *session
}

type session struct {
	device          Device
	trackID         string
	mediaURL        string
	volume          int
	transport       string
	transportStatus string
	positionSec     int
	durationSec     int
}

// NewRenderer 创建投屏控制器。
func NewRenderer(log zerolog.Logger) *Renderer {
	return &Renderer{
		log:            log,
		soap:           newSOAPClient(log),
		verifyTimeout:  defaultVerifyTimeout,
		verifyInterval: defaultVerifyInterval,
	}
}

// SetDevices 缓存一次搜索结果，供按 ID 投屏时取回控制地址。
func (r *Renderer) SetDevices(devices []Device) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.devices = append([]Device(nil), devices...)
}

// Devices 返回最近一次搜索到的设备副本。
func (r *Renderer) Devices() []Device {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Device(nil), r.devices...)
}

// DeviceByID 按 ID 查找设备。
func (r *Renderer) DeviceByID(id string) (Device, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, d := range r.devices {
		if d.ID == id {
			return d, true
		}
	}
	return Device{}, false
}

// Play 把 mediaURL 推给设备并开始播放，成功后建立投屏会话。
// mediaURL 必须是设备可访问的地址（不能是 127.0.0.1）。
func (r *Renderer) Play(ctx context.Context, dev Device, trackID, mediaURL string) error {
	return r.PlayWithMeta(ctx, dev, trackID, mediaURL, TrackMeta{}, nil)
}

// PlayWithMeta 携带 DIDL-Lite 元数据推送地址，并在 Play 后短时轮询确认设备是否真的开播。
// streamHit 非空时，若设备卡在 STOPPED/TRANSITIONING 且从未请求过本机转发端点，返回 ErrStreamUnreachable。
func (r *Renderer) PlayWithMeta(ctx context.Context, dev Device, trackID, mediaURL string, meta TrackMeta, streamHit PlayCheck) error {
	if strings.TrimSpace(mediaURL) == "" {
		return errors.New("局域网音频地址不可用，请检查网络连接后重试")
	}
	// 先尝试停止设备旧状态，缓解小爱等音箱内部状态机卡死导致 SetAVTransportURI/Play 不生效。
	stopCtx, stopCancel := context.WithTimeout(ctx, 2*time.Second)
	_ = r.soap.stop(stopCtx, dev)
	stopCancel()

	uriCtx, uriCancel := context.WithTimeout(ctx, soapTimeout)
	err := r.soap.setAVTransportURI(uriCtx, dev, mediaURL, meta)
	uriCancel()
	if err != nil {
		return fmt.Errorf("推送播放地址失败：%w", err)
	}

	playCtx, playCancel := context.WithTimeout(ctx, soapTimeout)
	err = r.soap.play(playCtx, dev)
	playCancel()
	if err != nil {
		return fmt.Errorf("启动设备播放失败：%w", err)
	}

	state, status, pos, err := r.verifyStarted(ctx, dev, streamHit)
	if err != nil {
		r.mu.Lock()
		r.active = nil
		r.mu.Unlock()
		return err
	}

	volume := 50
	volCtx, volCancel := context.WithTimeout(ctx, 2*time.Second)
	if v, volErr := r.soap.volume(volCtx, dev); volErr == nil {
		volume = v
	}
	volCancel()

	dur := pos.DurationSec
	if dur == 0 && meta.DurationSec > 0 {
		dur = meta.DurationSec
	}
	r.mu.Lock()
	r.active = &session{
		device:          dev,
		trackID:         trackID,
		mediaURL:        mediaURL,
		volume:          volume,
		transport:       state,
		transportStatus: status,
		positionSec:     pos.PositionSec,
		durationSec:     dur,
	}
	r.mu.Unlock()
	return nil
}

// verifyStarted 在 Play 返回后短时轮询设备状态，区分正常开播、缓冲中、防火墙拦截与设备拒播。
func (r *Renderer) verifyStarted(ctx context.Context, dev Device, streamHit PlayCheck) (string, string, positionSnapshot, error) {
	timeout := r.verifyTimeout
	if timeout <= 0 {
		timeout = defaultVerifyTimeout
	}
	interval := r.verifyInterval
	if interval <= 0 {
		interval = defaultVerifyInterval
	}
	start := time.Now()
	deadline := start.Add(timeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	minStoppedWait := 1500 * time.Millisecond
	if half := timeout / 2; half < minStoppedWait {
		minStoppedWait = half
	}

	classifyFailure := func() error {
		if streamHit != nil && !streamHit() {
			return ErrStreamUnreachable
		}
		return ErrPlaybackStalled
	}

	var (
		anyPollOK    bool
		stoppedCount int
		lastState    string
		lastStatus   string
		lastPos      positionSnapshot
	)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}
		pollTimeout := 2 * time.Second
		if remaining < pollTimeout {
			pollTimeout = remaining
		}
		tiCtx, tiCancel := context.WithTimeout(ctx, pollTimeout)
		state, status, tiErr := r.soap.transportInfo(tiCtx, dev)
		tiCancel()
		if tiErr == nil {
			anyPollOK = true
			if state != "" {
				lastState = state
			}
			if status != "" {
				lastStatus = status
			}
		}

		piCtx, piCancel := context.WithTimeout(ctx, pollTimeout)
		pos, piErr := r.soap.positionInfo(piCtx, dev)
		piCancel()
		if piErr == nil {
			anyPollOK = true
			lastPos = pos
		}

		if strings.EqualFold(lastStatus, "ERROR_OCCURRED") {
			return "", lastStatus, lastPos, classifyFailure()
		}
		if lastState == "PLAYING" || (lastPos.HasPosition && lastPos.PositionSec > 0) || lastPos.DurationSec > 0 {
			if lastState == "" {
				lastState = "PLAYING"
			}
			return lastState, lastStatus, lastPos, nil
		}
		if lastState == "STOPPED" || lastState == "NO_MEDIA_PRESENT" {
			stoppedCount++
			if stoppedCount >= 3 && time.Since(start) >= minStoppedWait {
				return "", lastStatus, lastPos, classifyFailure()
			}
		}

		if !time.Now().Before(deadline) || ctx.Err() != nil {
			break
		}
		wait := interval
		if left := time.Until(deadline); left < wait {
			wait = left
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
		if ctx.Err() != nil {
			break
		}
	}

	if !anyPollOK {
		return "PLAYING", "", lastPos, nil
	}
	if lastState == "STOPPED" || lastState == "NO_MEDIA_PRESENT" {
		return "", lastStatus, lastPos, classifyFailure()
	}
	if lastState == "TRANSITIONING" && streamHit != nil && !streamHit() {
		return "", lastStatus, lastPos, ErrStreamUnreachable
	}
	if lastState == "" {
		lastState = "PLAYING"
	}
	return lastState, lastStatus, lastPos, nil
}

// Control 对当前设备执行 play / pause / stop。
func (r *Renderer) Control(ctx context.Context, action string) error {
	s := r.current()
	if s == nil {
		return ErrNotCasting
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	var (
		err   error
		state string
	)
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "play":
		err = r.soap.play(ctx, s.device)
		state = "PLAYING"
	case "pause":
		err = r.soap.pause(ctx, s.device)
		state = "PAUSED_PLAYBACK"
	case "stop":
		err = r.soap.stop(ctx, s.device)
		state = "STOPPED"
	default:
		return fmt.Errorf("不支持的投屏操作：%s", action)
	}
	if err != nil {
		return err
	}
	r.mu.Lock()
	s.transport = state
	r.mu.Unlock()
	return nil
}

// SetVolume 设置设备音量（0-100）。
func (r *Renderer) SetVolume(ctx context.Context, volume int) error {
	s := r.current()
	if s == nil {
		return ErrNotCasting
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	if err := r.soap.setVolume(ctx, s.device, volume); err != nil {
		return err
	}
	if volume < 0 {
		volume = 0
	}
	if volume > 100 {
		volume = 100
	}
	r.mu.Lock()
	s.volume = volume
	r.mu.Unlock()
	return nil
}

// Seek 跳转到指定秒数。
func (r *Renderer) Seek(ctx context.Context, seconds int) error {
	s := r.current()
	if s == nil {
		return ErrNotCasting
	}
	if seconds < 0 {
		seconds = 0
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	if err := r.soap.seek(ctx, s.device, seconds); err != nil {
		return err
	}
	r.mu.Lock()
	s.positionSec = seconds
	r.mu.Unlock()
	return nil
}

// Disconnect 停止设备播放并清除会话。
func (r *Renderer) Disconnect(ctx context.Context) error {
	s := r.current()
	if s == nil {
		return ErrNotCasting
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	err := r.soap.stop(ctx, s.device)
	r.mu.Lock()
	r.active = nil
	r.mu.Unlock()
	return err
}

// Status 返回当前会话状态，并从设备补读播放状态、进度与总时长。
// 读取失败时保留上次已知进度与时长，避免设备短暂失联导致进度条归零。
func (r *Renderer) Status(ctx context.Context) Status {
	s := r.current()
	if s == nil {
		return Status{}
	}
	r.mu.Lock()
	state := s.transport
	transportStatus := s.transportStatus
	position := s.positionSec
	duration := s.durationSec
	dev := s.device
	r.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	if st, stStatus, err := r.soap.transportInfo(ctx, dev); err == nil {
		if st != "" {
			state = st
		}
		if stStatus != "" {
			transportStatus = stStatus
		}
	}
	if pos, err := r.soap.positionInfo(ctx, dev); err == nil {
		if pos.HasPosition {
			position = pos.PositionSec
		}
		if pos.DurationSec > 0 {
			duration = pos.DurationSec
		}
	}
	r.mu.Lock()
	s.transport = state
	s.transportStatus = transportStatus
	s.positionSec = position
	s.durationSec = duration
	volume, trackID, mediaURL := s.volume, s.trackID, s.mediaURL
	device := s.device
	r.mu.Unlock()
	return Status{
		Active:          true,
		DeviceID:        device.ID,
		DeviceName:      device.Name,
		TrackID:         trackID,
		MediaURL:        mediaURL,
		Volume:          volume,
		TransportState:  state,
		TransportStatus: transportStatus,
		PositionSec:     position,
		DurationSec:     duration,
	}
}

// current 返回当前会话指针；调用方只能读取不可变字段或自行加锁修改。
func (r *Renderer) current() *session {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active
}

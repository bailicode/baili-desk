package dlna

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
)

// soapArg 表示按 UPnP 规范顺序排列的单个 SOAP 参数。
type soapArg struct {
	name  string
	value string
}

// positionSnapshot 封装 GetPositionInfo 返回的播放进度与总时长信息。
type positionSnapshot struct {
	PositionSec int
	HasPosition bool
	DurationSec int
	TrackURI    string
}

var (
	// errRelTimeUnavailable 表示设备返回了 NOT_IMPLEMENTED / UNKNOWN 等占位时间值。
	errRelTimeUnavailable = errors.New("时间字段不可用")
	relTimeFracRE         = regexp.MustCompile(`^\d+(?:/\d+)?$`)
	upnpErrorCodeRE       = regexp.MustCompile(`(?is)<(?:[a-z0-9]+:)?errorCode[^>]*>(.*?)</(?:[a-z0-9]+:)?errorCode>`)
	upnpErrorDescRE       = regexp.MustCompile(`(?is)<(?:[a-z0-9]+:)?errorDescription[^>]*>(.*?)</(?:[a-z0-9]+:)?errorDescription>`)
)

// soapClient 是一台设备 UPnP 服务的轻量 SOAP 控制客户端。
type soapClient struct {
	client *http.Client
	log    zerolog.Logger
}

func newSOAPClient(log zerolog.Logger) *soapClient {
	return &soapClient{
		client: newDirectHTTPClient(soapTimeout),
		log:    log,
	}
}

// call 发送一条 SOAP 动作并把响应 Body 里的叶子节点映射为 名称 -> 文本。
// 参数严格按 UPnP 规范顺序输出（如 InstanceID 在前）；设备返回 SOAP Fault 时
// 优先提取 UPnP 错误码/描述再回退 faultstring，不把原始 XML 泄漏给前端。
func (c *soapClient) call(ctx context.Context, controlURL, serviceType, action string, args []soapArg) (map[string]string, error) {
	if controlURL == "" {
		return nil, fmt.Errorf("设备缺少 %s 控制地址", action)
	}
	if _, err := validateDeviceURL(controlURL, nil); err != nil {
		return nil, fmt.Errorf("拒绝非法 DLNA 控制地址: %w", err)
	}
	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="utf-8"?>`)
	body.WriteString(`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body>`)
	fmt.Fprintf(&body, `<u:%s xmlns:u="%s">`, action, xmlEscape(serviceType))
	for _, arg := range args {
		fmt.Fprintf(&body, `<%s>%s</%s>`, arg.name, xmlEscape(arg.value), arg.name)
	}
	fmt.Fprintf(&body, `</u:%s></s:Body></s:Envelope>`, action)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, controlURL, strings.NewReader(body.String()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPACTION", fmt.Sprintf(`"%s#%s"`, serviceType, action))
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if strings.Contains(string(raw), "Fault") {
		if msg := soapFaultMessage(raw); msg != "" {
			return nil, fmt.Errorf("设备返回错误：%s", msg)
		}
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("设备拒绝请求（HTTP %d）", resp.StatusCode)
	}
	return parseSOAPResult(raw), nil
}

// xmlEscape 转义 SOAP 参数中的特殊字符。
func xmlEscape(s string) string {
	var b bytes.Buffer
	if err := xml.EscapeText(&b, []byte(s)); err != nil {
		return s
	}
	return b.String()
}

var faultMessageRE = regexp.MustCompile(`(?is)<(?:[a-z0-9]+:)?faultstring[^>]*>(.*?)</(?:[a-z0-9]+:)?faultstring>`)

func soapFaultMessage(body []byte) string {
	var errCode, errDesc string
	if m := upnpErrorCodeRE.FindSubmatch(body); len(m) >= 2 {
		errCode = strings.TrimSpace(string(m[1]))
	}
	if m := upnpErrorDescRE.FindSubmatch(body); len(m) >= 2 {
		errDesc = strings.TrimSpace(string(m[1]))
	}
	switch {
	case errCode != "" && errDesc != "":
		return fmt.Sprintf("UPnP %s: %s", errCode, errDesc)
	case errCode != "":
		return fmt.Sprintf("UPnP %s", errCode)
	case errDesc != "":
		return errDesc
	}
	m := faultMessageRE.FindSubmatch(body)
	if len(m) >= 2 {
		if s := strings.TrimSpace(string(m[1])); s != "" {
			return s
		}
	}
	if strings.Contains(string(body), "Fault") {
		return "未知 SOAP 错误"
	}
	return ""
}

// normalizeAudioMime 清洗并归一化音频 MIME 类型（去除 charset 等附加参数）。
func normalizeAudioMime(mimeType, mediaURL string) string {
	cleaned := strings.ToLower(strings.TrimSpace(mimeType))
	if idx := strings.IndexByte(cleaned, ';'); idx >= 0 {
		cleaned = strings.TrimSpace(cleaned[:idx])
	}
	if cleaned != "" && cleaned != "application/octet-stream" {
		return cleaned
	}
	path := strings.ToLower(mediaURL)
	if idx := strings.IndexByte(path, '?'); idx >= 0 {
		path = path[:idx]
	}
	switch {
	case strings.HasSuffix(path, ".flac") || strings.Contains(path, ".flac"):
		return "audio/flac"
	case strings.HasSuffix(path, ".m4a") || strings.Contains(path, ".m4a"):
		return "audio/mp4"
	case strings.HasSuffix(path, ".ogg") || strings.Contains(path, ".ogg"):
		return "audio/ogg"
	case strings.HasSuffix(path, ".wav") || strings.Contains(path, ".wav"):
		return "audio/wav"
	default:
		return "audio/mpeg"
	}
}

// buildDIDLLite 生成最小合规的 DIDL-Lite 元数据 XML，供 GUPnP 等渲染器识别音频类型与时长。
func buildDIDLLite(mediaURL string, meta TrackMeta) string {
	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = "BailiDesk Audio"
	}
	mime := normalizeAudioMime(meta.MimeType, mediaURL)
	protocolInfo := fmt.Sprintf("http-get:*:%s:DLNA.ORG_OP=01;DLNA.ORG_CI=0;DLNA.ORG_FLAGS=01700000000000000000000000000000", mime)

	var b strings.Builder
	b.WriteString(`<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/">`)
	b.WriteString(`<item id="0" parentID="-1" restricted="1">`)
	fmt.Fprintf(&b, `<dc:title>%s</dc:title>`, xmlEscape(title))
	if artist := strings.TrimSpace(meta.Artist); artist != "" {
		fmt.Fprintf(&b, `<upnp:artist>%s</upnp:artist>`, xmlEscape(artist))
	}
	if album := strings.TrimSpace(meta.Album); album != "" {
		fmt.Fprintf(&b, `<upnp:album>%s</upnp:album>`, xmlEscape(album))
	}
	if cover := strings.TrimSpace(meta.CoverURL); cover != "" {
		fmt.Fprintf(&b, `<upnp:albumArtURI>%s</upnp:albumArtURI>`, xmlEscape(cover))
	}
	b.WriteString(`<upnp:class>object.item.audioItem.musicTrack</upnp:class>`)
	fmt.Fprintf(&b, `<res protocolInfo="%s"`, xmlEscape(protocolInfo))
	if meta.DurationSec > 0 {
		fmt.Fprintf(&b, ` duration="%s"`, formatRelTime(meta.DurationSec))
	}
	fmt.Fprintf(&b, `>%s</res>`, xmlEscape(mediaURL))
	b.WriteString(`</item></DIDL-Lite>`)
	return b.String()
}

// parseSOAPResult 把 SOAP Body 下所有叶子元素的文本收集为 map（按本地名）。
// 用栈顶跟踪当前元素而不是 DecodeElement：后者会连同子元素一起消费，
// 导致 u:Response 这类包装节点覆盖掉真正的结果字段。
func parseSOAPResult(body []byte) map[string]string {
	out := make(map[string]string)
	dec := xml.NewDecoder(bytes.NewReader(body))
	stack := make([]string, 0, 4)
	for {
		token, err := dec.Token()
		if err != nil {
			break
		}
		switch v := token.(type) {
		case xml.StartElement:
			stack = append(stack, v.Name.Local)
		case xml.CharData:
			if len(stack) == 0 {
				continue
			}
			name := stack[len(stack)-1]
			if name == "Envelope" || name == "Body" {
				continue
			}
			out[name] += strings.TrimSpace(string(v))
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return out
}

// --- AVTransport 动作 ---

func (c *soapClient) setAVTransportURI(ctx context.Context, dev Device, uri string, meta TrackMeta) error {
	didl := buildDIDLLite(uri, meta)
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "SetAVTransportURI", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
		{name: "CurrentURI", value: uri},
		{name: "CurrentURIMetaData", value: didl},
	})
	if err == nil {
		return nil
	}
	// 部分老固件拒绝 DIDL-Lite 元数据，回退为空元数据重试一次。
	if ctx.Err() != nil {
		return err
	}
	c.log.Debug().Err(err).Str("device", dev.Name).Msg("携带 DIDL-Lite 设置投屏地址失败，回退为空元数据重试")
	_, retryErr := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "SetAVTransportURI", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
		{name: "CurrentURI", value: uri},
		{name: "CurrentURIMetaData", value: ""},
	})
	if retryErr != nil {
		return retryErr
	}
	return nil
}

func (c *soapClient) play(ctx context.Context, dev Device) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "Play", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
		{name: "Speed", value: "1"},
	})
	return err
}

func (c *soapClient) pause(ctx context.Context, dev Device) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "Pause", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
	})
	return err
}

func (c *soapClient) stop(ctx context.Context, dev Device) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "Stop", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
	})
	return err
}

func (c *soapClient) seek(ctx context.Context, dev Device, seconds int) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "Seek", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
		{name: "Unit", value: "REL_TIME"},
		{name: "Target", value: formatRelTime(seconds)},
	})
	return err
}

func (c *soapClient) transportInfo(ctx context.Context, dev Device) (string, string, error) {
	out, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "GetTransportInfo", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
	})
	if err != nil {
		return "", "", err
	}
	return strings.TrimSpace(out["CurrentTransportState"]), strings.TrimSpace(out["CurrentTransportStatus"]), nil
}

// positionInfo 读取设备当前播放位置与总时长（秒）。小爱音箱返回的 RelTime 形如 00:01:23。
func (c *soapClient) positionInfo(ctx context.Context, dev Device) (positionSnapshot, error) {
	out, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "GetPositionInfo", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
	})
	if err != nil {
		return positionSnapshot{}, err
	}
	snap := positionSnapshot{
		TrackURI: strings.TrimSpace(out["TrackURI"]),
	}
	if sec, err := parseRelTime(out["RelTime"]); err == nil {
		snap.PositionSec = sec
		snap.HasPosition = true
	}
	if dur, err := parseRelTime(out["TrackDuration"]); err == nil && dur > 0 {
		snap.DurationSec = dur
	}
	return snap, nil
}

// --- RenderingControl 动作 ---

func (c *soapClient) setVolume(ctx context.Context, dev Device, volume int) error {
	if volume < 0 {
		volume = 0
	}
	if volume > 100 {
		volume = 100
	}
	_, err := c.call(ctx, dev.RenderingControlURL, renderingControlServiceType, "SetVolume", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
		{name: "Channel", value: "Master"},
		{name: "DesiredVolume", value: strconv.Itoa(volume)},
	})
	return err
}

func (c *soapClient) volume(ctx context.Context, dev Device) (int, error) {
	out, err := c.call(ctx, dev.RenderingControlURL, renderingControlServiceType, "GetVolume", []soapArg{
		{name: "InstanceID", value: transportInstanceID},
		{name: "Channel", value: "Master"},
	})
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(out["CurrentVolume"])
	if err != nil {
		return 0, err
	}
	return n, nil
}

// formatRelTime 把秒数格式化为 UPnP 的 HH:MM:SS。
func formatRelTime(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

// parseRelTime 解析 HH:MM:SS（兼容不足两段、小数秒以及 NOT_IMPLEMENTED / UNKNOWN 占位值）。
func parseRelTime(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		// 部分设备在未开始播放时返回空 RelTime，按 0 秒处理更稳妥。
		return 0, nil
	}
	switch strings.ToUpper(value) {
	case "NOT_IMPLEMENTED", "UNKNOWN", "--:--:--":
		return 0, errRelTimeUnavailable
	}
	parts := strings.Split(value, ":")
	if len(parts) == 0 || len(parts) > 3 {
		return 0, fmt.Errorf("无效的时间格式：%q", value)
	}
	lastIdx := len(parts) - 1
	if dot := strings.IndexByte(parts[lastIdx], '.'); dot >= 0 {
		frac := parts[lastIdx][dot+1:]
		if !relTimeFracRE.MatchString(frac) {
			return 0, fmt.Errorf("无效的时间格式：%q", value)
		}
		parts[lastIdx] = parts[lastIdx][:dot]
	}
	total := 0
	for _, p := range parts {
		if p == "" {
			return 0, fmt.Errorf("无效的时间格式：%q", value)
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("无效的时间格式：%q", value)
		}
		total = total*60 + n
	}
	return total, nil
}

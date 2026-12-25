// Package dlna 提供 DLNA/UPnP 投屏能力。
//
// 工作台作为 UPnP 控制点：通过 SSDP 发现局域网内的 MediaRenderer（小爱音箱
// 等设备），读取设备描述拿到 AVTransport / RenderingControl 的控制地址，再把
// 本地音频转发端点的局域网地址推给设备播放。设备自己拉取音频流，工作台只发
// 控制指令，因此切歌、暂停、音量与进度都可以像普通播放器一样遥控。
//
// 本包不依赖任何第三方 UPnP 库：只用标准库实现 SSDP 与 SOAP，避免引入新的
// CGO 或网络依赖，也便于用 httptest 替身覆盖协议交互。
package dlna

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// AVTransport 服务负责「播什么」与播放状态。
	avTransportServiceType = "urn:schemas-upnp-org:service:AVTransport:1"
	// RenderingControl 服务负责音量等渲染参数。
	renderingControlServiceType = "urn:schemas-upnp-org:service:RenderingControl:1"
	// 只发现音频渲染器；小爱音箱在 DLNA 下以该类型对外宣告。
	mediaRendererSearchTarget = "urn:schemas-upnp-org:device:MediaRenderer:1"
	// 单实例设备；小爱音箱与绝大多数 MediaRenderer 都只暴露实例 0。
	transportInstanceID = "0"
)

const (
	// SSDP 搜索与设备描述读取的超时。家用局域网内 3 秒已足够收到响应。
	discoverTimeout = 3 * time.Second
	// 单次 SOAP 控制调用的超时，避免设备离线时卡住 Wails 绑定线程。
	soapTimeout = 5 * time.Second
)

// Device 是一台已解析的 DLNA 渲染设备，字段供 App 绑定层映射为前端视图。
type Device struct {
	// ID 取设备 UDN，稳定且可用于前端选择；UDN 缺失时回退为描述地址。
	ID       string `json:"id"`
	Name     string `json:"name"`
	UDN      string `json:"udn"`
	Location string `json:"location"`
	// Host 是控制地址所在的主机，用于挑选正确的本机局域网出口 IP。
	Host                  string `json:"host"`
	AVTransportControlURL string `json:"av_transport_control_url"`
	RenderingControlURL   string `json:"rendering_control_url"`
}

// TrackMeta 描述推送给 DLNA 设备的曲目元信息，用于构建 DIDL-Lite XML。
type TrackMeta struct {
	Title       string
	Artist      string
	Album       string
	CoverURL    string
	DurationSec int
	MimeType    string
}

// Status 是当前投屏会话的状态快照。
type Status struct {
	Active          bool
	DeviceID        string
	DeviceName      string
	TrackID         string
	MediaURL        string
	Volume          int
	TransportState  string
	TransportStatus string
	PositionSec     int
	DurationSec     int
}

var (
	directTransportOnce   sync.Once
	sharedDirectTransport *http.Transport

	// allowLoopbackForTest lets unit tests in package dlna hit httptest servers
	// on 127.0.0.1 while production strictly restricts UPnP/SSDP to private LAN IPs.
	allowLoopbackForTest bool
)

func getDirectTransport() *http.Transport {
	directTransportOnce.Do(func() {
		var transport *http.Transport
		if dt, ok := http.DefaultTransport.(*http.Transport); ok && dt != nil {
			transport = dt.Clone()
		} else {
			transport = &http.Transport{}
		}
		transport.Proxy = nil
		transport.MaxIdleConnsPerHost = 4
		transport.IdleConnTimeout = 30 * time.Second
		sharedDirectTransport = transport
	})
	return sharedDirectTransport
}

// AllowLoopbackForTest permits loopback httptest endpoints strictly for Go unit
// tests across packages and returns a restore function. Never call in production code.
func AllowLoopbackForTest() func() {
	prev := allowLoopbackForTest
	allowLoopbackForTest = true
	return func() { allowLoopbackForTest = prev }
}

// isPrivateLANIP returns true only for RFC1918/ULA private or non-metadata link-local unicast IPs.
func isPrivateLANIP(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() || ip.IsLinkLocalMulticast() {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		// Explicitly reject cloud instance metadata address.
		if ip4[0] == 169 && ip4[1] == 254 && ip4[2] == 169 && ip4[3] == 254 {
			return false
		}
	}
	return ip.IsPrivate() || ip.IsLinkLocalUnicast()
}

// validateDeviceURL validates that rawURL is an HTTP(S) literal-IP URL pointing to
// a private LAN IP (and matching expectedIP when provided), blocking SSRF and DNS rebinding.
func validateDeviceURL(rawURL string, expectedIP net.IP) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("DLNA 地址格式非法: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("DLNA 地址协议不支持: %s", u.Scheme)
	}
	if u.User != nil {
		return nil, errors.New("DLNA 地址不允许包含用户信息")
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("DLNA 地址缺少主机")
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return nil, fmt.Errorf("DLNA 地址必须使用局域网 IP: %s", host)
	}
	if !allowLoopbackForTest && !isPrivateLANIP(ip) {
		return nil, fmt.Errorf("DLNA 地址不在局域网私有网段内: %s", host)
	}
	if allowLoopbackForTest && !isPrivateLANIP(ip) && !ip.IsLoopback() {
		return nil, fmt.Errorf("DLNA 测试地址非法: %s", host)
	}
	if expectedIP != nil && !ip.Equal(expectedIP) {
		return nil, fmt.Errorf("DLNA 地址主机 %s 与响应来源 %s 不一致", ip.String(), expectedIP.String())
	}
	return u, nil
}

// newDirectHTTPClient 构造绕过环境变量代理并禁止重定向的局域网直连 HTTP 客户端，
// 避免系统 HTTP_PROXY / HTTPS_PROXY 劫持或设备描述 3xx 跳转到内网/云元数据服务。
func newDirectHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: getDirectTransport(),
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

var (
	// ErrNoDevices 表示局域网内没有发现支持 AVTransport 的渲染设备。
	ErrNoDevices = errors.New("未发现可用的 DLNA 播放设备，请确认音箱已开启 DLNA 音乐播放且与电脑在同一局域网")
	// ErrNotCasting 表示当前没有投屏会话，控制类操作应先投屏。
	ErrNotCasting = errors.New("当前没有正在投屏的设备")
	// ErrDeviceNotFound 表示前端选择的设备已不在最近一次搜索结果中。
	ErrDeviceNotFound = errors.New("设备不存在或已离线，请重新搜索设备")
	// ErrStreamUnreachable 表示音箱无法访问本机音频转发端点（常见于防火墙拦截）。
	ErrStreamUnreachable = errors.New("音箱无法拉取本机音频流")
	// ErrPlaybackStalled 表示音箱收到地址但未进入播放状态。
	ErrPlaybackStalled = errors.New("音箱未开始播放，可能无法访问音频地址或不支持当前格式")
)

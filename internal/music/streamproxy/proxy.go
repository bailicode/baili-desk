// Package streamproxy 提供进程内的本地音频转发端点。
//
// 曲库服务返回的播放地址带防盗链约束（要求特定 Referer）且有时效，直接交给
// 前端 <audio> 会被 CDN 拒绝。本包在随机端口上监听所有网卡：前端仍用
// 127.0.0.1 访问，DLNA 音箱则用局域网地址访问同一端点，由 Go 侧带 Referer
// 向上游取流再转发；上游地址始终不越过 Wails 绑定边界。
// 端点随应用启动创建、随退出关闭，不引入 Node 运行时，也无需用户部署服务。
package streamproxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/music"
)

const (
	// referer 是网易音频 CDN 防盗链要求的来源页。
	referer = "https://music.163.com/"
	// streamUserAgent 是拉取上游音频流时使用的 User-Agent。
	streamUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
	// dlnaContentFeatures 声明支持按字节 Range 拖动与流式传输。
	dlnaContentFeatures = "DLNA.ORG_OP=01;DLNA.ORG_CI=0;DLNA.ORG_FLAGS=01700000000000000000000000000000"

	// musicRequestTimeout 仅用于解析播放地址，不限制音频流本身的时长。
	musicRequestTimeout = 15 * time.Second

	defaultURLCacheTTL = 2 * time.Minute
	minURLCacheTTL     = 30 * time.Second
	maxURLCacheTTL     = 5 * time.Minute
)

// CredentialLoader 由 App 注入，按需读取解密后的音乐凭证。
type CredentialLoader func() (*music.Credential, bool, error)

type cachedURL struct {
	playURL   *music.PlayURL
	expiresAt time.Time
}

// Proxy 是本地音频转发端点。
type Proxy struct {
	catalog  music.Catalog
	load     CredentialLoader
	log      zerolog.Logger
	server   *http.Server
	listener net.Listener
	baseURL  string
	port     int

	mu       sync.Mutex
	urlCache map[string]cachedURL
	lanHits  map[string]time.Time
}

// New 创建并启动转发端点，监听所有网卡的随机端口。
// 前端用 127.0.0.1 访问（见 BaseURL），DLNA 设备用局域网地址访问（见 LANBaseURL）。
func New(catalog music.Catalog, load CredentialLoader, log zerolog.Logger) (*Proxy, error) {
	if catalog == nil {
		return nil, errors.New("曲库服务未就绪，无法启动音频转发")
	}
	// 监听所有网卡而非仅 127.0.0.1：DLNA 音箱需要主动拉取音频流，
	// 只监听回环地址时设备拿到的地址永远不可达。
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, fmt.Errorf("监听本地音频转发端口失败：%w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	p := &Proxy{
		catalog:  catalog,
		load:     load,
		log:      log,
		listener: listener,
		baseURL:  "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
		port:     port,
		urlCache: make(map[string]cachedURL),
		lanHits:  make(map[string]time.Time),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/stream/", p.handleStream)
	p.server = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		if err := p.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Warn().Err(err).Msg("音频转发端点异常退出")
		}
	}()
	return p, nil
}

// BaseURL 返回前端可访问的转发基址（形如 http://127.0.0.1:PORT）。
func (p *Proxy) BaseURL() string {
	if p == nil {
		return ""
	}
	return p.baseURL
}

// CachePlayURL 短期缓存已解析的上游播放地址，减少音箱连续探测/Range 请求的重复解析。
func (p *Proxy) CachePlayURL(trackID string, u *music.PlayURL) {
	if p == nil || strings.TrimSpace(trackID) == "" || u == nil || strings.TrimSpace(u.URL) == "" {
		return
	}
	ttl := urlCacheTTL(u.ExpiresIn)
	copied := *u
	p.mu.Lock()
	if p.urlCache == nil {
		p.urlCache = make(map[string]cachedURL)
	}
	p.urlCache[trackID] = cachedURL{
		playURL:   &copied,
		expiresAt: time.Now().Add(ttl),
	}
	p.mu.Unlock()
}

// HasLANHit 返回指定曲目在 since 之后是否收到过非回环（局域网设备）的 GET/HEAD 请求。
func (p *Proxy) HasLANHit(trackID string, since time.Time) bool {
	if p == nil || trackID == "" {
		return false
	}
	p.mu.Lock()
	hitAt, ok := p.lanHits[trackID]
	p.mu.Unlock()
	if !ok {
		return false
	}
	return !hitAt.Before(since)
}

func (p *Proxy) recordLANHit(trackID string) {
	p.mu.Lock()
	if p.lanHits == nil {
		p.lanHits = make(map[string]time.Time)
	}
	p.lanHits[trackID] = time.Now()
	p.mu.Unlock()
}

func (p *Proxy) invalidateCachedURL(trackID string) {
	p.mu.Lock()
	delete(p.urlCache, trackID)
	p.mu.Unlock()
}

func urlCacheTTL(expiresInSec int) time.Duration {
	if expiresInSec <= 0 {
		return defaultURLCacheTTL
	}
	ttl := time.Duration(expiresInSec) * time.Second / 2
	if ttl < minURLCacheTTL {
		return minURLCacheTTL
	}
	if ttl > maxURLCacheTTL {
		return maxURLCacheTTL
	}
	return ttl
}

// AudioExtension 根据上游播放地址推断音频扩展名，供 DLNA 渲染器识别格式。
func AudioExtension(upstreamURL string) string {
	path := strings.ToLower(upstreamURL)
	if idx := strings.IndexByte(path, '?'); idx >= 0 {
		path = path[:idx]
	}
	switch {
	case strings.Contains(path, ".flac"):
		return ".flac"
	case strings.Contains(path, ".m4a"):
		return ".m4a"
	case strings.Contains(path, ".ogg"):
		return ".ogg"
	case strings.Contains(path, ".wav"):
		return ".wav"
	default:
		return ".mp3"
	}
}

// LANBaseURL 返回 DLNA 设备可访问的转发基址。
//
// remoteHost 传入已发现设备的 IP：优先匹配包含该目标的本地网段网卡（避免
// Clash/Mihomo 等 TUN 默认路由干扰），其次用 UDP 路由探测。
func (p *Proxy) LANBaseURL(remoteHost string) string {
	if p == nil || p.port == 0 {
		return ""
	}
	ip := localIPFor(remoteHost)
	if ip == "" {
		return ""
	}
	return "http://" + net.JoinHostPort(ip, strconv.Itoa(p.port))
}

// localIPFor 选出访问 remoteHost 时本机使用的 IPv4 地址。
func localIPFor(remoteHost string) string {
	ifaces, ifaceErr := net.Interfaces()
	host := strings.TrimSpace(remoteHost)
	targetIP := net.ParseIP(host).To4()

	// 1. 优先直接匹配包含目标 IP 的同网段物理/非 TUN 网卡，免疫 0.0.0.0/0 代理路由。
	if ifaceErr == nil && targetIP != nil {
		var virtualMatch string
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				ipNet, ok := addr.(*net.IPNet)
				if !ok {
					continue
				}
				ip4 := ipNet.IP.To4()
				if ip4 == nil || isDisallowedLANIP(ip4) {
					continue
				}
				if ipNet.Contains(targetIP) {
					if !isVirtualInterface(iface.Name) {
						return ip4.String()
					}
					if virtualMatch == "" {
						virtualMatch = ip4.String()
					}
				}
			}
		}
		if virtualMatch != "" {
			return virtualMatch
		}
	}

	// 2. 跨子网时退化为 UDP 路由探测，过滤链路本地与 TUN 保留网段。
	if host != "" {
		conn, err := net.Dial("udp4", net.JoinHostPort(host, "1900"))
		if err == nil {
			defer conn.Close()
			if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
				if ip4 := addr.IP.To4(); ip4 != nil && !isDisallowedLANIP(ip4) {
					return ip4.String()
				}
			}
		}
	}

	// 3. 兜底枚举网卡：物理私网 > 虚拟私网 > 物理其它 > 虚拟其它。
	if ifaceErr != nil {
		return ""
	}
	var physicalPrivate, virtualPrivate, physicalOther, virtualOther string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		virtual := isVirtualInterface(iface.Name)
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || isDisallowedLANIP(ip4) {
				continue
			}
			ip := ip4.String()
			private := isPrivateLANIP(ip)
			switch {
			case !virtual && private && physicalPrivate == "":
				physicalPrivate = ip
			case virtual && private && virtualPrivate == "":
				virtualPrivate = ip
			case !virtual && !private && physicalOther == "":
				physicalOther = ip
			case virtual && !private && virtualOther == "":
				virtualOther = ip
			}
		}
	}
	for _, candidate := range []string{physicalPrivate, virtualPrivate, physicalOther, virtualOther} {
		if candidate != "" {
			return candidate
		}
	}
	return ""
}

func isPrivateLANIP(ip string) bool {
	return strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") || isPrivate172(ip)
}

func isDisallowedLANIP(ip net.IP) bool {
	ip4 := ip.To4()
	if ip4 == nil || ip4.IsLoopback() {
		return true
	}
	// 169.254.0.0/16 链路本地地址
	if ip4[0] == 169 && ip4[1] == 254 {
		return true
	}
	// 198.18.0.0/15 常见代理 TUN（Clash/Mihomo 等）地址段
	if ip4[0] == 198 && (ip4[1] == 18 || ip4[1] == 19) {
		return true
	}
	return false
}

func isVirtualInterface(name string) bool {
	n := strings.ToLower(name)
	for _, token := range []string{
		"vmware", "vmnet", "vethernet", "hyper-v", "wsl",
		"docker", "virtualbox", "mihomo", "clash", "utun", "tun", "tap",
	} {
		if strings.Contains(n, token) {
			return true
		}
	}
	return false
}

func isPrivate172(ip string) bool {
	if !strings.HasPrefix(ip, "172.") {
		return false
	}
	parts := strings.Split(ip, ".")
	if len(parts) < 2 {
		return false
	}
	second, err := strconv.Atoi(parts[1])
	return err == nil && second >= 16 && second <= 31
}

// Close 平滑关闭转发端点；未启动或已关闭时为空操作。
func (p *Proxy) Close(ctx context.Context) error {
	if p == nil || p.server == nil {
		return nil
	}
	return p.server.Shutdown(ctx)
}

func parseTrackID(urlPath string) string {
	raw := strings.TrimPrefix(urlPath, "/stream/")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	lower := strings.ToLower(raw)
	for _, ext := range []string{".mp3", ".flac", ".m4a", ".ogg", ".wav"} {
		if strings.HasSuffix(lower, ext) {
			raw = raw[:len(raw)-len(ext)]
			break
		}
	}
	return raw
}

func isLoopbackRemote(remoteAddr string) bool {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	return ip != nil && ip.IsLoopback()
}

func (p *Proxy) resolvePlayURL(ctx context.Context, trackID string, forceRefresh bool) (*music.PlayURL, bool, int, string) {
	if !forceRefresh {
		now := time.Now()
		p.mu.Lock()
		entry, ok := p.urlCache[trackID]
		if ok && now.Before(entry.expiresAt) && entry.playURL != nil && entry.playURL.URL != "" {
			copied := *entry.playURL
			p.mu.Unlock()
			return &copied, true, 0, ""
		}
		if ok {
			delete(p.urlCache, trackID)
		}
		p.mu.Unlock()
	}

	credential, ok, err := p.load()
	if err != nil || !ok || credential == nil {
		return nil, false, http.StatusUnauthorized, "音乐凭证不可用，请重新扫码登录"
	}
	reqCtx, cancel := context.WithTimeout(ctx, musicRequestTimeout)
	defer cancel()
	playURL, err := p.catalog.GetPlayURL(reqCtx, credential, trackID)
	if err != nil || playURL == nil || playURL.URL == "" {
		p.log.Warn().Err(err).Str("track_id", trackID).Msg("转发端点解析播放地址失败")
		return nil, false, http.StatusBadGateway, "播放地址解析失败，请稍后重试"
	}
	p.CachePlayURL(trackID, playURL)
	return playURL, false, 0, ""
}

func (p *Proxy) fetchUpstream(ctx context.Context, method, rawURL, rangeHeader string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Referer", referer)
	req.Header.Set("User-Agent", streamUserAgent)
	if rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}
	return http.DefaultClient.Do(req)
}

func totalSizeFromContentRange(header string) string {
	idx := strings.LastIndexByte(header, '/')
	if idx < 0 || idx+1 >= len(header) {
		return ""
	}
	size := strings.TrimSpace(header[idx+1:])
	if size == "" || size == "*" {
		return ""
	}
	if _, err := strconv.ParseInt(size, 10, 64); err != nil {
		return ""
	}
	return size
}

func setDLNAHeaders(h http.Header, mime string) {
	h.Set("Content-Type", mime)
	h.Set("Accept-Ranges", "bytes")
	h.Set("transferMode.dlna.org", "Streaming")
	h.Set("contentFeatures.dlna.org", dlnaContentFeatures)
}

// handleStream 按曲目 ID 实时解析播放地址并转发音频流。
// 支持 GET 与 HEAD，兼容 /stream/{trackID} 与 /stream/{trackID}.{ext}，并附带 DLNA 响应头。
func (p *Proxy) handleStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "不支持的请求方法", http.StatusMethodNotAllowed)
		return
	}
	trackID := parseTrackID(r.URL.Path)
	if trackID == "" {
		http.Error(w, "缺少曲目标识", http.StatusBadRequest)
		return
	}

	isLAN := !isLoopbackRemote(r.RemoteAddr)
	if isLAN {
		p.recordLANHit(trackID)
	}

	playURL, fromCache, errCode, errMsg := p.resolvePlayURL(r.Context(), trackID, false)
	if errCode != 0 {
		http.Error(w, errMsg, errCode)
		return
	}

	if r.Method == http.MethodHead {
		p.handleHead(w, r, trackID, playURL, fromCache, isLAN)
		return
	}

	resp, err := p.fetchUpstream(r.Context(), http.MethodGet, playURL.URL, r.Header.Get("Range"))
	if err != nil {
		p.log.Warn().Err(err).Str("track_id", trackID).Msg("拉取音频流失败")
		http.Error(w, "音频源暂不可达，请稍后重试", http.StatusBadGateway)
		return
	}
	if fromCache && (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone) {
		_ = resp.Body.Close()
		p.invalidateCachedURL(trackID)
		playURL, _, errCode, errMsg = p.resolvePlayURL(r.Context(), trackID, true)
		if errCode != 0 {
			http.Error(w, errMsg, errCode)
			return
		}
		resp, err = p.fetchUpstream(r.Context(), http.MethodGet, playURL.URL, r.Header.Get("Range"))
		if err != nil {
			p.log.Warn().Err(err).Str("track_id", trackID).Msg("刷新后拉取音频流失败")
			http.Error(w, "音频源暂不可达，请稍后重试", http.StatusBadGateway)
			return
		}
	}
	defer resp.Body.Close()

	// 上游鉴权失败等错误转成网关错误，不把带签名的原始响应回传前端。
	status := resp.StatusCode
	if status < 200 || status >= 300 {
		http.Error(w, "音频源拒绝访问，请稍后重试", http.StatusBadGateway)
		return
	}

	mime := contentType(resp.Header.Get("Content-Type"), playURL.URL)
	contentLen := resp.Header.Get("Content-Length")
	setDLNAHeaders(w.Header(), mime)
	if contentLen != "" {
		w.Header().Set("Content-Length", contentLen)
	}
	if v := resp.Header.Get("Content-Range"); v != "" {
		w.Header().Set("Content-Range", v)
	}
	if isLAN {
		p.log.Info().
			Str("method", r.Method).
			Str("remote", r.RemoteAddr).
			Str("track_id", trackID).
			Str("range", r.Header.Get("Range")).
			Int("status", status).
			Str("content_type", mime).
			Str("content_length", contentLen).
			Msg("DLNA 设备拉取音频流")
	}
	w.WriteHeader(status)
	if _, err := io.Copy(w, resp.Body); err != nil {
		if errors.Is(err, context.Canceled) || r.Context().Err() != nil {
			p.log.Debug().Err(err).Str("track_id", trackID).Msg("客户端中断音频流")
		} else {
			p.log.Warn().Err(err).Str("track_id", trackID).Msg("转发音频流中断")
		}
	}
}

func (p *Proxy) handleHead(w http.ResponseWriter, r *http.Request, trackID string, playURL *music.PlayURL, fromCache, isLAN bool) {
	resp, err := p.fetchUpstream(r.Context(), http.MethodHead, playURL.URL, "")
	if err == nil && fromCache && (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone) {
		_ = resp.Body.Close()
		p.invalidateCachedURL(trackID)
		var errCode int
		var errMsg string
		playURL, _, errCode, errMsg = p.resolvePlayURL(r.Context(), trackID, true)
		if errCode != 0 {
			http.Error(w, errMsg, errCode)
			return
		}
		resp, err = p.fetchUpstream(r.Context(), http.MethodHead, playURL.URL, "")
	}

	var mime, contentLen string
	needRangeFallback := err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 || resp.Header.Get("Content-Length") == ""
	if err == nil {
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			mime = resp.Header.Get("Content-Type")
			contentLen = resp.Header.Get("Content-Length")
		}
		_ = resp.Body.Close()
	}

	if needRangeFallback {
		rgResp, rgErr := p.fetchUpstream(r.Context(), http.MethodGet, playURL.URL, "bytes=0-0")
		if rgErr != nil {
			if err != nil {
				p.log.Warn().Err(rgErr).Str("track_id", trackID).Msg("HEAD 探测音频流失败")
				http.Error(w, "音频源暂不可达，请稍后重试", http.StatusBadGateway)
				return
			}
		} else {
			defer rgResp.Body.Close()
			if rgResp.StatusCode >= 200 && rgResp.StatusCode < 300 {
				if mime == "" {
					mime = rgResp.Header.Get("Content-Type")
				}
				if total := totalSizeFromContentRange(rgResp.Header.Get("Content-Range")); total != "" {
					contentLen = total
				} else if rgResp.StatusCode == http.StatusOK && rgResp.Header.Get("Content-Length") != "" {
					contentLen = rgResp.Header.Get("Content-Length")
				}
			} else if err != nil || contentLen == "" {
				http.Error(w, "音频源拒绝访问，请稍后重试", http.StatusBadGateway)
				return
			}
		}
	}

	cleanMime := contentType(mime, playURL.URL)
	setDLNAHeaders(w.Header(), cleanMime)
	if contentLen != "" {
		w.Header().Set("Content-Length", contentLen)
	}
	if isLAN {
		p.log.Info().
			Str("method", r.Method).
			Str("remote", r.RemoteAddr).
			Str("track_id", trackID).
			Int("status", http.StatusOK).
			Str("content_type", cleanMime).
			Str("content_length", contentLen).
			Msg("DLNA 设备探测音频头")
	}
	w.WriteHeader(http.StatusOK)
}

// contentType 优先用清洗后的上游 Content-Type（去掉 charset 等参数），缺失时按地址后缀推断。
func contentType(upstreamType, upstreamURL string) string {
	cleaned := strings.ToLower(strings.TrimSpace(upstreamType))
	if idx := strings.IndexByte(cleaned, ';'); idx >= 0 {
		cleaned = strings.TrimSpace(cleaned[:idx])
	}
	if cleaned != "" && cleaned != "application/octet-stream" {
		return cleaned
	}
	path := strings.ToLower(upstreamURL)
	if idx := strings.IndexByte(path, '?'); idx >= 0 {
		path = path[:idx]
	}
	switch {
	case strings.Contains(path, ".flac"):
		return "audio/flac"
	case strings.Contains(path, ".m4a"):
		return "audio/mp4"
	case strings.Contains(path, ".ogg"):
		return "audio/ogg"
	case strings.Contains(path, ".wav"):
		return "audio/wav"
	default:
		return "audio/mpeg"
	}
}

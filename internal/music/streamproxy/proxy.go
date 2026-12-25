// Package streamproxy 提供进程内的本地音频转发端点。
//
// 曲库服务返回的播放地址带防盗链约束（要求特定 Referer）且有时效，直接交给
// 前端 <audio> 会被 CDN 拒绝。本包默认仅在 127.0.0.1 随机端口监听供本地播放；
// 仅在活跃 DLNA 投屏期间按需开启局域网监听，并强制 128-bit 随机路径 Token +
// 当前投屏曲目 + 目标音箱 IP 白名单，投屏结束立即关闭局域网端口。
// 上游地址始终不越过 Wails 绑定边界；端点随应用退出关闭。
package streamproxy

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/httpx"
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
	maxURLCacheEntries = 64
	maxLANHitEntries   = 64
	maxUpstreamRedirs  = 5
)

// CredentialLoader 由 App 注入，按需读取解密后的音乐凭证。
type CredentialLoader func() (*music.Credential, bool, error)

type cachedURL struct {
	playURL   *music.PlayURL
	expiresAt time.Time
}

type dlnaSession struct {
	token     string
	trackID   string
	allowedIP net.IP
}

// Proxy 是本地音频转发端点。
type Proxy struct {
	catalog        music.Catalog
	load           CredentialLoader
	log            zerolog.Logger
	upstreamClient *http.Client
	server         *http.Server
	listener       net.Listener
	baseURL        string
	port           int

	mu          sync.Mutex
	lanServer   *http.Server
	lanListener net.Listener
	lanBindIP   string
	lanPort     int
	activeDLNA  *dlnaSession
	urlCache    map[string]cachedURL
	lanHits     map[string]time.Time
}

func newUpstreamClient() *http.Client {
	return &http.Client{
		Transport: httpx.DefaultTransport(),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxUpstreamRedirs {
				return errors.New("上游重定向次数过多")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return fmt.Errorf("拒绝跳转到非 HTTP(S) 协议: %s", req.URL.Scheme)
			}
			return nil
		},
	}
}

// New 创建并启动本地回环转发端点（仅监听 127.0.0.1 随机端口）。
// 局域网监听仅在 StartDLNASession 调用期间按需开启，未投屏时不暴露任何局域网端口。
func New(catalog music.Catalog, load CredentialLoader, log zerolog.Logger) (*Proxy, error) {
	if catalog == nil {
		return nil, errors.New("曲库服务未就绪，无法启动音频转发")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("监听本地音频转发端口失败：%w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	p := &Proxy{
		catalog:        catalog,
		load:           load,
		log:            log,
		upstreamClient: newUpstreamClient(),
		listener:       listener,
		baseURL:        "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
		port:           port,
		urlCache:       make(map[string]cachedURL),
		lanHits:        make(map[string]time.Time),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/stream/", p.handleLocalStream)
	p.server = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	go func() {
		if err := p.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Warn().Err(err).Msg("本地音频转发端点异常退出")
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
	now := time.Now()
	p.evictURLCacheLocked(now)
	p.urlCache[trackID] = cachedURL{
		playURL:   &copied,
		expiresAt: now.Add(ttl),
	}
	p.mu.Unlock()
}

func (p *Proxy) evictURLCacheLocked(now time.Time) {
	for k, v := range p.urlCache {
		if !now.Before(v.expiresAt) {
			delete(p.urlCache, k)
		}
	}
	for len(p.urlCache) >= maxURLCacheEntries {
		var oldestKey string
		var oldestAt time.Time
		for k, v := range p.urlCache {
			if oldestKey == "" || v.expiresAt.Before(oldestAt) {
				oldestKey = k
				oldestAt = v.expiresAt
			}
		}
		if oldestKey == "" {
			break
		}
		delete(p.urlCache, oldestKey)
	}
}

// HasLANHit 返回指定曲目在 since 之后是否收到过授权 DLNA 设备的 GET/HEAD 请求。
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
	if _, exists := p.lanHits[trackID]; !exists && len(p.lanHits) >= maxLANHitEntries {
		var oldestKey string
		var oldestAt time.Time
		for k, t := range p.lanHits {
			if oldestKey == "" || t.Before(oldestAt) {
				oldestKey = k
				oldestAt = t
			}
		}
		if oldestKey != "" {
			delete(p.lanHits, oldestKey)
		}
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

// StartDLNASession 按需启动（或复用同一绑定网卡的）局域网音频转发监听器，
// 生成 128-bit 随机一次性路径 Token 并仅允许目标音箱 IP 拉取当前投屏曲目。
func (p *Proxy) StartDLNASession(remoteHost, trackID, ext string) (string, error) {
	if p == nil {
		return "", errors.New("音频转发端点未初始化")
	}
	trackID = strings.TrimSpace(trackID)
	if trackID == "" {
		return "", errors.New("缺少曲目标识")
	}
	allowedIP := net.ParseIP(strings.TrimSpace(remoteHost))
	var bindIP string
	if allowedIP != nil && allowedIP.IsLoopback() {
		bindIP = "127.0.0.1"
	} else {
		bindIP = localIPFor(remoteHost)
	}
	if bindIP == "" {
		return "", errors.New("无法确定本机局域网出口 IP")
	}

	var tokenBytes [16]byte
	if _, err := rand.Read(tokenBytes[:]); err != nil {
		return "", fmt.Errorf("生成投屏会话令牌失败: %w", err)
	}
	token := hex.EncodeToString(tokenBytes[:])

	var oldSrv *http.Server
	p.mu.Lock()
	if p.lanServer == nil || p.lanBindIP != bindIP {
		ln, err := net.Listen("tcp", net.JoinHostPort(bindIP, "0"))
		if err != nil {
			p.mu.Unlock()
			return "", fmt.Errorf("监听局域网音频转发端口失败：%w", err)
		}
		oldSrv = p.lanServer
		lanMux := http.NewServeMux()
		lanMux.HandleFunc("/stream/", p.handleLANStream)
		srv := &http.Server{
			Handler:           lanMux,
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       30 * time.Second,
		}
		p.lanListener = ln
		p.lanServer = srv
		p.lanBindIP = bindIP
		p.lanPort = ln.Addr().(*net.TCPAddr).Port
		go func(s *http.Server, l net.Listener) {
			if err := s.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
				p.log.Warn().Err(err).Msg("局域网 DLNA 转发端点异常退出")
			}
		}(srv, ln)
	}
	p.activeDLNA = &dlnaSession{
		token:     token,
		trackID:   trackID,
		allowedIP: allowedIP,
	}
	lanPort := p.lanPort
	p.mu.Unlock()

	if oldSrv != nil {
		_ = oldSrv.Close()
	}

	if ext == "" {
		ext = ".mp3"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	base := "http://" + net.JoinHostPort(bindIP, strconv.Itoa(lanPort))
	return base + "/stream/" + token + "/" + url.PathEscape(trackID) + ext, nil
}

// StopDLNASession 撤销当前投屏会话令牌并立即关闭局域网监听端口。
func (p *Proxy) StopDLNASession() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.activeDLNA = nil
	srv := p.lanServer
	p.lanServer = nil
	p.lanListener = nil
	p.lanBindIP = ""
	p.lanPort = 0
	p.mu.Unlock()

	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}

// LANBaseURL 返回当前或目标网卡的 DLNA 基址（供兼容调试使用）。
func (p *Proxy) LANBaseURL(remoteHost string) string {
	if p == nil {
		return ""
	}
	p.mu.Lock()
	lanPort := p.lanPort
	lanBindIP := p.lanBindIP
	p.mu.Unlock()
	if lanPort != 0 && lanBindIP != "" {
		return "http://" + net.JoinHostPort(lanBindIP, strconv.Itoa(lanPort))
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

// Close 平滑关闭本地与局域网转发端点；未启动或已关闭时为空操作。
func (p *Proxy) Close(ctx context.Context) error {
	if p == nil {
		return nil
	}
	p.StopDLNASession()
	if p.server == nil {
		return nil
	}
	return p.server.Shutdown(ctx)
}

func stripAudioExt(raw string) string {
	lower := strings.ToLower(raw)
	for _, ext := range []string{".mp3", ".flac", ".m4a", ".ogg", ".wav"} {
		if strings.HasSuffix(lower, ext) {
			return raw[:len(raw)-len(ext)]
		}
	}
	return raw
}

func parseTrackID(urlPath string) string {
	raw := strings.TrimPrefix(urlPath, "/stream/")
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.Contains(raw, "/") {
		return ""
	}
	return stripAudioExt(raw)
}

func parseLANStreamPath(urlPath string) (token, trackID string) {
	rest := strings.TrimPrefix(urlPath, "/stream/")
	rest = strings.TrimSpace(rest)
	idx := strings.IndexByte(rest, '/')
	if idx <= 0 || idx+1 >= len(rest) {
		return "", ""
	}
	token = rest[:idx]
	track := rest[idx+1:]
	if strings.Contains(track, "/") {
		return "", ""
	}
	return token, stripAudioExt(track)
}

func isLoopbackHostHeader(hostHeader string) bool {
	host := strings.TrimSpace(hostHeader)
	if host == "" {
		return false
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func remoteIPOf(remoteAddr string) net.IP {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	return net.ParseIP(strings.TrimSpace(host))
}

func isLoopbackRemote(remoteAddr string) bool {
	ip := remoteIPOf(remoteAddr)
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
	client := p.upstreamClient
	if client == nil {
		client = newUpstreamClient()
	}
	return client.Do(req)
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

// handleLocalStream 仅服务本地 WebView 回环播放（/stream/{trackID}）。
func (p *Proxy) handleLocalStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "不支持的请求方法", http.StatusMethodNotAllowed)
		return
	}
	if !isLoopbackRemote(r.RemoteAddr) || (r.Host != "" && !isLoopbackHostHeader(r.Host)) {
		http.Error(w, "仅允许本机回环访问", http.StatusForbidden)
		return
	}
	trackID := parseTrackID(r.URL.Path)
	if trackID == "" {
		http.Error(w, "缺少曲目标识", http.StatusBadRequest)
		return
	}
	p.serveTrackStream(w, r, trackID, false)
}

// handleLANStream 仅在活跃 DLNA 投屏期间服务已授权音箱（/stream/{token}/{trackID}.{ext}）。
func (p *Proxy) handleLANStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "不支持的请求方法", http.StatusMethodNotAllowed)
		return
	}
	token, trackID := parseLANStreamPath(r.URL.Path)
	if token == "" || trackID == "" {
		http.NotFound(w, r)
		return
	}

	p.mu.Lock()
	active := p.activeDLNA
	p.mu.Unlock()
	if active == nil {
		http.NotFound(w, r)
		return
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(active.token)) != 1 || trackID != active.trackID {
		http.Error(w, "投屏令牌无效或曲目不匹配", http.StatusForbidden)
		return
	}
	if active.allowedIP != nil {
		remoteIP := remoteIPOf(r.RemoteAddr)
		allowed := remoteIP != nil && (remoteIP.Equal(active.allowedIP) || (active.allowedIP.IsLoopback() && remoteIP.IsLoopback()))
		if !allowed {
			http.Error(w, "来源地址未授权", http.StatusForbidden)
			return
		}
	}

	p.recordLANHit(trackID)
	p.serveTrackStream(w, r, trackID, true)
}

// handleStream 保留为包内本地处理入口（等价 handleLocalStream）。
func (p *Proxy) handleStream(w http.ResponseWriter, r *http.Request) {
	p.handleLocalStream(w, r)
}

// serveTrackStream 按曲目 ID 实时解析播放地址并转发音频流。
// 支持 GET 与 HEAD，兼容 /stream/{trackID} 与 /stream/{trackID}.{ext}，并附带 DLNA 响应头。
func (p *Proxy) serveTrackStream(w http.ResponseWriter, r *http.Request, trackID string, isLAN bool) {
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

package streamproxy

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/music"
)

type stubCatalog struct {
	getPlayURL func(ctx context.Context, trackID string) (*music.PlayURL, error)
}

func (s *stubCatalog) CreateQRCode(ctx context.Context) (*music.QRCode, error) { return nil, nil }
func (s *stubCatalog) QueryQRCode(ctx context.Context, key string) (*music.QRProgress, error) {
	return nil, nil
}
func (s *stubCatalog) VerifyCredential(ctx context.Context, c *music.Credential) error { return nil }
func (s *stubCatalog) Search(ctx context.Context, c *music.Credential, keyword string, limit int) (*music.SearchResult, error) {
	return nil, nil
}
func (s *stubCatalog) GetPlayURL(ctx context.Context, c *music.Credential, trackID string) (*music.PlayURL, error) {
	return s.getPlayURL(ctx, trackID)
}
func (s *stubCatalog) ListPlaylists(ctx context.Context, c *music.Credential, kind string) ([]*music.Playlist, error) {
	return nil, nil
}
func (s *stubCatalog) GetPlaylistDetail(ctx context.Context, c *music.Credential, playlistID string) (*music.PlaylistDetail, error) {
	return nil, nil
}
func (s *stubCatalog) GetWordLyrics(ctx context.Context, c *music.Credential, trackID string) (*music.WordLyrics, error) {
	return nil, nil
}
func (s *stubCatalog) GetDiscovery(ctx context.Context, c *music.Credential) (*music.Discovery, error) {
	return nil, nil
}
func (s *stubCatalog) SetTrackLike(ctx context.Context, c *music.Credential, trackID string, like bool) error {
	return nil
}

func newTestProxy(t *testing.T, cat music.Catalog) *Proxy {
	t.Helper()
	p, err := New(cat, func() (*music.Credential, bool, error) {
		return &music.Credential{UserID: "u-1", Cookie: "MUSIC_U=tok"}, true, nil
	}, zerolog.New(io.Discard))
	if err != nil {
		t.Fatalf("启动测试 Proxy 失败: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = p.Close(ctx)
	})
	return p
}

func TestHeadDirectAndRangeFallback(t *testing.T) {
	t.Run("direct HEAD strips charset and adds DLNA headers", func(t *testing.T) {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodHead {
				t.Fatalf("期望上游收到 HEAD，实际为 %s", r.Method)
			}
			w.Header().Set("Content-Type", "audio/mpeg; charset=UTF-8")
			w.Header().Set("Content-Length", "12345")
			w.WriteHeader(http.StatusOK)
		}))
		defer upstream.Close()

		p := newTestProxy(t, &stubCatalog{
			getPlayURL: func(ctx context.Context, trackID string) (*music.PlayURL, error) {
				return &music.PlayURL{URL: upstream.URL + "/song.mp3", ExpiresIn: 120}, nil
			},
		})
		req, _ := http.NewRequest(http.MethodHead, p.BaseURL()+"/stream/1001.mp3", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("HEAD 请求失败: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("HEAD 状态码错误: %d", resp.StatusCode)
		}
		if got := resp.Header.Get("Content-Type"); got != "audio/mpeg" {
			t.Fatalf("Content-Type 应去掉 charset，实际为 %q", got)
		}
		if got := resp.Header.Get("Content-Length"); got != "12345" {
			t.Fatalf("Content-Length 错误: %q", got)
		}
		if got := resp.Header.Get("transferMode.dlna.org"); got != "Streaming" {
			t.Fatalf("缺少 transferMode.dlna.org，实际为 %q", got)
		}
		if got := resp.Header.Get("contentFeatures.dlna.org"); !strings.Contains(got, "DLNA.ORG_OP=01") {
			t.Fatalf("缺少 contentFeatures.dlna.org，实际为 %q", got)
		}
	})

	t.Run("HEAD falls back to Range GET when upstream rejects HEAD", func(t *testing.T) {
		var sawRange bool
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			if r.Method == http.MethodGet && r.Header.Get("Range") == "bytes=0-0" {
				sawRange = true
				w.Header().Set("Content-Type", "audio/mpeg; charset=UTF-8")
				w.Header().Set("Content-Range", "bytes 0-0/9876")
				w.Header().Set("Content-Length", "1")
				w.WriteHeader(http.StatusPartialContent)
				_, _ = w.Write([]byte{0})
				return
			}
			w.WriteHeader(http.StatusBadRequest)
		}))
		defer upstream.Close()

		p := newTestProxy(t, &stubCatalog{
			getPlayURL: func(ctx context.Context, trackID string) (*music.PlayURL, error) {
				return &music.PlayURL{URL: upstream.URL + "/song.mp3", ExpiresIn: 120}, nil
			},
		})
		req, _ := http.NewRequest(http.MethodHead, p.BaseURL()+"/stream/1002.mp3", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("HEAD 请求失败: %v", err)
		}
		defer resp.Body.Close()
		if !sawRange {
			t.Fatal("上游拒绝 HEAD 后应回退到 Range GET bytes=0-0")
		}
		if got := resp.Header.Get("Content-Length"); got != "9876" {
			t.Fatalf("应从 Content-Range 提取总长度 9876，实际为 %q", got)
		}
		if got := resp.Header.Get("Content-Type"); got != "audio/mpeg" {
			t.Fatalf("Content-Type 应归一化为 audio/mpeg，实际为 %q", got)
		}
	})
}

func TestGetRangeCacheAndInvalidationRetry(t *testing.T) {
	const audio = "0123456789abcdef"
	var resolveCalls atomic.Int32
	staleURL := ""
	freshURL := ""

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/stale.mp3" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.Header.Get("Referer") != referer {
			t.Errorf("上游未收到正确 Referer: %q", r.Header.Get("Referer"))
		}
		w.Header().Set("Content-Type", "audio/mpeg; charset=UTF-8")
		if r.Header.Get("Range") == "bytes=0-3" {
			w.Header().Set("Content-Range", "bytes 0-3/16")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write([]byte(audio[:4]))
			return
		}
		_, _ = w.Write([]byte(audio))
	}))
	defer upstream.Close()
	staleURL = upstream.URL + "/stale.mp3"
	freshURL = upstream.URL + "/fresh.mp3"

	p := newTestProxy(t, &stubCatalog{
		getPlayURL: func(ctx context.Context, trackID string) (*music.PlayURL, error) {
			n := resolveCalls.Add(1)
			if trackID != "2001" {
				t.Errorf("应剥离 .mp3 扩展名，实际 trackID=%q", trackID)
			}
			if n == 1 {
				return &music.PlayURL{URL: freshURL, ExpiresIn: 300}, nil
			}
			return &music.PlayURL{URL: freshURL, ExpiresIn: 300}, nil
		},
	})

	// 两次 Range 请求复用缓存。
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest(http.MethodGet, p.BaseURL()+"/stream/2001.mp3", nil)
		req.Header.Set("Range", "bytes=0-3")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET Range 失败: %v", err)
		}
		data, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusPartialContent || string(data) != "0123" {
			t.Fatalf("Range 响应异常: status=%d body=%q", resp.StatusCode, string(data))
		}
		if got := resp.Header.Get("Content-Type"); got != "audio/mpeg" {
			t.Fatalf("Content-Type 错误: %q", got)
		}
	}
	if resolveCalls.Load() != 1 {
		t.Fatalf("缓存期内应只解析 1 次，实际 %d", resolveCalls.Load())
	}

	// 缓存 URL 返回 403 时应自动失效并刷新重试一次。
	p.CachePlayURL("2001", &music.PlayURL{URL: staleURL, ExpiresIn: 300})
	resp, err := http.Get(p.BaseURL() + "/stream/2001.mp3")
	if err != nil {
		t.Fatalf("重试 GET 失败: %v", err)
	}
	data, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(data) != audio {
		t.Fatalf("403 刷新重试失败: status=%d body=%q", resp.StatusCode, string(data))
	}
	if resolveCalls.Load() != 2 {
		t.Fatalf("403 后应重新解析一次，实际总计 %d 次", resolveCalls.Load())
	}
}

func TestLANHitTrackingAndHelpers(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/flac")
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()

	p := newTestProxy(t, &stubCatalog{
		getPlayURL: func(ctx context.Context, trackID string) (*music.PlayURL, error) {
			return &music.PlayURL{URL: upstream.URL + "/a.flac", ExpiresIn: 120}, nil
		},
	})

	// 默认监听必须严格绑定回环地址。
	tcpAddr, ok := p.listener.Addr().(*net.TCPAddr)
	if !ok || !tcpAddr.IP.IsLoopback() {
		t.Fatalf("默认转发端口必须仅绑定回环地址，实际 %v", p.listener.Addr())
	}

	// 本地回环请求不计入 LAN hit，且拒绝非回环来源与非法 Host（防 DNS Rebinding）。
	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/stream/3001.flac", nil)
	req.RemoteAddr = "127.0.0.1:40000"
	rec := httptest.NewRecorder()
	p.handleLocalStream(rec, req)
	if rec.Code != http.StatusOK || p.HasLANHit("3001", start) {
		t.Fatalf("回环请求异常: code=%d lanHit=%v", rec.Code, p.HasLANHit("3001", start))
	}

	reqBadRemote := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/stream/3001.flac", nil)
	reqBadRemote.RemoteAddr = "192.168.31.214:51234"
	recBadRemote := httptest.NewRecorder()
	p.handleLocalStream(recBadRemote, reqBadRemote)
	if recBadRemote.Code != http.StatusForbidden {
		t.Fatalf("本地端点必须拒绝非回环来源，实际 code=%d", recBadRemote.Code)
	}

	reqBadHost := httptest.NewRequest(http.MethodGet, "http://evil.example/stream/3001.flac", nil)
	reqBadHost.RemoteAddr = "127.0.0.1:40000"
	recBadHost := httptest.NewRecorder()
	p.handleLocalStream(recBadHost, reqBadHost)
	if recBadHost.Code != http.StatusForbidden {
		t.Fatalf("本地端点必须拒绝非回环 Host（防 DNS Rebinding），实际 code=%d", recBadHost.Code)
	}

	// DLNA 按需会话：强 Token + 曲目白名单 + 来源 IP 校验 + Stop 后立即失效。
	castURL, err := p.StartDLNASession("192.168.31.214", "3001", ".flac")
	if err != nil {
		t.Fatalf("StartDLNASession 失败: %v", err)
	}
	p.mu.Lock()
	token := p.activeDLNA.token
	p.mu.Unlock()
	if len(token) != 32 || !strings.Contains(castURL, "/stream/"+token+"/3001.flac") {
		t.Fatalf("投屏 URL 应包含 32 位十六进制随机令牌: %q", castURL)
	}

	// 错误 token / 错误 trackID / 错误 IP 必须返回 403 且不计入 LAN hit。
	for _, tc := range []struct {
		name, path, remote string
	}{
		{"wrong token", "/stream/" + strings.Repeat("0", 32) + "/3001.flac", "192.168.31.214:51234"},
		{"wrong track", "/stream/" + token + "/9999.flac", "192.168.31.214:51234"},
		{"wrong ip", "/stream/" + token + "/3001.flac", "192.168.31.99:51234"},
	} {
		r := httptest.NewRequest(http.MethodGet, tc.path, nil)
		r.RemoteAddr = tc.remote
		w := httptest.NewRecorder()
		p.handleLANStream(w, r)
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s: expected 403, got %d", tc.name, w.Code)
		}
		if p.HasLANHit("3001", start) {
			t.Fatalf("%s: 未授权请求不得记录 LAN hit", tc.name)
		}
	}

	// 合法 token + track + IP 放行并记录 LAN hit。
	reqLAN := httptest.NewRequest(http.MethodGet, "/stream/"+token+"/3001.flac", nil)
	reqLAN.RemoteAddr = "192.168.31.214:51234"
	recLAN := httptest.NewRecorder()
	p.handleLANStream(recLAN, reqLAN)
	if recLAN.Code != http.StatusOK || !p.HasLANHit("3001", start) {
		t.Fatalf("授权 DLNA 请求应返回 200 并记录 LAN hit: code=%d", recLAN.Code)
	}

	// 停止投屏后局域网端口与令牌立即失效。
	p.StopDLNASession()
	reqAfter := httptest.NewRequest(http.MethodGet, "/stream/"+token+"/3001.flac", nil)
	reqAfter.RemoteAddr = "192.168.31.214:51234"
	recAfter := httptest.NewRecorder()
	p.handleLANStream(recAfter, reqAfter)
	if recAfter.Code != http.StatusNotFound {
		t.Fatalf("StopDLNASession 后应返回 404，实际 %d", recAfter.Code)
	}

	// 有界缓存验证：写入 200 个不同曲目不得突破上限。
	for i := 0; i < 200; i++ {
		id := fmt.Sprintf("track-%d", i)
		p.CachePlayURL(id, &music.PlayURL{URL: upstream.URL + "/" + id + ".mp3", ExpiresIn: 120})
		p.recordLANHit(id)
	}
	p.mu.Lock()
	urlLen, hitLen := len(p.urlCache), len(p.lanHits)
	p.mu.Unlock()
	if urlLen > maxURLCacheEntries || hitLen > maxLANHitEntries {
		t.Fatalf("缓存超出上限: urlCache=%d (max %d), lanHits=%d (max %d)", urlLen, maxURLCacheEntries, hitLen, maxLANHitEntries)
	}

	if got := AudioExtension("http://cdn.test/abc.flac?auth=1"); got != ".flac" {
		t.Fatalf("AudioExtension(.flac) = %q", got)
	}
	if got := AudioExtension("http://cdn.test/abc"); got != ".mp3" {
		t.Fatalf("AudioExtension default = %q", got)
	}
	if !isDisallowedLANIP(net.ParseIP("198.18.0.1")) || !isDisallowedLANIP(net.ParseIP("169.254.1.2")) {
		t.Fatal("应过滤 TUN 198.18/15 与链路本地 169.254/16 地址")
	}
	if isDisallowedLANIP(net.ParseIP("192.168.31.106")) {
		t.Fatal("不应过滤正常局域网地址 192.168.31.106")
	}
	if !isVirtualInterface("Mihomo") || !isVirtualInterface("VMware Network Adapter VMnet8") || !isVirtualInterface("vEthernet (Default Switch)") {
		t.Fatal("应识别常见虚拟/TUN 网卡")
	}
	if got := localIPFor("127.0.0.1"); got != "" && isDisallowedLANIP(net.ParseIP(got)) {
		t.Fatalf("localIPFor 返回了不允许的地址: %q", got)
	}
}

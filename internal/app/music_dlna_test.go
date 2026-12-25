package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/music"
	"github.com/bailicode/baili-desk/internal/music/dlna"
	"github.com/bailicode/baili-desk/internal/music/streamproxy"
)

func newDLNATestApp(t *testing.T, cat music.Catalog, speakerURL string) *App {
	t.Helper()
	t.Cleanup(dlna.AllowLoopbackForTest())
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=tok"}); err != nil {
		t.Fatalf("写入测试凭证失败: %v", err)
	}
	renderer := dlna.NewRenderer(zerolog.Nop())
	renderer.SetDevices([]dlna.Device{{
		ID:                    "speaker-1",
		Name:                  "客厅小爱",
		Host:                  "127.0.0.1",
		AVTransportControlURL: speakerURL + "/control",
		RenderingControlURL:   speakerURL + "/control",
	}})
	a.musicDLNA = renderer
	proxy, err := streamproxy.New(cat, a.loadMusicCredential, zerolog.Nop())
	if err != nil {
		t.Fatalf("启动测试音频转发失败: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = proxy.Close(ctx)
	})
	a.musicStreamProxy = proxy
	return a
}

func TestMusicDLNACastDirectFastPathAndNoURLLeak(t *testing.T) {
	const secretUpstream = "http://cdn.test/signed-token-xyz/song.mp3"
	var pushedURI string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := strings.Trim(strings.TrimSpace(r.Header.Get("SOAPACTION")), `"`)
		body, _ := io.ReadAll(r.Body)
		if strings.HasSuffix(action, "SetAVTransportURI") {
			pushedURI = extractXMLTag(string(body), "CurrentURI")
		}
		var inner string
		switch {
		case strings.HasSuffix(action, "GetVolume"):
			inner = `<CurrentVolume>40</CurrentVolume>`
		case strings.HasSuffix(action, "GetTransportInfo"):
			inner = `<CurrentTransportState>PLAYING</CurrentTransportState><CurrentTransportStatus>OK</CurrentTransportStatus>`
		case strings.HasSuffix(action, "GetPositionInfo"):
			inner = `<RelTime>00:00:05</RelTime><TrackDuration>00:03:00</TrackDuration>`
		}
		fmt.Fprintf(w, `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Response>%s</u:Response></s:Body></s:Envelope>`, inner)
	}))
	defer srv.Close()

	cat := &fakeCatalog{playURL: &music.PlayURL{URL: secretUpstream, Duration: 180000, ExpiresIn: 1200}}
	a := newDLNATestApp(t, cat, srv.URL)
	a.dlnaDirectProbe = func(ctx context.Context, rawURL string) (bool, string) {
		return true, "audio/mpeg"
	}

	res := a.MusicDLNACast("speaker-1", "100")
	if !res.OK || res.Reason != musicReasonOK {
		t.Fatalf("直链投屏应成功: %+v", res)
	}
	if pushedURI != secretUpstream {
		t.Fatalf("直链快路径应把 HTTP CDN URL 推给音箱，实际 %q", pushedURI)
	}
	if res.DurationSec != 180 || res.PositionSec != 5 {
		t.Fatalf("时长或进度映射错误: %+v", res)
	}
	blob, _ := json.Marshal(res)
	if strings.Contains(string(blob), "signed-token-xyz") || strings.Contains(string(blob), "cdn.test") {
		t.Fatalf("返回值不得泄漏真实音频 URL: %s", blob)
	}

	disc := a.MusicDLNADisconnect()
	if !disc.OK || disc.Reason != musicReasonOK {
		t.Fatalf("Disconnect 应返回 OK: true，实际 %+v", disc)
	}
}

func TestMusicDLNACastFallbackToProxyWithExt(t *testing.T) {
	var pushedURIs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := strings.Trim(strings.TrimSpace(r.Header.Get("SOAPACTION")), `"`)
		body, _ := io.ReadAll(r.Body)
		if strings.HasSuffix(action, "SetAVTransportURI") {
			uri := extractXMLTag(string(body), "CurrentURI")
			pushedURIs = append(pushedURIs, uri)
			if strings.HasPrefix(uri, "http://cdn.test/") {
				// 模拟直链被音箱拒播（含 DIDL-Lite 与空元数据重试），触发回退到本地转发端点。
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = io.WriteString(w, `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><s:Fault><faultstring>UPnPError</faultstring><detail><UPnPError><errorCode>716</errorCode><errorDescription>Resource not found</errorDescription></UPnPError></detail></s:Fault></s:Body></s:Envelope>`)
				return
			}
		}
		var inner string
		switch {
		case strings.HasSuffix(action, "GetVolume"):
			inner = `<CurrentVolume>50</CurrentVolume>`
		case strings.HasSuffix(action, "GetTransportInfo"):
			inner = `<CurrentTransportState>PLAYING</CurrentTransportState><CurrentTransportStatus>OK</CurrentTransportStatus>`
		case strings.HasSuffix(action, "GetPositionInfo"):
			inner = `<RelTime>00:00:02</RelTime><TrackDuration>00:02:00</TrackDuration>`
		}
		fmt.Fprintf(w, `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Response>%s</u:Response></s:Body></s:Envelope>`, inner)
	}))
	defer srv.Close()

	cat := &fakeCatalog{playURL: &music.PlayURL{URL: "http://cdn.test/track.flac", Duration: 120000, ExpiresIn: 1200}}
	a := newDLNATestApp(t, cat, srv.URL)
	a.dlnaDirectProbe = func(ctx context.Context, rawURL string) (bool, string) {
		return true, "audio/flac"
	}

	res := a.MusicDLNACast("speaker-1", "200")
	if !res.OK {
		t.Fatalf("直链失败后回退本地代理应成功: %+v", res)
	}
	// 注：setAVTransportURI 内部会先重试空元数据，因此前两次都是直链，第 3 次是带 128-bit token 的代理 URL。
	last := pushedURIs[len(pushedURIs)-1]
	wantRe := regexp.MustCompile(`^http://[^/]+/stream/[0-9a-f]{32}/200\.flac$`)
	if !wantRe.MatchString(last) {
		t.Fatalf("回退 URL 应匹配 /stream/<32hex>/200.flac，实际 %q (all=%v)", last, pushedURIs)
	}
}

func TestMusicDLNACastStreamUnreachableReportsFirewallHint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := strings.Trim(strings.TrimSpace(r.Header.Get("SOAPACTION")), `"`)
		var inner string
		switch {
		case strings.HasSuffix(action, "GetTransportInfo"):
			inner = `<CurrentTransportState>STOPPED</CurrentTransportState><CurrentTransportStatus>OK</CurrentTransportStatus>`
		case strings.HasSuffix(action, "GetPositionInfo"):
			inner = `<RelTime>00:00:00</RelTime><TrackDuration>00:00:00</TrackDuration>`
		}
		fmt.Fprintf(w, `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Response>%s</u:Response></s:Body></s:Envelope>`, inner)
	}))
	defer srv.Close()

	cat := &fakeCatalog{playURL: &music.PlayURL{URL: "https://cdn.test/track.mp3", Duration: 180000, ExpiresIn: 1200}}
	a := newDLNATestApp(t, cat, srv.URL)
	a.dlnaDirectProbe = func(ctx context.Context, rawURL string) (bool, string) {
		return false, ""
	}

	res := a.MusicDLNACast("speaker-1", "300")
	if res.OK {
		t.Fatalf("音箱未拉流且 STOPPED 时不应返回 OK: %+v", res)
	}
	if res.Reason != musicDLNAReasonStreamUnreachable {
		t.Fatalf("原因码应为 %s，实际 %+v", musicDLNAReasonStreamUnreachable, res)
	}
	if !strings.Contains(res.Message, "防火墙") || !strings.Contains(res.Message, "公用网络") {
		t.Fatalf("应包含防火墙与公用网络排查指引，实际 %q", res.Message)
	}
	if strings.Contains(res.Message, "cdn.test") {
		t.Fatalf("错误提示不得泄漏上游地址: %q", res.Message)
	}
}

func extractXMLTag(xml, tag string) string {
	open, close := "<"+tag+">", "</"+tag+">"
	i := strings.Index(xml, open)
	if i < 0 {
		return ""
	}
	i += len(open)
	j := strings.Index(xml[i:], close)
	if j < 0 {
		return ""
	}
	return xml[i : i+j]
}

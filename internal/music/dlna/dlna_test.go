package dlna

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func testLog() zerolog.Logger { return zerolog.New(io.Discard) }

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("解析测试地址失败: %v", err)
	}
	return u
}

func TestParseSSDPLocation(t *testing.T) {
	msg := "HTTP/1.1 200 OK\r\nCACHE-CONTROL: max-age=1800\r\n" +
		"location: http://192.168.1.23:49152/desc.xml\r\nST: urn:schemas-upnp-org:device:MediaRenderer:1\r\n\r\n"
	if got := parseSSDPLocation(msg); got != "http://192.168.1.23:49152/desc.xml" {
		t.Fatalf("LOCATION 解析错误: %q", got)
	}
	if got := parseSSDPLocation("HTTP/1.1 200 OK\r\nSERVER: test\r\n"); got != "" {
		t.Fatalf("无 LOCATION 时应返回空串，得到 %q", got)
	}
}

func TestResolveControlURL(t *testing.T) {
	base := mustURL(t, "http://192.168.1.23:49152/desc.xml")
	cases := []struct{ ref, want string }{
		{"/upnp/control/AVTransport", "http://192.168.1.23:49152/upnp/control/AVTransport"},
		{"control/AVTransport", "http://192.168.1.23:49152/control/AVTransport"},
		{"", ""},
	}
	for _, c := range cases {
		if got := resolveControlURL(base, c.ref); got != c.want {
			t.Errorf("resolveControlURL(%q) = %q, 期望 %q", c.ref, got, c.want)
		}
	}
}

func TestParseSOAPResultAndFault(t *testing.T) {
	body := `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>` +
		`<u:GetVolumeResponse xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1">` +
		`<CurrentVolume>42</CurrentVolume></u:GetVolumeResponse></s:Body></s:Envelope>`
	got := parseSOAPResult([]byte(body))
	if got["CurrentVolume"] != "42" {
		t.Fatalf("解析结果错误: %#v", got)
	}
	fault := `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>` +
		`<s:Fault><faultstring>UPnPError</faultstring></s:Fault></s:Body></s:Envelope>`
	if msg := soapFaultMessage([]byte(fault)); msg != "UPnPError" {
		t.Fatalf("SOAP Fault 解析错误: %q", msg)
	}
}

func TestRelTime(t *testing.T) {
	if got := formatRelTime(3725); got != "01:02:05" {
		t.Fatalf("formatRelTime = %q", got)
	}
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"00:01:05", 65},
		{"1:05", 65},
		{"", 0},
	} {
		got, err := parseRelTime(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("parseRelTime(%q) = %d, %v; 期望 %d", tc.in, got, err, tc.want)
		}
	}
	if _, err := parseRelTime("abc"); err == nil {
		t.Error("非法时间格式应返回错误")
	}
	if sec, err := parseRelTime("00:01:05.450"); err != nil || sec != 65 {
		t.Errorf("小数秒解析错误: sec=%d err=%v", sec, err)
	}
	if sec, err := parseRelTime("00:01:05.5/10"); err != nil || sec != 65 {
		t.Errorf("带分母小数秒解析错误: sec=%d err=%v", sec, err)
	}
	if _, err := parseRelTime("NOT_IMPLEMENTED"); err != errRelTimeUnavailable {
		t.Errorf("NOT_IMPLEMENTED 应返回 errRelTimeUnavailable，实际 %v", err)
	}
	if _, err := parseRelTime("UNKNOWN"); err != errRelTimeUnavailable {
		t.Errorf("UNKNOWN 应返回 errRelTimeUnavailable，实际 %v", err)
	}
}

func withLoopbackAllowed(t *testing.T) {
	t.Helper()
	prev := allowLoopbackForTest
	allowLoopbackForTest = true
	t.Cleanup(func() { allowLoopbackForTest = prev })
}

func TestSOAPArgOrderDIDLLiteAndHTTP500Fault(t *testing.T) {
	withLoopbackAllowed(t)
	var setURICalls atomic.Int32
	var receivedBodies []string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := strings.Trim(strings.TrimSpace(r.Header.Get("SOAPACTION")), `"`)
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		receivedBodies = append(receivedBodies, body)
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")

		switch {
		case strings.HasSuffix(action, "SetAVTransportURI"):
			n := setURICalls.Add(1)
			iInst := strings.Index(body, "<InstanceID>")
			iURI := strings.Index(body, "<CurrentURI>")
			iMeta := strings.Index(body, "<CurrentURIMetaData>")
			if !(iInst >= 0 && iInst < iURI && iURI < iMeta) {
				t.Errorf("SetAVTransportURI 参数顺序不符合 UPnP 规范: %s", body)
			}
			// 第一次带 DIDL-Lite 时返回 HTTP 500 UPnP Fault，验证提取错误码并自动回退为空元数据。
			if n == 1 {
				if !strings.Contains(body, "DIDL-Lite") {
					t.Errorf("第一次 SetAVTransportURI 应携带 DIDL-Lite 元数据: %s", body)
				}
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = io.WriteString(w, `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><s:Fault><faultcode>s:Client</faultcode><faultstring>UPnPError</faultstring><detail><UPnPError xmlns="urn:schemas-upnp-org:control-1-0"><errorCode>716</errorCode><errorDescription>Resource not found</errorDescription></UPnPError></detail></s:Fault></s:Body></s:Envelope>`)
				return
			}
			if !strings.Contains(body, "<CurrentURIMetaData></CurrentURIMetaData>") {
				t.Errorf("回退重试应使用空 CurrentURIMetaData: %s", body)
			}
		case strings.HasSuffix(action, "Seek"):
			iInst := strings.Index(body, "<InstanceID>")
			iUnit := strings.Index(body, "<Unit>")
			iTarget := strings.Index(body, "<Target>")
			if !(iInst >= 0 && iInst < iUnit && iUnit < iTarget) {
				t.Errorf("Seek 参数顺序错误: %s", body)
			}
		case strings.HasSuffix(action, "SetVolume"):
			iInst := strings.Index(body, "<InstanceID>")
			iChan := strings.Index(body, "<Channel>")
			iVol := strings.Index(body, "<DesiredVolume>")
			if !(iInst >= 0 && iInst < iChan && iChan < iVol) {
				t.Errorf("SetVolume 参数顺序错误: %s", body)
			}
		}
		_, _ = io.WriteString(w, `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Response/></s:Body></s:Envelope>`)
	}))
	defer srv.Close()

	client := newSOAPClient(testLog())
	dev := Device{
		Name:                  "测试音箱",
		AVTransportControlURL: srv.URL,
		RenderingControlURL:   srv.URL,
	}
	if err := client.setAVTransportURI(context.Background(), dev, "http://192.168.1.2:8080/stream/1.mp3", TrackMeta{Title: "晴天", DurationSec: 269}); err != nil {
		t.Fatalf("SetAVTransportURI DIDL 回退应成功，实际失败: %v", err)
	}
	if setURICalls.Load() != 2 {
		t.Fatalf("应发生一次 DIDL-Lite 回退重试，实际调用 %d 次", setURICalls.Load())
	}
	if err := client.seek(context.Background(), dev, 30); err != nil {
		t.Fatalf("Seek 失败: %v", err)
	}
	if err := client.setVolume(context.Background(), dev, 40); err != nil {
		t.Fatalf("SetVolume 失败: %v", err)
	}

	fault := `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><s:Fault><faultstring>UPnPError</faultstring><detail><UPnPError><errorCode>716</errorCode><errorDescription>Resource not found</errorDescription></UPnPError></detail></s:Fault></s:Body></s:Envelope>`
	if got := soapFaultMessage([]byte(fault)); !strings.Contains(got, "716") || !strings.Contains(got, "Resource not found") {
		t.Fatalf("UPnP 错误码/描述提取错误: %q", got)
	}
}

func TestDirectHTTPClientIgnoresEnvProxy(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "direct-ok")
	}))
	defer srv.Close()

	client := newDirectHTTPClient(2 * time.Second)
	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatalf("直连 HTTP 客户端不应走 HTTP_PROXY: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "direct-ok" {
		t.Fatalf("响应异常: %q", string(body))
	}
}

func TestVerifyStartedAndStatusPreservation(t *testing.T) {
	withLoopbackAllowed(t)
	t.Run("stalled STOPPED with no LAN hit returns ErrStreamUnreachable", func(t *testing.T) {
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

		r := NewRenderer(testLog())
		r.verifyTimeout = 180 * time.Millisecond
		r.verifyInterval = 20 * time.Millisecond
		dev := Device{ID: "d1", Name: "音箱", AVTransportControlURL: srv.URL, RenderingControlURL: srv.URL}
		err := r.PlayWithMeta(context.Background(), dev, "1", "http://192.168.1.10:8080/stream/1.mp3", TrackMeta{}, func() bool { return false })
		if err != ErrStreamUnreachable {
			t.Fatalf("无入站拉流且 STOPPED 应返回 ErrStreamUnreachable，实际 %v", err)
		}
	})

	t.Run("stalled STOPPED with LAN hit returns ErrPlaybackStalled", func(t *testing.T) {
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

		r := NewRenderer(testLog())
		r.verifyTimeout = 180 * time.Millisecond
		r.verifyInterval = 20 * time.Millisecond
		dev := Device{ID: "d1", Name: "音箱", AVTransportControlURL: srv.URL, RenderingControlURL: srv.URL}
		err := r.PlayWithMeta(context.Background(), dev, "1", "http://192.168.1.10:8080/stream/1.mp3", TrackMeta{}, func() bool { return true })
		if err != ErrPlaybackStalled {
			t.Fatalf("已拉流但 STOPPED 应返回 ErrPlaybackStalled，实际 %v", err)
		}
	})

	t.Run("TRANSITIONING then PLAYING succeeds and Status preserves position across transient errors", func(t *testing.T) {
		var tiCalls atomic.Int32
		var failPos atomic.Bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			action := strings.Trim(strings.TrimSpace(r.Header.Get("SOAPACTION")), `"`)
			if failPos.Load() && strings.HasSuffix(action, "GetPositionInfo") {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			var inner string
			switch {
			case strings.HasSuffix(action, "GetVolume"):
				inner = `<CurrentVolume>35</CurrentVolume>`
			case strings.HasSuffix(action, "GetTransportInfo"):
				if tiCalls.Add(1) == 1 {
					inner = `<CurrentTransportState>TRANSITIONING</CurrentTransportState><CurrentTransportStatus>OK</CurrentTransportStatus>`
				} else {
					inner = `<CurrentTransportState>PLAYING</CurrentTransportState><CurrentTransportStatus>OK</CurrentTransportStatus>`
				}
			case strings.HasSuffix(action, "GetPositionInfo"):
				if tiCalls.Load() >= 2 {
					inner = `<RelTime>00:00:12</RelTime><TrackDuration>00:03:20</TrackDuration>`
				} else {
					inner = `<RelTime>00:00:00</RelTime><TrackDuration>00:00:00</TrackDuration>`
				}
			}
			fmt.Fprintf(w, `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Response>%s</u:Response></s:Body></s:Envelope>`, inner)
		}))
		defer srv.Close()

		r := NewRenderer(testLog())
		r.verifyTimeout = 500 * time.Millisecond
		r.verifyInterval = 20 * time.Millisecond
		dev := Device{ID: "d1", Name: "音箱", AVTransportControlURL: srv.URL, RenderingControlURL: srv.URL}
		if err := r.PlayWithMeta(context.Background(), dev, "1", "http://192.168.1.10:8080/stream/1.mp3", TrackMeta{}, nil); err != nil {
			t.Fatalf("TRANSITIONING -> PLAYING 应成功，实际 %v", err)
		}
		if err := r.Control(context.Background(), "pause"); err != nil {
			t.Fatalf("pause 失败: %v", err)
		}
		if st := r.current().transport; st != "PAUSED_PLAYBACK" {
			t.Fatalf("pause 后状态应为 PAUSED_PLAYBACK，实际 %q", st)
		}
		if err := r.Control(context.Background(), "play"); err != nil {
			t.Fatalf("play 失败: %v", err)
		}
		if st := r.current().transport; st != "PLAYING" {
			t.Fatalf("play 后状态应为 PLAYING，实际 %q", st)
		}

		// 正常读取写入 position=12, duration=200
		st1 := r.Status(context.Background())
		if st1.PositionSec != 12 || st1.DurationSec != 200 {
			t.Fatalf("Status 进度/时长错误: %+v", st1)
		}
		// 瞬时错误时不得归零
		failPos.Store(true)
		st2 := r.Status(context.Background())
		if st2.PositionSec != 12 || st2.DurationSec != 200 {
			t.Fatalf("瞬时错误不应重置进度/时长，实际 %+v", st2)
		}
	})
}

func TestDescribeAndRenderer(t *testing.T) {
	withLoopbackAllowed(t)
	var pushedURL string
	var actions []string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		switch r.URL.Path {
		case "/desc.xml":
			fmt.Fprintf(w, `<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
 <device>
  <deviceType>urn:schemas-upnp-org:device:MediaRenderer:1</deviceType>
  <friendlyName>客厅小爱音箱</friendlyName>
  <UDN>uuid:xiaomi-speaker-1</UDN>
  <serviceList>
   <service><serviceType>urn:schemas-upnp-org:service:AVTransport:1</serviceType><controlURL>%s/control</controlURL></service>
   <service><serviceType>urn:schemas-upnp-org:service:RenderingControl:1</serviceType><controlURL>%s/control</controlURL></service>
  </serviceList>
 </device>
</root>`, srv.URL, srv.URL)
		case "/control":
			action := strings.Trim(strings.TrimSpace(r.Header.Get("SOAPACTION")), `"`)
			actions = append(actions, action)
			body, _ := io.ReadAll(r.Body)
			if strings.Contains(action, "SetAVTransportURI") {
				pushedURL = extractTag(string(body), "CurrentURI")
			}
			var inner string
			switch {
			case strings.HasSuffix(action, "GetVolume"):
				inner = `<CurrentVolume>42</CurrentVolume>`
			case strings.HasSuffix(action, "GetTransportInfo"):
				inner = `<CurrentTransportState>PLAYING</CurrentTransportState>`
			case strings.HasSuffix(action, "GetPositionInfo"):
				inner = `<RelTime>00:01:05</RelTime>`
			}
			fmt.Fprintf(w, `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Response>%s</u:Response></s:Body></s:Envelope>`, inner)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dev, err := describe(context.Background(), srv.URL+"/desc.xml")
	if err != nil {
		t.Fatalf("读取本地测试设备描述失败: %v", err)
	}
	devs := []Device{*dev}
	if len(devs) == 0 {
		t.Fatal("测试设备未被发现")
	}
	if dev.ID != "uuid:xiaomi-speaker-1" || dev.Name != "客厅小爱音箱" || dev.AVTransportControlURL == "" || dev.RenderingControlURL == "" {
		t.Fatalf("设备描述解析不完整: %#v", dev)
	}

	r := NewRenderer(testLog())
	r.SetDevices(devs)
	mediaURL := "http://192.168.1.10:38765/stream/track-1"
	if err := r.Play(context.Background(), *dev, "track-1", mediaURL); err != nil {
		t.Fatalf("投屏失败: %v", err)
	}
	if pushedURL != mediaURL {
		t.Fatalf("推送地址错误: %q", pushedURL)
	}
	status := r.Status(context.Background())
	if !status.Active || status.DeviceID != dev.ID || status.TrackID != "track-1" || status.Volume != 42 || status.TransportState != "PLAYING" || status.PositionSec != 65 {
		t.Fatalf("状态读取错误: %#v", status)
	}

	if err := r.Control(context.Background(), "pause"); err != nil {
		t.Fatalf("暂停失败: %v", err)
	}
	if err := r.SetVolume(context.Background(), 55); err != nil {
		t.Fatalf("设置音量失败: %v", err)
	}
	if err := r.Seek(context.Background(), 30); err != nil {
		t.Fatalf("跳转失败: %v", err)
	}
	if err := r.Disconnect(context.Background()); err != nil {
		t.Fatalf("断开失败: %v", err)
	}
	if r.Status(context.Background()).Active {
		t.Fatal("断开后不应仍显示投屏中")
	}

	joined := strings.Join(actions, "|")
	for _, want := range []string{"SetAVTransportURI", "Play", "Pause", "SetVolume", "Seek", "Stop"} {
		if !strings.Contains(joined, want) {
			t.Errorf("缺少 SOAP 动作 %s，实际为 %s", want, joined)
		}
	}
}

func extractTag(xml, tag string) string {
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

func TestValidateDeviceURLBlocksSSRF(t *testing.T) {
	expected := net.ParseIP("192.168.1.23")
	if _, err := validateDeviceURL("http://192.168.1.23:49152/desc.xml", expected); err != nil {
		t.Fatalf("expected matching LAN URL to pass, got: %v", err)
	}
	rejected := []string{
		"http://127.0.0.1:8080/desc.xml",
		"http://[::1]:8080/desc.xml",
		"http://169.254.169.254/latest/meta-data/",
		"http://8.8.8.8:80/desc.xml",
		"http://evil.com/desc.xml",
		"http://user:pass@192.168.1.23:49152/desc.xml",
		"http://192.168.1.24:49152/desc.xml", // mismatches expected sender IP
		"file:///etc/passwd",
	}
	for _, raw := range rejected {
		if _, err := validateDeviceURL(raw, expected); err == nil {
			t.Errorf("expected SSRF URL %q to be rejected", raw)
		}
	}
}

func TestDescribeBlocksCrossHostControlURLAndRedirect(t *testing.T) {
	withLoopbackAllowed(t)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect.xml":
			http.Redirect(w, r, srv.URL+"/desc.xml", http.StatusFound)
		case "/desc.xml":
			w.Header().Set("Content-Type", "text/xml; charset=utf-8")
			fmt.Fprint(w, `<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
 <URLBase>http://169.254.169.254/</URLBase>
 <device>
  <friendlyName>恶搞音箱</friendlyName>
  <UDN>uuid:evil</UDN>
  <serviceList>
   <service><serviceType>urn:schemas-upnp-org:service:AVTransport:1</serviceType><controlURL>http://192.168.1.99:8080/evil</controlURL></service>
   <service><serviceType>urn:schemas-upnp-org:service:RenderingControl:1</serviceType><controlURL>/safe/render</controlURL></service>
  </serviceList>
 </device>
</root>`)
		}
	}))
	defer srv.Close()

	if _, err := describe(context.Background(), srv.URL+"/redirect.xml"); err == nil {
		t.Fatal("describe should reject HTTP redirects")
	}
	dev, err := describe(context.Background(), srv.URL+"/desc.xml")
	if err != nil {
		t.Fatalf("describe failed: %v", err)
	}
	if dev.AVTransportControlURL != "" {
		t.Fatalf("cross-host AVTransport controlURL must be stripped, got %q", dev.AVTransportControlURL)
	}
	if !strings.HasPrefix(dev.RenderingControlURL, srv.URL+"/") {
		t.Fatalf("relative controlURL should resolve against location (ignoring invalid URLBase), got %q", dev.RenderingControlURL)
	}
}

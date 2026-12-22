package httpx

import (
	"net/http"
	"testing"
)

func TestParseWindowsProxyServer(t *testing.T) {
	cases := []struct {
		name   string
		server string
		scheme string
		want   string
	}{
		{"single bare host:port", "127.0.0.1:7890", "https", "http://127.0.0.1:7890"},
		{"single with http scheme", "http://127.0.0.1:7890", "https", "http://127.0.0.1:7890"},
		{"single with socks5 scheme", "socks5://127.0.0.1:1080", "https", "socks5://127.0.0.1:1080"},
		{"map exact https", "http=127.0.0.1:8080;https=127.0.0.1:8443", "https", "http://127.0.0.1:8443"},
		{"map https fallback http", "http=127.0.0.1:8080", "https", "http://127.0.0.1:8080"},
		{"map https fallback socks", "socks=127.0.0.1:1080", "https", "socks5://127.0.0.1:1080"},
		{"map http exact", "http=127.0.0.1:8080;https=127.0.0.1:8443", "http", "http://127.0.0.1:8080"},
		{"map http fallback socks", "socks=127.0.0.1:1080", "http", "socks5://127.0.0.1:1080"},
		{"empty server", "   ", "https", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := parseWindowsProxyServer(tc.server, tc.scheme)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := ""
			if u != nil {
				got = u.String()
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestShouldBypassWindowsProxy(t *testing.T) {
	cases := []struct {
		host     string
		override string
		want     bool
	}{
		{"localhost", "", true},
		{"sub.localhost", "", true},
		{"127.0.0.1", "", true},
		{"127.0.1.5", "", true},
		{"::1", "", true},
		{"intranet", "<local>", true},
		{"trendshift.io", "<local>", false},
		{"api.example.com", "*.example.com;<local>", true},
		{"EXAMPLE.COM", "example.com", true},
		{"10.0.0.12", "10.*;192.168.*", true},
		{"trendshift.io", "localhost;127.*;10.*;<local>", false},
		{"trendshift.io", "127.*, *.cn, <local>", false},
		{"foo.cn", "127.*, *.cn, <local>", true},
	}
	for _, tc := range cases {
		t.Run(tc.host+"|"+tc.override, func(t *testing.T) {
			if got := shouldBypassWindowsProxy(tc.host, tc.override); got != tc.want {
				t.Fatalf("shouldBypassWindowsProxy(%q, %q) = %v, want %v", tc.host, tc.override, got, tc.want)
			}
		})
	}
}

func TestResolveWindowsProxy(t *testing.T) {
	cfg := windowsProxyConfig{
		Enabled:  true,
		Server:   "http=127.0.0.1:7890;https=127.0.0.1:7890",
		Override: "localhost;127.*;192.168.*;<local>",
	}

	reqExternal, _ := http.NewRequest(http.MethodGet, "https://trendshift.io/", nil)
	u, err := resolveWindowsProxy(reqExternal, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u == nil || u.String() != "http://127.0.0.1:7890" {
		t.Fatalf("expected proxy http://127.0.0.1:7890, got %v", u)
	}

	reqLocal, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:11434/api/tags", nil)
	u, err = resolveWindowsProxy(reqLocal, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u != nil {
		t.Fatalf("expected loopback to bypass proxy, got %v", u)
	}

	cfgDisabled := cfg
	cfgDisabled.Enabled = false
	u, err = resolveWindowsProxy(reqExternal, cfgDisabled)
	if err != nil || u != nil {
		t.Fatalf("expected disabled config to return nil, nil; got %v, %v", u, err)
	}
}

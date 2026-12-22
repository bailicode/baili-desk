package httpx

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type windowsProxyConfig struct {
	Enabled  bool
	Server   string
	Override string
}

func hasEnvProxy() bool {
	for _, k := range []string{
		"HTTP_PROXY", "http_proxy",
		"HTTPS_PROXY", "https_proxy",
		"ALL_PROXY", "all_proxy",
	} {
		if strings.TrimSpace(os.Getenv(k)) != "" {
			return true
		}
	}
	return false
}

func resolveWindowsProxy(req *http.Request, cfg windowsProxyConfig) (*url.URL, error) {
	if !cfg.Enabled || req == nil || req.URL == nil {
		return nil, nil
	}
	server := strings.TrimSpace(cfg.Server)
	if server == "" {
		return nil, nil
	}
	host := req.URL.Hostname()
	if shouldBypassWindowsProxy(host, cfg.Override) {
		return nil, nil
	}
	return parseWindowsProxyServer(server, req.URL.Scheme)
}

func parseWindowsProxyServer(rawServer, scheme string) (*url.URL, error) {
	raw := strings.TrimSpace(rawServer)
	if raw == "" {
		return nil, nil
	}
	targetScheme := strings.ToLower(strings.TrimSpace(scheme))
	if targetScheme == "" {
		targetScheme = "http"
	}

	if !strings.Contains(raw, "=") {
		return normalizeProxyURL(raw, "http")
	}

	byScheme := make(map[string]string)
	for _, part := range strings.Split(raw, ";") {
		entry := strings.TrimSpace(part)
		if entry == "" {
			continue
		}
		k, v, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if k != "" && v != "" {
			byScheme[k] = v
		}
	}

	var candidates []struct {
		key           string
		defaultScheme string
	}
	switch targetScheme {
	case "https":
		candidates = []struct {
			key           string
			defaultScheme string
		}{
			{"https", "http"},
			{"http", "http"},
			{"socks", "socks5"},
		}
	case "http":
		candidates = []struct {
			key           string
			defaultScheme string
		}{
			{"http", "http"},
			{"socks", "socks5"},
		}
	default:
		candidates = []struct {
			key           string
			defaultScheme string
		}{
			{targetScheme, "http"},
			{"http", "http"},
			{"socks", "socks5"},
		}
	}

	for _, c := range candidates {
		if val, ok := byScheme[c.key]; ok {
			return normalizeProxyURL(val, c.defaultScheme)
		}
	}
	return nil, nil
}

func normalizeProxyURL(raw, defaultScheme string) (*url.URL, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return nil, nil
	}
	if !strings.Contains(v, "://") {
		v = defaultScheme + "://" + v
	}
	u, err := url.Parse(v)
	if err != nil {
		return nil, err
	}
	if u.Host == "" {
		return nil, nil
	}
	return u, nil
}

func shouldBypassWindowsProxy(host, rawOverride string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return true
	}
	// Always bypass loopback so local services (e.g. Ollama) and httptest servers are never hijacked.
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	if ip != nil && ip.IsLoopback() {
		return true
	}

	if strings.TrimSpace(rawOverride) == "" {
		return false
	}
	fields := strings.FieldsFunc(rawOverride, func(r rune) bool {
		return r == ';' || r == ','
	})
	for _, f := range fields {
		rule := strings.ToLower(strings.TrimSpace(f))
		if rule == "" {
			continue
		}
		if rule == "<local>" {
			if ip == nil && !strings.Contains(h, ".") {
				return true
			}
			continue
		}
		if rule == h {
			return true
		}
		if strings.Contains(rule, "*") && matchWildcard(rule, h) {
			return true
		}
	}
	return false
}

// matchWildcard performs simple case-insensitive glob matching supporting '*'.
func matchWildcard(pattern, s string) bool {
	pi, si := 0, 0
	starIdx, matchIdx := -1, 0
	for si < len(s) {
		if pi < len(pattern) && pattern[pi] == s[si] {
			pi++
			si++
		} else if pi < len(pattern) && pattern[pi] == '*' {
			starIdx = pi
			matchIdx = si
			pi++
		} else if starIdx != -1 {
			pi = starIdx + 1
			matchIdx++
			si = matchIdx
		} else {
			return false
		}
	}
	for pi < len(pattern) && pattern[pi] == '*' {
		pi++
	}
	return pi == len(pattern)
}

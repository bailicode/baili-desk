//go:build windows

package httpx

import (
	"net/http"
	"net/url"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"
)

const (
	winInetSettingsKey   = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	winProxyCacheTTL     = 5 * time.Second
)

var (
	winProxyMu        sync.Mutex
	winProxyCached    windowsProxyConfig
	winProxyFetchedAt time.Time
)

func readWindowsProxyConfig() windowsProxyConfig {
	winProxyMu.Lock()
	defer winProxyMu.Unlock()

	now := time.Now()
	if !winProxyFetchedAt.IsZero() && now.Sub(winProxyFetchedAt) < winProxyCacheTTL {
		return winProxyCached
	}
	winProxyFetchedAt = now

	cfg := windowsProxyConfig{}
	k, err := registry.OpenKey(registry.CURRENT_USER, winInetSettingsKey, registry.QUERY_VALUE)
	if err != nil {
		winProxyCached = cfg
		return cfg
	}
	defer k.Close()

	enabled, _, err := k.GetIntegerValue("ProxyEnable")
	if err != nil || enabled == 0 {
		winProxyCached = cfg
		return cfg
	}
	server, _, err := k.GetStringValue("ProxyServer")
	if err != nil || server == "" {
		winProxyCached = cfg
		return cfg
	}
	override, _, _ := k.GetStringValue("ProxyOverride")
	cfg = windowsProxyConfig{
		Enabled:  true,
		Server:   server,
		Override: override,
	}
	winProxyCached = cfg
	return cfg
}

func systemProxyFunc(req *http.Request) (*url.URL, error) {
	if hasEnvProxy() {
		return http.ProxyFromEnvironment(req)
	}
	if u, err := http.ProxyFromEnvironment(req); err != nil || u != nil {
		return u, err
	}
	return resolveWindowsProxy(req, readWindowsProxyConfig())
}

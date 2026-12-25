package selfupdate

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const maxUpdateRedirects = 10

// validateUpdateURL is a package hook so unit tests in package selfupdate can
// inject httptest.NewServer URLs while production always enforces GitHub HTTPS.
var validateUpdateURL = defaultValidateUpdateURL

// defaultValidateUpdateURL enforces HTTPS, forbids userinfo, and pins update
// metadata/asset requests to GitHub-controlled hosts.
func defaultValidateUpdateURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return fmt.Errorf("更新地址为空")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("更新地址格式非法: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return fmt.Errorf("更新地址必须使用 HTTPS: %s", u.Scheme)
	}
	if u.User != nil {
		return fmt.Errorf("更新地址不允许包含用户信息")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return fmt.Errorf("更新地址缺少主机名")
	}
	if !isAllowedUpdateHost(host) {
		return fmt.Errorf("更新地址主机不在受信任白名单内: %s", host)
	}
	return nil
}

func isAllowedUpdateHost(host string) bool {
	switch host {
	case "api.github.com",
		"github.com",
		"objects.githubusercontent.com",
		"release-assets.githubusercontent.com",
		"github-releases.githubusercontent.com":
		return true
	}
	if strings.HasSuffix(host, ".githubusercontent.com") && len(host) > len(".githubusercontent.com") {
		return true
	}
	return false
}

// wrapUpdateHTTPClient returns a shallow copy of base with a redirect policy
// that enforces validateUpdateURL on every hop.
func wrapUpdateHTTPClient(base *http.Client) *http.Client {
	if base == nil {
		base = &http.Client{}
	}
	cp := *base
	prevCheck := cp.CheckRedirect
	cp.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxUpdateRedirects {
			return fmt.Errorf("更新请求重定向次数超过上限（%d）", maxUpdateRedirects)
		}
		if err := validateUpdateURL(req.URL.String()); err != nil {
			return fmt.Errorf("更新重定向目标被拒绝: %w", err)
		}
		if prevCheck != nil {
			return prevCheck(req, via)
		}
		return nil
	}
	return &cp
}

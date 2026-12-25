package selfupdate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/bailicode/baili-desk/internal/httpx"
)

const (
	// defaultAPIURL 固定指向本项目仓库，不接受外部传入的仓库地址，
	// 避免渲染层借更新入口探测任意 GitHub 仓库。
	defaultAPIURL = "https://api.github.com/repos/bailicode/baili-desk/releases/latest"
	// defaultWebURL 是浏览器访问普通发布页的地址；API 限流时从这里回退。
	defaultWebURL = "https://github.com/bailicode/baili-desk/releases/latest"
	// checksumAssetName 与 .github/workflows/build.yml 生成的清单文件名一致。
	checksumAssetName = "SHA256SUMS.txt"
	maxWebPageBytes   = 4 << 20
)

// Client 查询 GitHub Release。APIURL / WebURL 可被单测替换为 httptest 服务。
type Client struct {
	APIURL string
	WebURL string
	HTTP   *http.Client
}

// NewClient 返回带超时的默认客户端。
func NewClient() *Client {
	return &Client{
		APIURL: defaultAPIURL,
		WebURL: defaultWebURL,
		HTTP:   httpx.NewClient(15 * time.Second),
	}
}

// statusError 保留状态码，便于区分 API 限流（403/429）与其他失败。
type statusError struct {
	Status int
	Source string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("检查 GitHub %s 返回 HTTP %d", e.Source, e.Status)
}

func isRateLimit(err error) bool {
	var se *statusError
	if !errors.As(err, &se) {
		return false
	}
	return se.Status == http.StatusForbidden || se.Status == http.StatusTooManyRequests
}

// AssetNameFor 按运行平台/架构返回 CI 发布的安装包文件名。
// 未覆盖的平台返回 false，由调用方给出明确提示，不猜测资产名。
func AssetNameFor(goos, goarch string) (string, bool) {
	key := strings.ToLower(goos) + "/" + strings.ToLower(goarch)
	switch key {
	case "windows/amd64":
		return "BailiDesk-windows-amd64-Setup.exe", true
	case "windows/arm64":
		return "BailiDesk-windows-arm64-Setup.exe", true
	case "darwin/amd64":
		return "BailiDesk-macos-amd64.dmg", true
	case "darwin/arm64":
		return "BailiDesk-macos-arm64.dmg", true
	case "linux/amd64":
		return "BailiDesk-linux-amd64.tar.gz", true
	case "linux/arm64":
		return "BailiDesk-linux-arm64.tar.gz", true
	default:
		return "", false
	}
}

// Check 先查 GitHub API；遇到 403/429 限流时回退到浏览器访问普通发布页。
// available=false 表示当前已是最新（或开发版本无需检查），不视为错误。
func (c *Client) Check(ctx context.Context, currentVersion string) (*Release, bool, error) {
	release, available, err := c.checkAPI(ctx, currentVersion)
	if err == nil {
		return release, available, nil
	}
	if !isRateLimit(err) {
		return nil, false, err
	}

	webRelease, webAvailable, webErr := c.checkWeb(ctx, currentVersion)
	if webErr != nil {
		return nil, false, fmt.Errorf("%v；网页回退失败：%w", err, webErr)
	}
	return webRelease, webAvailable, nil
}

func (c *Client) checkAPI(ctx context.Context, currentVersion string) (*Release, bool, error) {
	if c == nil {
		return nil, false, fmt.Errorf("更新客户端未初始化")
	}
	apiURL := strings.TrimSpace(c.APIURL)
	if apiURL == "" {
		apiURL = defaultAPIURL
	}
	client := c.httpClient()

	body, _, err := getPage(ctx, client, apiURL, "application/vnd.github+json", "BailiDesk/"+currentVersion, "API")
	if err != nil {
		return nil, false, err
	}

	var raw githubRelease
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, false, fmt.Errorf("解析 GitHub Release 失败: %w", err)
	}
	if raw.Draft || raw.Prerelease || !IsStable(raw.TagName) {
		return nil, false, nil
	}
	newer, err := IsNewer(raw.TagName, currentVersion)
	if err != nil || !newer {
		return nil, false, nil
	}

	assetName, ok := AssetNameFor(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return nil, false, fmt.Errorf("当前平台 %s/%s 暂无可自动安装的发布包", runtime.GOOS, runtime.GOARCH)
	}
	assets := make(map[string]UpdateAsset, len(raw.Assets))
	for _, item := range raw.Assets {
		assets[item.Name] = UpdateAsset{Name: item.Name, URL: item.BrowserDownloadURL, Size: item.Size}
	}
	asset, ok := assets[assetName]
	if !ok || asset.URL == "" {
		return nil, false, fmt.Errorf("最新 Release 缺少当前平台安装包 %s", assetName)
	}
	checksum, ok := assets[checksumAssetName]
	if !ok || checksum.URL == "" {
		return nil, false, fmt.Errorf("最新 Release 缺少校验清单 %s", checksumAssetName)
	}

	if err := validateUpdateURL(asset.URL); err != nil {
		return nil, false, fmt.Errorf("安装包下载地址不安全: %w", err)
	}
	if err := validateUpdateURL(checksum.URL); err != nil {
		return nil, false, fmt.Errorf("校验清单下载地址不安全: %w", err)
	}
	if strings.TrimSpace(raw.HTMLURL) != "" {
		if err := validateUpdateURL(raw.HTMLURL); err != nil {
			return nil, false, fmt.Errorf("发布页地址不安全: %w", err)
		}
	}

	return &Release{
		Tag:         strings.TrimPrefix(strings.TrimSpace(raw.TagName), "v"),
		Name:        strings.TrimSpace(raw.Name),
		Body:        raw.Body,
		URL:         raw.HTMLURL,
		PublishedAt: raw.PublishedAt,
		Asset:       asset,
		Checksum:    checksum,
	}, true, nil
}

// checkWeb 走浏览器访问的普通页面：先由 /releases/latest 跳转到 tag，
// 再从 expanded_assets/<tag> 读取资产链接和 GitHub 页面直接展示的 sha256。
func (c *Client) checkWeb(ctx context.Context, currentVersion string) (*Release, bool, error) {
	if c == nil {
		return nil, false, fmt.Errorf("更新客户端未初始化")
	}
	webURL := strings.TrimSpace(c.WebURL)
	if webURL == "" {
		webURL = defaultWebURL
	}
	client := c.httpClient()

	body, finalURL, err := getPage(ctx, client, webURL, "text/html,application/xhtml+xml", browserUserAgent, "网页")
	if err != nil {
		return nil, false, err
	}
	tag := extractTagFromURL(finalURL.String())
	if tag == "" {
		return nil, false, fmt.Errorf("无法从发布页确定版本号: %s", finalURL.String())
	}
	if !IsStable(tag) {
		return nil, false, nil
	}
	newer, err := IsNewer(tag, currentVersion)
	if err != nil || !newer {
		return nil, false, nil
	}

	assetName, ok := AssetNameFor(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return nil, false, fmt.Errorf("当前平台 %s/%s 暂无可自动安装的发布包", runtime.GOOS, runtime.GOARCH)
	}
	expandedURL, err := expandedAssetsURL(finalURL, tag)
	if err != nil {
		return nil, false, err
	}
	if err := validateUpdateURL(expandedURL); err != nil {
		return nil, false, fmt.Errorf("网页资产列表地址不安全: %w", err)
	}
	assetsHTML, _, err := getPage(ctx, client, expandedURL, "text/html,application/xhtml+xml", browserUserAgent, "网页资产")
	if err != nil {
		return nil, false, err
	}
	assets, digests := parseExpandedAssets(string(assetsHTML), finalURL)

	asset, ok := assets[assetName]
	if !ok || asset.URL == "" {
		return nil, false, fmt.Errorf("网页回退未找到当前平台安装包 %s", assetName)
	}
	if err := validateUpdateURL(asset.URL); err != nil {
		return nil, false, fmt.Errorf("网页回退安装包地址不安全: %w", err)
	}
	release := &Release{
		Tag:         strings.TrimPrefix(tag, "v"),
		Name:        parseReleaseName(string(body)),
		URL:         finalURL.String(),
		PublishedAt: parsePublishedAt(string(body)),
		Asset:       asset,
	}
	if sums, ok := assets[checksumAssetName]; ok {
		if sums.URL != "" {
			if err := validateUpdateURL(sums.URL); err != nil {
				return nil, false, fmt.Errorf("网页回退校验清单地址不安全: %w", err)
			}
		}
		release.Checksum = sums
	}
	if digest, ok := digests[assetName]; ok {
		// 普通网页直接展示 sha256，无需再请求清单文件。
		release.ChecksumData = []byte(fmt.Sprintf("%s  %s\n", digest, assetName))
	} else if release.Checksum.URL == "" {
		return nil, false, fmt.Errorf("网页回退未找到 %s 的哈希或 %s", assetName, checksumAssetName)
	}
	return release, true, nil
}

func (c *Client) httpClient() *http.Client {
	if c == nil || c.HTTP == nil {
		return httpx.NewClient(15 * time.Second)
	}
	return c.HTTP
}

func getPage(ctx context.Context, client *http.Client, rawURL, accept, userAgent, source string) ([]byte, *url.URL, error) {
	if err := validateUpdateURL(rawURL); err != nil {
		return nil, nil, fmt.Errorf("%s地址不安全: %w", source, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("构造%s请求失败: %w", source, err)
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", userAgent)
	resp, err := wrapUpdateHTTPClient(client).Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("访问 GitHub %s失败: %w", source, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, &statusError{Status: resp.StatusCode, Source: source}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxWebPageBytes))
	if err != nil {
		return nil, nil, fmt.Errorf("读取 GitHub %s内容失败: %w", source, err)
	}
	return body, resp.Request.URL, nil
}

type githubRelease struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	Assets      []struct {
		Name               string `json:"name"`
		Size               int64  `json:"size"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

const browserUserAgent = "Mozilla/5.0 (compatible; BailiDesk-updater)"

var (
	releaseTagPathRE = regexp.MustCompile(`/releases/tag/([^/?#]+)`)
	ogTitleRE        = regexp.MustCompile(`(?s)<meta[^>]*property="og:title"[^>]*content="([^"]+)"`)
	relativeTimeRE   = regexp.MustCompile(`(?s)<relative-time[^>]*datetime="([^"]+)"`)
	assetItemRE      = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)
	assetLinkRE      = regexp.MustCompile(`(?s)<a[^>]+href="([^"]+/releases/download/[^"]+)"[^>]*>.*?<span[^>]*>([^<]+)</span>`)
	digestRE         = regexp.MustCompile(`sha256:([0-9a-fA-F]{64})`)
)

func extractTagFromURL(rawURL string) string {
	match := releaseTagPathRE.FindStringSubmatch(rawURL)
	if len(match) < 2 {
		return ""
	}
	tag, err := url.PathUnescape(match[1])
	if err != nil {
		return ""
	}
	return tag
}

func expandedAssetsURL(finalURL *url.URL, tag string) (string, error) {
	u := *finalURL
	idx := strings.LastIndex(u.Path, "/tag/")
	if idx < 0 {
		return "", fmt.Errorf("发布页 URL 不含 tag 路径: %s", finalURL.String())
	}
	u.Path = u.Path[:idx] + "/expanded_assets/" + url.PathEscape(tag)
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func parseExpandedAssets(page string, base *url.URL) (map[string]UpdateAsset, map[string]string) {
	assets := make(map[string]UpdateAsset)
	digests := make(map[string]string)
	for _, item := range assetItemRE.FindAllStringSubmatch(page, -1) {
		link := assetLinkRE.FindStringSubmatch(item[1])
		if len(link) < 3 {
			continue
		}
		name := strings.TrimSpace(html.UnescapeString(link[2]))
		if name == "" {
			continue
		}
		ref, err := url.Parse(html.UnescapeString(link[1]))
		if err != nil {
			continue
		}
		assets[name] = UpdateAsset{Name: name, URL: base.ResolveReference(ref).String()}
		if digest := digestRE.FindStringSubmatch(item[1]); len(digest) == 2 {
			digests[name] = strings.ToLower(digest[1])
		}
	}
	return assets, digests
}

func parseReleaseName(page string) string {
	match := ogTitleRE.FindStringSubmatch(page)
	if len(match) < 2 {
		return ""
	}
	title := strings.TrimSpace(html.UnescapeString(match[1]))
	title = strings.TrimPrefix(title, "Release ")
	if idx := strings.LastIndex(title, " · "); idx >= 0 {
		title = title[:idx]
	}
	return strings.TrimSpace(title)
}

func parsePublishedAt(page string) string {
	match := relativeTimeRE.FindStringSubmatch(page)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

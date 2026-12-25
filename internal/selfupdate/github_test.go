package selfupdate

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
)

func TestAssetNameFor(t *testing.T) {
	cases := map[string]string{
		"windows/amd64": "BailiDesk-windows-amd64-Setup.exe",
		"windows/arm64": "BailiDesk-windows-arm64-Setup.exe",
		"darwin/amd64":  "BailiDesk-macos-amd64.dmg",
		"darwin/arm64":  "BailiDesk-macos-arm64.dmg",
		"linux/amd64":   "BailiDesk-linux-amd64.tar.gz",
		"linux/arm64":   "BailiDesk-linux-arm64.tar.gz",
	}
	for key, want := range cases {
		parts := strings.Split(key, "/")
		got, ok := AssetNameFor(parts[0], parts[1])
		if !ok || got != want {
			t.Fatalf("AssetNameFor(%s)=%q,%v, want %q,true", key, got, ok, want)
		}
	}
	if _, ok := AssetNameFor("plan9", "amd64"); ok {
		t.Fatal("未支持平台不应返回资产名")
	}
}

func TestClientCheckFindsPlatformAsset(t *testing.T) {
	allowTestURLs(t)
	asset, ok := AssetNameFor(runtime.GOOS, runtime.GOARCH)
	if !ok {
		t.Skip("当前平台没有发布资产")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"tag_name": "v0.1.0",
			"name": "BailiDesk v0.1.0",
			"body": "release notes",
			"html_url": "https://example.test/release",
			"published_at": "2026-01-01T00:00:00Z",
			"draft": false,
			"prerelease": false,
			"assets": [
				{"name": %q, "size": 12, "browser_download_url": %q},
				{"name": "SHA256SUMS.txt", "size": 8, "browser_download_url": %q}
			]
		}`, asset, serverURLPlaceholder+"/asset", serverURLPlaceholder+"/checksums")
	}))
	defer server.Close()

	client := &Client{APIURL: server.URL, HTTP: server.Client()}
	release, available, err := client.Check(t.Context(), "0.0.9")
	if err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if !available || release == nil {
		t.Fatal("期望发现新版本")
	}
	if release.Tag != "0.1.0" || release.Asset.Name != asset || release.Checksum.Name != "SHA256SUMS.txt" {
		t.Fatalf("Release 解析错误: %+v", release)
	}
}

// serverURLPlaceholder 在 handler 内由外层闭包替换，避免循环引用声明顺序问题。
const serverURLPlaceholder = "https://example.test"

func TestClientCheckSkipsPrereleaseAndSameVersion(t *testing.T) {
	allowTestURLs(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"tag_name":"v1.0.0-rc.1","prerelease":true,"draft":false,"assets":[]}`)
	}))
	defer server.Close()

	client := &Client{APIURL: server.URL, HTTP: server.Client()}
	release, available, err := client.Check(t.Context(), "0.0.9")
	if err != nil || available || release != nil {
		t.Fatalf("预发布版本应跳过: release=%v available=%v err=%v", release, available, err)
	}
}

func TestClientCheckFallsBackToWebWhenAPIRateLimited(t *testing.T) {
	allowTestURLs(t)
	asset, ok := AssetNameFor(runtime.GOOS, runtime.GOARCH)
	if !ok {
		t.Skip("当前平台没有发布资产")
	}
	digest := strings.Repeat("a", 64)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/latest", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "rate limited")
	})
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/releases/tag/v0.1.0", http.StatusFound)
	})
	mux.HandleFunc("/releases/tag/v0.1.0", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<html><head><meta property="og:title" content="Release BailiDesk v0.1.0 · bailicode/baili-desk"></head><body><relative-time datetime="2026-12-18T07:44:50Z">2026-12-18</relative-time></body></html>`)
	})
	mux.HandleFunc("/releases/expanded_assets/v0.1.0", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `<li><a href="/bailicode/baili-desk/releases/download/v0.1.0/%s"><span class="text-bold">%s</span></a><span>sha256:%s</span></li>`, asset, asset, digest)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := &Client{
		APIURL: server.URL + "/api/latest",
		WebURL: server.URL + "/releases/latest",
		HTTP:   server.Client(),
	}
	release, available, err := client.Check(t.Context(), "0.0.9")
	if err != nil {
		t.Fatalf("API 限流时应回退网页并成功: %v", err)
	}
	if !available || release == nil {
		t.Fatal("期望通过网页回退发现新版本")
	}
	if release.Tag != "0.1.0" || release.Asset.Name != asset {
		t.Fatalf("网页回退解析错误: %+v", release)
	}
	if !strings.Contains(string(release.ChecksumData), digest) {
		t.Fatalf("网页回退应携带 sha256: %q", release.ChecksumData)
	}
	if !strings.Contains(release.Asset.URL, "/download/v0.1.0/"+asset) {
		t.Fatalf("资产 URL 错误: %s", release.Asset.URL)
	}
}

func TestClientCheckDoesNotFallBackOnNonRateLimitError(t *testing.T) {
	allowTestURLs(t)
	webCalled := false
	mux := http.NewServeMux()
	mux.HandleFunc("/api/latest", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		webCalled = true
		w.WriteHeader(http.StatusOK)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := &Client{
		APIURL: server.URL + "/api/latest",
		WebURL: server.URL + "/releases/latest",
		HTTP:   server.Client(),
	}
	if _, _, err := client.Check(t.Context(), "0.0.9"); err == nil {
		t.Fatal("API 500 应返回错误")
	}
	if webCalled {
		t.Fatal("非限流错误不应触发网页回退")
	}
}

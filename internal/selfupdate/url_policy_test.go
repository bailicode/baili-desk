package selfupdate

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func allowTestURLs(t *testing.T) {
	t.Helper()
	orig := validateUpdateURL
	validateUpdateURL = func(string) error { return nil }
	t.Cleanup(func() { validateUpdateURL = orig })
}

func TestDefaultValidateUpdateURL(t *testing.T) {
	allowed := []string{
		"https://api.github.com/repos/bailicode/baili-desk/releases/latest",
		"https://github.com/bailicode/baili-desk/releases/download/v1.0.0/BailiDesk.exe",
		"https://objects.githubusercontent.com/github-production-release-asset-123/asset",
		"https://release-assets.githubusercontent.com/file",
		"https://github-releases.githubusercontent.com/file",
	}
	for _, u := range allowed {
		if err := defaultValidateUpdateURL(u); err != nil {
			t.Errorf("expected allowed URL %q, got error: %v", u, err)
		}
	}

	rejected := []string{
		"",
		"http://github.com/bailicode/baili-desk/releases/latest",
		"https://evil.com/asset.exe",
		"https://evilgithub.com/asset.exe",
		"https://githubusercontent.com/asset.exe",
		"https://user:pass@github.com/asset.exe",
		"ftp://github.com/asset.exe",
		"file:///etc/passwd",
	}
	for _, u := range rejected {
		if err := defaultValidateUpdateURL(u); err == nil {
			t.Errorf("expected rejected URL %q, got nil error", u)
		}
	}
}

func TestWrapUpdateHTTPClientBlocksDisallowedRedirect(t *testing.T) {
	var target *httptest.Server
	target = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("evil"))
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer redirector.Close()

	// Production default validator rejects HTTP loopback redirect targets.
	client := wrapUpdateHTTPClient(redirector.Client())
	if _, err := client.Get(redirector.URL); err == nil || !strings.Contains(err.Error(), "重定向目标被拒绝") {
		t.Fatalf("expected redirect block error, got: %v", err)
	}
}

func TestParseHDIUtilPlistMountPoint(t *testing.T) {
	sample := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
  <key>system-entities</key>
  <array>
    <dict>
      <key>dev-entry</key>
      <string>/dev/disk4s1</string>
      <key>mount-point</key>
      <string>/tmp/.dmg-mount-abc/BailiDesk</string>
    </dict>
  </array>
</dict>
</plist>`
	got, err := parseHDIUtilPlistMountPoint([]byte(sample))
	if err != nil {
		t.Fatalf("parseHDIUtilPlistMountPoint failed: %v", err)
	}
	if got != "/tmp/.dmg-mount-abc/BailiDesk" {
		t.Fatalf("unexpected mount point: %q", got)
	}
	if _, err := parseHDIUtilPlistMountPoint([]byte(`<plist><dict></dict></plist>`)); err == nil {
		t.Fatal("missing mount-point should return error")
	}
}

package selfupdate

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestDownloadAndVerify(t *testing.T) {
	allowTestURLs(t)
	payload := []byte("BailiDesk-update-test-payload")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	dest := t.TempDir()
	asset := UpdateAsset{Name: "BailiDesk-test-asset.bin", URL: server.URL, Size: int64(len(payload))}
	progressCalls := 0
	path, err := Download(t.Context(), server.Client(), asset, dest, func(Progress) { progressCalls++ })
	if err != nil {
		t.Fatalf("Download 失败: %v", err)
	}
	if filepath.Base(path) != asset.Name {
		t.Fatalf("下载文件名错误: %s", path)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(payload) {
		t.Fatalf("下载内容错误: %q, err=%v", got, err)
	}
	if progressCalls == 0 {
		t.Fatal("期望收到下载进度回调")
	}
}

func TestDownloadRejectsSizeMismatch(t *testing.T) {
	allowTestURLs(t)
	payload := []byte("short")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	asset := UpdateAsset{Name: "mismatch.bin", URL: server.URL, Size: int64(len(payload) + 1)}
	if _, err := Download(t.Context(), server.Client(), asset, t.TempDir(), nil); err == nil {
		t.Fatal("长度不符应返回错误")
	}
}

func TestDownloadRejectsExceedingMaxBytesWithoutContentLength(t *testing.T) {
	allowTestURLs(t)
	orig := maxUpdateBytes
	maxUpdateBytes = 1024
	t.Cleanup(func() { maxUpdateBytes = orig })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		flusher, _ := w.(http.Flusher)
		chunk := make([]byte, 512)
		for i := 0; i < 4; i++ {
			_, _ = w.Write(chunk)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer server.Close()

	asset := UpdateAsset{Name: "huge.bin", URL: server.URL, Size: 0}
	dest := t.TempDir()
	if _, err := Download(t.Context(), server.Client(), asset, dest, nil); err == nil {
		t.Fatal("超过 maxUpdateBytes 时应中止下载并返回错误")
	}
	entries, _ := os.ReadDir(dest)
	if len(entries) != 0 {
		t.Fatalf("超限失败后不应残留临时文件，实际: %v", entries)
	}
}

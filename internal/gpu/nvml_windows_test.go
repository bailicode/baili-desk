//go:build windows

package gpu

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveNVMLFallbackPathsAreAbsoluteAndTrusted(t *testing.T) {
	paths := resolveNVMLFallbackPaths(`D:\Windows`, `E:\Program Files`)
	if len(paths) != 2 {
		t.Fatalf("expected 2 fallback paths, got %d: %v", len(paths), paths)
	}
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			t.Fatalf("fallback path must be absolute: %q", p)
		}
		if !strings.HasSuffix(strings.ToLower(p), "nvml.dll") {
			t.Fatalf("unexpected DLL name in path: %q", p)
		}
	}
	if !strings.Contains(strings.ToLower(paths[0]), `system32\nvml.dll`) {
		t.Fatalf("first fallback should be System32, got %q", paths[0])
	}
	if !strings.Contains(strings.ToLower(paths[1]), `nvidia corporation\nvsmi\nvml.dll`) {
		t.Fatalf("second fallback should be NVIDIA NVSMI, got %q", paths[1])
	}

	// Empty env vars must still resolve to safe absolute defaults.
	defaults := resolveNVMLFallbackPaths("", "")
	if len(defaults) != 2 || !filepath.IsAbs(defaults[0]) || !filepath.IsAbs(defaults[1]) {
		t.Fatalf("default fallback paths invalid: %v", defaults)
	}
}

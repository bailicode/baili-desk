//go:build windows

package winui

import (
	"reflect"
	"testing"
)

func TestCollectWebViewDescendants(t *testing.T) {
	entries := []procEntry{
		{pid: 100, ppid: 1, name: "BailiDesk.exe"},
		{pid: 200, ppid: 100, name: "msedgewebview2.exe"},
		{pid: 201, ppid: 200, name: "MSEDGEWEBVIEW2.EXE"},
		{pid: 202, ppid: 200, name: "msedgewebview2.exe"},
		{pid: 203, ppid: 200, name: "helper.exe"},
		{pid: 204, ppid: 203, name: "msedgewebview2.exe"},
		{pid: 900, ppid: 50, name: "msedgewebview2.exe"}, // unrelated tree
		{pid: 999, ppid: 999, name: "msedgewebview2.exe"}, // self-parent guard
	}
	got := collectWebViewDescendants(entries, 100)
	want := []uint32{200, 201, 202, 204}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

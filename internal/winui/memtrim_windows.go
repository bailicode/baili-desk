//go:build windows

package winui

import (
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32MemTrim              = windows.NewLazySystemDLL("kernel32.dll")
	procSetProcessWorkingSetSize = kernel32MemTrim.NewProc("SetProcessWorkingSetSizeEx")
)

type procEntry struct {
	pid  uint32
	ppid uint32
	name string
}

// collectWebViewDescendants returns all descendant PIDs of rootPID whose
// executable name matches msedgewebview2.exe (case-insensitive).
func collectWebViewDescendants(entries []procEntry, rootPID uint32) []uint32 {
	if rootPID == 0 || len(entries) == 0 {
		return nil
	}
	children := make(map[uint32][]procEntry, len(entries))
	for _, e := range entries {
		if e.pid == 0 || e.pid == e.ppid {
			continue
		}
		children[e.ppid] = append(children[e.ppid], e)
	}
	visited := map[uint32]bool{rootPID: true}
	queue := []uint32{rootPID}
	var out []uint32
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, ch := range children[cur] {
			if visited[ch.pid] {
				continue
			}
			visited[ch.pid] = true
			queue = append(queue, ch.pid)
			if strings.EqualFold(ch.name, "msedgewebview2.exe") {
				out = append(out, ch.pid)
			}
		}
	}
	return out
}

func trimHandleWorkingSet(h windows.Handle) bool {
	if procSetProcessWorkingSetSize.Find() != nil {
		return false
	}
	all := ^uintptr(0)
	r1, _, _ := procSetProcessWorkingSetSize.Call(uintptr(h), all, all, 0)
	return r1 != 0
}

// TrimProcessWorkingSet gently asks Windows to reclaim unused pages from the
// current Go process working set when idle or hidden in the system tray.
func TrimProcessWorkingSet() {
	h, err := windows.GetCurrentProcess()
	if err != nil {
		return
	}
	_ = trimHandleWorkingSet(h)
}

// TrimAppProcessTree gently trims the current Go process and all descendant
// msedgewebview2.exe child processes so Windows reclaims cold startup/tab pages.
// Returns the number of processes successfully trimmed.
func TrimAppProcessTree() int {
	trimmed := 0
	if h, err := windows.GetCurrentProcess(); err == nil && trimHandleWorkingSet(h) {
		trimmed++
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return trimmed
	}
	defer func() { _ = windows.CloseHandle(snap) }()

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snap, &pe); err != nil {
		return trimmed
	}
	entries := make([]procEntry, 0, 128)
	for {
		entries = append(entries, procEntry{
			pid:  pe.ProcessID,
			ppid: pe.ParentProcessID,
			name: windows.UTF16ToString(pe.ExeFile[:]),
		})
		if err := windows.Process32Next(snap, &pe); err != nil {
			break
		}
	}

	rootPID := uint32(os.Getpid())
	const access = windows.PROCESS_SET_QUOTA | windows.PROCESS_QUERY_LIMITED_INFORMATION
	for _, pid := range collectWebViewDescendants(entries, rootPID) {
		h, err := windows.OpenProcess(access, false, pid)
		if err != nil {
			continue
		}
		if trimHandleWorkingSet(h) {
			trimmed++
		}
		_ = windows.CloseHandle(h)
	}
	return trimmed
}

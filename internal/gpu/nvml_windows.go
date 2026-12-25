//go:build windows

package gpu

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// nvmlMemory matches the C ABI of nvmlMemory_t (24 bytes: 3x uint64).
type nvmlMemory struct {
	Total uint64
	Free  uint64
	Used  uint64
}

const (
	nvmlSuccess                = 0
	nvmlTemperatureGPU         = 0
	nvmlDeviceNameBufferLength = 96
)

// nvmlReader loads nvml.dll dynamically in pure Go (zero CGO, zero subprocesses)
// to read NVIDIA temperature, power, fan speed, and VRAM capacity in <0.2ms.
type nvmlReader struct {
	mu          sync.Mutex
	probed      bool
	inited      bool
	dll         *windows.LazyDLL
	procInit    *windows.LazyProc
	procShut    *windows.LazyProc
	procCount   *windows.LazyProc
	procHandle  *windows.LazyProc
	procName    *windows.LazyProc
	procMem     *windows.LazyProc
	procTemp    *windows.LazyProc
	procPower   *windows.LazyProc
	procEnfLim  *windows.LazyProc
	procMgmtLim *windows.LazyProc
	procFan     *windows.LazyProc
	device      uintptr
	name        string
}

// resolveNVMLFallbackPaths returns absolute, trusted fallback paths for nvml.dll
// (never bare relative filenames, which would allow DLL search-order hijacking).
func resolveNVMLFallbackPaths(sysRoot, progFiles string) []string {
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	if progFiles == "" {
		progFiles = `C:\Program Files`
	}
	candidates := []string{
		filepath.Join(sysRoot, "System32", "nvml.dll"),
		filepath.Join(progFiles, "NVIDIA Corporation", "NVSMI", "nvml.dll"),
	}
	out := make([]string, 0, len(candidates))
	for _, p := range candidates {
		if filepath.IsAbs(p) {
			out = append(out, p)
		}
	}
	return out
}

func nvmlCandidateLoaders() []*windows.LazyDLL {
	loaders := []*windows.LazyDLL{
		// LOAD_LIBRARY_SEARCH_SYSTEM32 via NewLazySystemDLL prevents loading a
		// hijacked nvml.dll placed beside BailiDesk.exe (e.g. in Downloads/).
		windows.NewLazySystemDLL("nvml.dll"),
	}
	for _, path := range resolveNVMLFallbackPaths(os.Getenv("SystemRoot"), os.Getenv("ProgramFiles")) {
		loaders = append(loaders, windows.NewLazyDLL(path))
	}
	return loaders
}

func (n *nvmlReader) initLocked() bool {
	if n.probed {
		return n.inited
	}
	n.probed = true

	for _, dll := range nvmlCandidateLoaders() {
		if err := dll.Load(); err != nil {
			continue
		}
		procInit := dll.NewProc("nvmlInit_v2")
		procShut := dll.NewProc("nvmlShutdown")
		procCount := dll.NewProc("nvmlDeviceGetCount_v2")
		procHandle := dll.NewProc("nvmlDeviceGetHandleByIndex_v2")
		procName := dll.NewProc("nvmlDeviceGetName")
		procMem := dll.NewProc("nvmlDeviceGetMemoryInfo")
		procTemp := dll.NewProc("nvmlDeviceGetTemperature")
		procPower := dll.NewProc("nvmlDeviceGetPowerUsage")
		procEnfLim := dll.NewProc("nvmlDeviceGetEnforcedPowerLimit")
		procMgmtLim := dll.NewProc("nvmlDeviceGetPowerManagementLimit")
		procFan := dll.NewProc("nvmlDeviceGetFanSpeed")

		if procInit.Find() != nil || procHandle.Find() != nil || procShut.Find() != nil {
			continue
		}
		ret, _, _ := procInit.Call()
		if ret != nvmlSuccess {
			continue
		}
		if procCount.Find() == nil {
			var count uint32
			if r, _, _ := procCount.Call(uintptr(unsafe.Pointer(&count))); r != nvmlSuccess || count == 0 {
				_, _, _ = procShut.Call()
				continue
			}
		}
		var dev uintptr
		if r, _, _ := procHandle.Call(0, uintptr(unsafe.Pointer(&dev))); r != nvmlSuccess || dev == 0 {
			_, _, _ = procShut.Call()
			continue
		}

		n.dll = dll
		n.procInit = procInit
		n.procShut = procShut
		n.procCount = procCount
		n.procHandle = procHandle
		n.procName = procName
		n.procMem = procMem
		n.procTemp = procTemp
		n.procPower = procPower
		n.procEnfLim = procEnfLim
		n.procMgmtLim = procMgmtLim
		n.procFan = procFan
		n.device = dev
		n.inited = true

		if procName.Find() == nil {
			var buf [nvmlDeviceNameBufferLength]byte
			if r, _, _ := procName.Call(dev, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))); r == nvmlSuccess {
				if idx := bytes.IndexByte(buf[:], 0); idx >= 0 {
					n.name = string(buf[:idx])
				} else {
					n.name = string(buf[:])
				}
			}
		}
		return true
	}
	return false
}

func (n *nvmlReader) available() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.initLocked()
}

func (n *nvmlReader) sample() (nvStats, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.initLocked() {
		return nvStats{}, false
	}

	st := nvStats{name: n.name}
	if n.procMem.Find() == nil {
		var mem nvmlMemory
		if r, _, _ := n.procMem.Call(n.device, uintptr(unsafe.Pointer(&mem))); r == nvmlSuccess {
			st.memTotalBytes = mem.Total
		}
	}
	if n.procTemp.Find() == nil {
		var temp uint32
		if r, _, _ := n.procTemp.Call(n.device, nvmlTemperatureGPU, uintptr(unsafe.Pointer(&temp))); r == nvmlSuccess {
			st.tempC = float64(temp)
			st.hasTemp = true
		}
	}
	if n.procPower.Find() == nil {
		var mw uint32
		if r, _, _ := n.procPower.Call(n.device, uintptr(unsafe.Pointer(&mw))); r == nvmlSuccess {
			st.powerW = float64(mw) / 1000.0
			var lim uint32
			limOK := false
			if n.procEnfLim.Find() == nil {
				if lr, _, _ := n.procEnfLim.Call(n.device, uintptr(unsafe.Pointer(&lim))); lr == nvmlSuccess && lim > 0 {
					limOK = true
				}
			}
			if !limOK && n.procMgmtLim.Find() == nil {
				if lr, _, _ := n.procMgmtLim.Call(n.device, uintptr(unsafe.Pointer(&lim))); lr == nvmlSuccess && lim > 0 {
					limOK = true
				}
			}
			if limOK {
				st.powerLimitW = float64(lim) / 1000.0
				st.hasPower = true
			}
		}
	}
	if n.procFan.Find() == nil {
		var fan uint32
		if r, _, _ := n.procFan.Call(n.device, uintptr(unsafe.Pointer(&fan))); r == nvmlSuccess {
			st.fanPercent = float64(fan)
			st.hasFan = true
		}
	}
	return st, true
}

func (n *nvmlReader) close() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.inited && n.procShut != nil {
		_, _, _ = n.procShut.Call()
	}
	n.inited = false
	n.device = 0
}

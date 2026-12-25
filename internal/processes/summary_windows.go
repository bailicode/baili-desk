//go:build windows

package processes

import (
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procGetSystemTimes = kernel32DLL.NewProc("GetSystemTimes")

type systemSummarySampler struct {
	havePrev   bool
	prevIdle   uint64
	prevKernel uint64
	prevUser   uint64
}

func (ss *systemSummarySampler) sample(gpu GPUContext) HostSummary {
	out := HostSummary{
		GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
		LogicalCPUs: normalizeCPUs(runtime.NumCPU()),
		GPU:         gpu,
	}

	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	ret, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st)))
	if ret == 0 {
		out.Message = err.Error()
		return out
	}
	out.TotalMemoryBytes = st.TotalPhys
	if st.TotalPhys >= st.AvailPhys {
		out.MemoryBytes = st.TotalPhys - st.AvailPhys
	}
	if st.TotalPhys > 0 {
		out.MemoryPercent = round1(clamp100(float64(out.MemoryBytes) / float64(st.TotalPhys) * 100))
	}

	var idle, kernel, user windows.Filetime
	r, _, err := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idle)),
		uintptr(unsafe.Pointer(&kernel)),
		uintptr(unsafe.Pointer(&user)),
	)
	if r == 0 {
		out.Message = err.Error()
		return out
	}
	curIdle := uint64(filetimeTicks(idle))
	curKernel := uint64(filetimeTicks(kernel))
	curUser := uint64(filetimeTicks(user))

	out.Available = true
	if !ss.havePrev {
		ss.havePrev = true
		ss.prevIdle = curIdle
		ss.prevKernel = curKernel
		ss.prevUser = curUser
		out.Warming = true
		return out
	}
	out.CPUPercent = round1(calcSystemCPUPercent(
		ss.prevIdle, ss.prevKernel, ss.prevUser,
		curIdle, curKernel, curUser,
	))
	ss.prevIdle = curIdle
	ss.prevKernel = curKernel
	ss.prevUser = curUser
	return out
}

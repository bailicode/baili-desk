//go:build windows

package gpu

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// ---------------------------------------------------------------------------
// PDH 性能计数器绑定
//
// 为什么用 PDH 而不是 netstat 式的文本解析或厂商 SDK：
//   - GPU Engine / GPU Adapter Memory / GPU Process Memory 三组计数器由 WDDM
//     提供，NVIDIA / AMD / Intel 全通用，不需要引入 CUDA 或厂商 SDK；
//   - 直接拿到结构化数值，没有本地化编码与文本格式的坑
//     （nvidia-smi 仅用于拿 WDDM 计数器不提供的温度/功耗/风扇）。
// ---------------------------------------------------------------------------

// 计数器路径。使用 AddEnglishCounter 加载，中文系统下同样有效。
const (
	ctrGPUEngine        = `\GPU Engine(*)\Utilization Percentage`
	ctrAdapterDedicated = `\GPU Adapter Memory(*)\Dedicated Usage`
	ctrAdapterShared    = `\GPU Adapter Memory(*)\Shared Usage`
	// 逐进程专用显存用 Local Usage（物理驻留）而不是 Dedicated Usage（提交/预留）。
	// 后者是 VidMm 的 commit 口径，可合法超过物理显存；Windows 自身也已知会虚高
	// （KB4490156），把它当「占用」会显示数百 GB。
	ctrProcessLocal  = `\GPU Process Memory(*)\Local Usage`
	ctrProcessShared = `\GPU Process Memory(*)\Shared Usage`
)

// PDH 常量。
const (
	// pdhFmtDouble 以 double 取值。
	pdhFmtDouble = 0x00000200
	// pdhFmtNoCap100 关闭 100% 封顶，否则多个并行引擎叠加时会被截断。
	pdhFmtNoCap100 = 0x00008000
	// pdhMoreData 缓冲区不足，需要按返回的 size 重新申请。
	pdhMoreData = 0x800007D2

	// pdhStatusValid 有效数据；pdhStatusNew 新数据（也是有效值）。
	pdhStatusValid = 0
	pdhStatusNew   = 1
)

var (
	pdhDLL                          = windows.NewLazySystemDLL("pdh.dll")
	procPdhOpenQuery                = pdhDLL.NewProc("PdhOpenQueryW")
	procPdhAddEnglishCounter        = pdhDLL.NewProc("PdhAddEnglishCounterW")
	procPdhCollectQueryData         = pdhDLL.NewProc("PdhCollectQueryData")
	procPdhGetFormattedCounterArray = pdhDLL.NewProc("PdhGetFormattedCounterArrayW")
	procPdhCloseQuery               = pdhDLL.NewProc("PdhCloseQuery")

	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

// memoryStatusEx 对应 MEMORYSTATUSEX。
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// pdhValue 对应 PDH_FMT_COUNTERVALUE。
//
// 结构体里的 CStatus 后有一个 4 字节空洞，随后是 8 字节的 union；
// 这里直接按 double 取值，其余 union 分支用不到。
type pdhValue struct {
	Status uint32
	_      uint32
	Value  float64
}

// pdhItem 对应 PDH_FMT_COUNTERVALUE_ITEM_W。
//
// szName 指向的字符串位于 PDH 内部缓冲，下一次取值前一直有效。
type pdhItem struct {
	Name  *uint16
	Value pdhValue
}

// windowsCollector Windows 下的 GPU 采集器。
type windowsCollector struct {
	nv *nvidiaSampler

	query           uintptr
	summaryQuery    uintptr
	counters        map[string]uintptr
	summaryCounters map[string]uintptr
	pdhBuf          []byte

	device        Device
	caps          Capabilities
	message       string
	sensorMu      sync.Mutex
	sensorChecked bool
	sensorOK      bool
}

// newCollector 建立 PDH 查询并预热一次。
func newCollector() (collector, error) {
	c := &windowsCollector{
		nv:              &nvidiaSampler{},
		counters:        make(map[string]uintptr, 6),
		summaryCounters: make(map[string]uintptr, 2),
	}

	var handle uintptr
	if ret, _, _ := procPdhOpenQuery.Call(0, 0, uintptr(unsafe.Pointer(&handle))); ret != 0 {
		return nil, fmt.Errorf("初始化 GPU 计数器失败（PdhOpenQuery 返回 0x%X）", uint32(ret))
	}
	c.query = handle

	paths := []string{
		ctrGPUEngine,
		ctrAdapterDedicated,
		ctrAdapterShared,
		ctrProcessLocal,
		ctrProcessShared,
	}
	var missing []string
	for _, p := range paths {
		if err := c.addCounter(p); err != nil {
			missing = append(missing, p)
		}
	}
	if len(missing) == len(paths) {
		procPdhCloseQuery.Call(c.query)
		c.query = 0
		return nil, errors.New("本机没有可用的 GPU 性能计数器（可能未安装显卡驱动）")
	}
	if len(missing) > 0 {
		c.message = "以下计数器不可用：" + strings.Join(missing, "、")
	}

	// Lightweight summary query: adapter VRAM only (no engine/process wildcard expansion).
	var sumHandle uintptr
	if ret, _, _ := procPdhOpenQuery.Call(0, 0, uintptr(unsafe.Pointer(&sumHandle))); ret == 0 {
		c.summaryQuery = sumHandle
		for _, p := range []string{ctrAdapterDedicated, ctrAdapterShared} {
			if ptr, err := windows.UTF16PtrFromString(p); err == nil {
				var h uintptr
				if r, _, _ := procPdhAddEnglishCounter.Call(sumHandle, uintptr(unsafe.Pointer(ptr)), 0, uintptr(unsafe.Pointer(&h))); r == 0 {
					c.summaryCounters[p] = h
				}
			}
		}
		if len(c.summaryCounters) == 0 {
			procPdhCloseQuery.Call(c.summaryQuery)
			c.summaryQuery = 0
		} else {
			procPdhCollectQueryData.Call(c.summaryQuery)
		}
	}

	// 预热：Utilization Percentage 是速率型计数器，需要两次采样才有差值。
	// 这里先取一次，首个真实采样点才不会是 0。
	procPdhCollectQueryData.Call(c.query)

	return c, nil
}

// addCounter 以英文计数名加载计数器。
//
// 用 PdhAddEnglishCounterW 而不是 PdhAddCounterW：前者不受系统语言影响，
// 中文 Windows 上也不会因为计数器名被本地化而加载失败。
func (c *windowsCollector) addCounter(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	var h uintptr
	if ret, _, _ := procPdhAddEnglishCounter.Call(
		c.query,
		uintptr(unsafe.Pointer(p)),
		0,
		uintptr(unsafe.Pointer(&h)),
	); ret != 0 {
		return fmt.Errorf("加载计数器 %s 失败（0x%X）", path, uint32(ret))
	}
	c.counters[path] = h
	return nil
}

// Devices 取显卡名称与显存上限（仅读取注册表，冷启动绝不加载 nvml.dll 或拉起子进程）。
//
// 显存上限使用注册表 HardwareInformation.qwMemorySize（通用、64 位无溢出），
// 避免在冷启动阶段触发 NVML 22 MiB 驱动映像常驻。
// 注意不能用 Win32_VideoController.AdapterRAM：它是 32 位字段，
// 显存超过 4 GB 的卡会溢出成错误值。
func (c *windowsCollector) Devices() ([]Device, error) {
	dev := Device{Source: "unknown"}

	if name, vram, ok := registryPrimaryGPU(); ok {
		dev.Name = name
		if vram > 0 {
			dev.DedicatedTotalBytes = vram
			dev.Source = "registry"
		}
	}

	if dev.Name == "" {
		dev.Name = "未知显卡"
	}
	if dev.Vendor == "" {
		dev.Vendor = guessVendor(dev.Name)
	}

	// 共享显存上限：WDDM 允许显卡借用最多一半物理内存，任务管理器口径一致。
	if total, err := physicalMemory(); err == nil {
		dev.SharedTotalBytes = total / 2
	}

	c.device = dev
	return []Device{dev}, nil
}

// Sample 采集一个时刻的全部指标与进程占用。
func (c *windowsCollector) Sample() (Point, []ProcessUsage, error) {
	return c.SampleWithOptions(SampleOptions{
		NeedProcesses: true,
		NeedSensors:   true,
		NeedNames:     true,
	})
}

// SampleSummary collects only adapter-level dedicated/shared VRAM counters.
func (c *windowsCollector) SampleSummary() (uint64, uint64, error) {
	q := c.summaryQuery
	cmap := c.summaryCounters
	if q == 0 || len(cmap) == 0 {
		q = c.query
		cmap = c.counters
	}
	if q == 0 {
		return 0, 0, errors.New("GPU 计数器未初始化")
	}
	if ret, _, _ := procPdhCollectQueryData.Call(q); ret != 0 {
		return 0, 0, fmt.Errorf("读取 GPU 显存计数器失败（0x%X）", uint32(ret))
	}
	var ded, sh uint64
	if h, ok := cmap[ctrAdapterDedicated]; ok {
		if vals, err := pdhReadArray(h, &c.pdhBuf); err == nil {
			ded = sumValues(vals)
		}
	}
	if h, ok := cmap[ctrAdapterShared]; ok {
		if vals, err := pdhReadArray(h, &c.pdhBuf); err == nil {
			sh = sumValues(vals)
		}
	}
	return ded, sh, nil
}

// SampleWithOptions selectively reads PDH counters, process names, and GPU sensors.
func (c *windowsCollector) SampleWithOptions(opts SampleOptions) (Point, []ProcessUsage, error) {
	var p Point
	if c.query == 0 {
		return p, nil, errors.New("GPU 计数器未初始化")
	}
	if ret, _, _ := procPdhCollectQueryData.Call(c.query); ret != 0 {
		return p, nil, fmt.Errorf("读取 GPU 计数器失败（0x%X）", uint32(ret))
	}

	engines, engineErr := c.read(ctrGPUEngine)
	adapterDedicated, _ := c.read(ctrAdapterDedicated)
	adapterShared, _ := c.read(ctrAdapterShared)

	if engineErr != nil && len(adapterDedicated) == 0 {
		return p, nil, engineErr
	}

	p.GPUPercent = overallUtilization(engines)
	p.DedicatedUsedBytes = sumValues(adapterDedicated)
	p.SharedUsedBytes = sumValues(adapterShared)

	var procs []ProcessUsage
	if opts.NeedProcesses {
		processLocal, _ := c.read(ctrProcessLocal)
		processShared, _ := c.read(ctrProcessShared)
		var names map[uint32]string
		if opts.NeedNames {
			if opts.ProcessNames != nil {
				names = opts.ProcessNames
			} else {
				names = processNameMap()
			}
		}
		procs = aggregateProcessesWithNames(engines, processLocal, processShared, names)
	}

	// Only query vendor sensors (isolated NVML worker or throttled nvidia-smi fallback) when requested.
	if opts.NeedSensors {
		st := c.nv.refresh()
		c.sensorMu.Lock()
		c.sensorChecked = true
		c.sensorOK = st.name != ""
		c.sensorMu.Unlock()
		if st.name != "" {
			p.TempC = st.tempC
			p.PowerW = st.powerW
			p.PowerLimitW = st.powerLimitW
			p.FanPercent = st.fanPercent
			c.caps = Capabilities{
				Temperature: st.hasTemp,
				Power:       st.hasPower,
				Fan:         st.hasFan,
			}
		}
	}

	return p, procs, nil
}

func (c *windowsCollector) Capabilities() Capabilities { return c.caps }

func (c *windowsCollector) Message() string {
	if c.message != "" {
		return c.message
	}
	c.sensorMu.Lock()
	checked, ok := c.sensorChecked, c.sensorOK
	c.sensorMu.Unlock()
	if checked && !ok {
		return "未找到 NVML 或 nvidia-smi，温度 / 功耗 / 风扇不可采集（使用率与显存不受影响）"
	}
	return ""
}

// ReleaseSensors stops the isolated NVML sensor worker so Windows immediately
// reclaims the ~22 MiB NVML driver footprint when leaving the GPU monitor page.
func (c *windowsCollector) ReleaseSensors() {
	if c.nv != nil {
		c.nv.releaseSensors()
	}
}

// Close 关闭 PDH 查询句柄与 NVML 会话。
func (c *windowsCollector) Close() error {
	if c.summaryQuery != 0 {
		procPdhCloseQuery.Call(c.summaryQuery)
		c.summaryQuery = 0
	}
	if c.query != 0 {
		procPdhCloseQuery.Call(c.query)
		c.query = 0
	}
	c.pdhBuf = nil
	if c.nv != nil {
		c.nv.close()
	}
	return nil
}

// read 读取一个数组型计数器的全部实例值。
func (c *windowsCollector) read(path string) (map[string]float64, error) {
	h, ok := c.counters[path]
	if !ok {
		return nil, fmt.Errorf("计数器未注册: %s", path)
	}
	return pdhReadArray(h, &c.pdhBuf)
}

// pdhReadArray 取多实例计数器的所有实例，复用 caller 提供的 scratch buffer。
func pdhReadArray(counter uintptr, scratch *[]byte) (map[string]float64, error) {
	format := uintptr(pdhFmtDouble | pdhFmtNoCap100)

	var size, count uint32
	ret, _, _ := procPdhGetFormattedCounterArray.Call(
		counter, format,
		uintptr(unsafe.Pointer(&size)),
		uintptr(unsafe.Pointer(&count)),
		0,
	)
	switch uint32(ret) {
	case 0:
		return map[string]float64{}, nil
	case uint32(pdhMoreData):
	default:
		return nil, fmt.Errorf("读取计数器数组失败（0x%X）", uint32(ret))
	}
	if size == 0 || count == 0 {
		return map[string]float64{}, nil
	}

	var buf []byte
	if scratch != nil {
		if cap(*scratch) < int(size) || (cap(*scratch) > 256<<10 && int(size) < 64<<10) {
			*scratch = make([]byte, size)
		} else {
			*scratch = (*scratch)[:size]
		}
		buf = *scratch
	} else {
		buf = make([]byte, size)
	}
	ret, _, _ = procPdhGetFormattedCounterArray.Call(
		counter, format,
		uintptr(unsafe.Pointer(&size)),
		uintptr(unsafe.Pointer(&count)),
		uintptr(unsafe.Pointer(&buf[0])),
	)
	if ret != 0 {
		return nil, fmt.Errorf("读取计数器数组失败（0x%X）", uint32(ret))
	}

	out := make(map[string]float64, count)
	itemSize := unsafe.Sizeof(pdhItem{})
	for i := uint32(0); i < count; i++ {
		off := uintptr(i) * itemSize
		if off+itemSize > uintptr(len(buf)) {
			break
		}
		it := (*pdhItem)(unsafe.Pointer(&buf[off]))
		if it.Value.Status != pdhStatusValid && it.Value.Status != pdhStatusNew {
			continue
		}
		if it.Name == nil {
			continue
		}
		out[windows.UTF16PtrToString(it.Name)] = it.Value.Value
	}
	return out, nil
}

// overallUtilization 把引擎实例折算成「GPU 总体使用率」。
//
// 口径与任务管理器一致：同类型的多个物理引擎并行工作，利用率相加后封顶
// 100%；不同类型的引擎（3D / Copy / VideoDecode…）是互不重叠的工作，
// 取其中最高的一个作为总体占用，而不是全部相加。
func overallUtilization(engines map[string]float64) float64 {
	if len(engines) == 0 {
		return 0
	}
	byLuid := make(map[string]map[string]float64, 2)
	for inst, v := range engines {
		_, luid, engType, ok := parseEngineInstance(inst)
		if !ok {
			continue
		}
		m := byLuid[luid]
		if m == nil {
			m = make(map[string]float64, 6)
			byLuid[luid] = m
		}
		m[engType] += v
	}

	var best float64
	for _, byType := range byLuid {
		for _, v := range byType {
			if v > 100 {
				v = 100
			}
			if v > best {
				best = v
			}
		}
	}
	return round1(best)
}

// aggregateProcesses 按 PID 合并引擎占用与物理驻留显存（Local Usage），输出排序后的进程列表。
func aggregateProcesses(engines, procLocal, procShared map[string]float64) []ProcessUsage {
	return aggregateProcessesWithNames(engines, procLocal, procShared, processNameMap())
}

func aggregateProcessesWithNames(engines, procLocal, procShared map[string]float64, names map[uint32]string) []ProcessUsage {
	type acc struct {
		gpu    float64
		ded    uint64
		shared uint64
	}
	agg := make(map[int]*acc, 32)
	ensure := func(pid int) *acc {
		a := agg[pid]
		if a == nil {
			a = &acc{}
			agg[pid] = a
		}
		return a
	}

	for inst, v := range engines {
		pid, _, _, ok := parseEngineInstance(inst)
		if !ok {
			continue
		}
		ensure(pid).gpu += v
	}
	for inst, v := range procLocal {
		pid, _, ok := parseProcMemInstance(inst)
		if !ok {
			continue
		}
		ensure(pid).ded += toBytes(v)
	}
	for inst, v := range procShared {
		pid, _, ok := parseProcMemInstance(inst)
		if !ok {
			continue
		}
		ensure(pid).shared += toBytes(v)
	}

	out := make([]ProcessUsage, 0, len(agg))
	for pid, a := range agg {
		gpu := a.gpu
		if gpu > 100 {
			gpu = 100
		}
		// 过滤纯噪声：占用低于 0.05% 且没占显存的记录
		if gpu < 0.05 && a.ded == 0 && a.shared == 0 {
			continue
		}
		var name string
		if names != nil {
			name = names[uint32(pid)]
		}
		if name == "" {
			name = "进程 " + strconv.Itoa(pid)
		}
		out = append(out, ProcessUsage{
			PID:                pid,
			Name:               name,
			GPUPercent:         round1(gpu),
			DedicatedUsedBytes: a.ded,
			SharedUsedBytes:    a.shared,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].GPUPercent != out[j].GPUPercent {
			return out[i].GPUPercent > out[j].GPUPercent
		}
		if out[i].DedicatedUsedBytes != out[j].DedicatedUsedBytes {
			return out[i].DedicatedUsedBytes > out[j].DedicatedUsedBytes
		}
		return out[i].PID < out[j].PID
	})
	return out
}

// toBytes 把计数器返回的 double 字节数转成 uint64，负值归零。
func toBytes(v float64) uint64 {
	if v <= 0 {
		return 0
	}
	return uint64(v)
}

func sumValues(m map[string]float64) uint64 {
	var total float64
	for _, v := range m {
		if v > 0 {
			total += v
		}
	}
	return uint64(total)
}

func round1(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return float64(int64(v*10+0.5)) / 10
}

// processNameMap 一次性取回所有进程的映像名。
//
// 与 internal/ports 同源：用快照而不是逐个 OpenProcess，
// 这样 System 之类的内核进程也能拿到名字。
func processNameMap() map[uint32]string {
	out := make(map[uint32]string, 256)

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(snap)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		out[pe.ProcessID] = windows.UTF16ToString(pe.ExeFile[:])
	}
	return out
}

// physicalMemory 返回物理内存总量（字节）。
//
// x/sys/windows 没有导出 GlobalMemoryStatusEx，这里自行绑定 kernel32。
// 共享显存上限要靠它算：WDDM 允许显卡借用最多一半物理内存。
func physicalMemory() (uint64, error) {
	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	ret, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st)))
	if ret == 0 {
		return 0, err
	}
	return st.TotalPhys, nil
}

// registryPrimaryGPU 从注册表读取显卡型号与物理显存。
//
// 显存上限取 HardwareInformation.qwMemorySize（QWORD）：
// 它是驱动上报的真实容量，不会像 WMI 的 AdapterRAM 那样在 >4 GB 时溢出。
func registryPrimaryGPU() (string, uint64, bool) {
	const classPath = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`

	root, err := registry.OpenKey(registry.LOCAL_MACHINE, classPath, registry.READ|registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return "", 0, false
	}
	defer root.Close()

	subkeys, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return "", 0, false
	}

	var bestName string
	var bestVRAM uint64
	for _, sub := range subkeys {
		// 显卡实例子键固定是 0000 / 0001 … 这样的四位数字
		if len(sub) != 4 || !allDigits(sub) {
			continue
		}
		k, err := registry.OpenKey(root, sub, registry.READ)
		if err != nil {
			continue
		}
		desc, _, _ := k.GetStringValue("DriverDesc")
		vram, _, vErr := k.GetIntegerValue("HardwareInformation.qwMemorySize")
		k.Close()
		if vErr != nil || vram == 0 {
			continue
		}
		if vram > bestVRAM {
			bestVRAM, bestName = vram, desc
		}
	}
	if bestVRAM == 0 {
		return "", 0, false
	}
	return bestName, bestVRAM, true
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

func guessVendor(name string) string {
	l := strings.ToLower(name)
	switch {
	case strings.Contains(l, "nvidia"), strings.Contains(l, "geforce"),
		strings.Contains(l, "rtx"), strings.Contains(l, "quadro"):
		return "NVIDIA"
	case strings.Contains(l, "amd"), strings.Contains(l, "radeon"):
		return "AMD"
	case strings.Contains(l, "intel"), strings.Contains(l, "arc"):
		return "Intel"
	}
	return "其他"
}

// ---------------------------------------------------------------------------
// nvidia-smi：补 WDDM 计数器没有的温度 / 功耗 / 风扇
// ---------------------------------------------------------------------------

// nvStats 一次 nvidia-smi 查询的结果。
type nvStats struct {
	name          string
	memTotalBytes uint64
	tempC         float64
	powerW        float64
	powerLimitW   float64
	fanPercent    float64
	hasTemp       bool
	hasPower      bool
	hasFan        bool
}

const minNVSMIInterval = 3 * time.Second

// nvidiaSampler runs NVML inside an isolated on-demand child process ("_nvml-sensor")
// so the main process never maps nvml.dll (~22 MiB permanent footprint), and falls
// back to throttled nvidia-smi.exe (at most once per 3s) when the worker is unavailable.
type nvidiaSampler struct {
	mu       sync.Mutex
	worker   nvmlWorkerClient
	path     string
	resolved bool
	stats    nvStats
	lastAt   time.Time
}

func (n *nvidiaSampler) releaseSensors() {
	n.worker.stop()
}

func (n *nvidiaSampler) close() {
	n.worker.stop()
}

// refresh 查询显卡温度/功耗/风扇，优先走隔离 NVML 子进程，回退到节流后的 nvidia-smi。
func (n *nvidiaSampler) refresh() nvStats {
	if st, ok := n.worker.sample(); ok {
		n.mu.Lock()
		if st.name != "" {
			n.stats = st
		}
		n.lastAt = time.Now()
		n.mu.Unlock()
		return st
	}

	n.mu.Lock()
	defer n.mu.Unlock()

	bin := n.resolveLocked()
	if bin == "" {
		return nvStats{}
	}
	if !n.lastAt.IsZero() && time.Since(n.lastAt) < minNVSMIInterval {
		return n.stats
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()

	out, err := runHidden(ctx, bin,
		"--query-gpu=name,temperature.gpu,power.draw,power.limit,fan.speed,memory.total",
		"--format=csv,noheader,nounits",
	)
	n.lastAt = time.Now()
	if err != nil {
		return n.stats
	}

	st := parseNVOutput(out)
	if st.name != "" {
		n.stats = st
	}
	return st
}

func (n *nvidiaSampler) resolveLocked() string {
	if n.resolved {
		return n.path
	}
	n.resolved = true
	if p, err := exec.LookPath("nvidia-smi"); err == nil {
		n.path = p
		return n.path
	}
	// 部分机器 PATH 里没有 system32 之外的驱动目录，退一步找常见位置
	for _, p := range []string{
		`C:\Windows\System32\nvidia-smi.exe`,
		`C:\Program Files\NVIDIA Corporation\NVSMI\nvidia-smi.exe`,
	} {
		if _, err := exec.LookPath(p); err == nil {
			n.path = p
			break
		}
	}
	return n.path
}

// parseNVOutput 解析 nvidia-smi 的 CSV 输出。
//
// 多卡时每行一块卡，取第一行作为主显卡。
func parseNVOutput(out string) nvStats {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ",")
		// name + 5 个数值；name 里可能本身带逗号，所以从右往左数
		if len(fields) < 6 {
			continue
		}
		n := len(fields)
		mem, memOK := numField(fields[n-1])
		fan, fanOK := numField(fields[n-2])
		limit, limitOK := numField(fields[n-3])
		power, powerOK := numField(fields[n-4])
		temp, tempOK := numField(fields[n-5])

		st := nvStats{
			name:        strings.TrimSpace(strings.Join(fields[:n-5], ",")),
			tempC:       temp,
			powerW:      power,
			powerLimitW: limit,
			fanPercent:  fan,
			hasTemp:     tempOK,
			hasPower:    powerOK && limitOK,
			hasFan:      fanOK,
		}
		if memOK && mem > 0 {
			// nounits 模式下容量单位是 MiB
			st.memTotalBytes = uint64(mem) * 1024 * 1024
		}
		return st
	}
	return nvStats{}
}

// numField 解析 nvidia-smi 的数值字段，[N/A] 之类的占位符视为不可用。
func numField(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(s, "[") || strings.EqualFold(s, "N/A") {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// runHidden 执行外部命令并收集 stdout，不弹控制台窗口。
func runHidden(ctx context.Context, bin string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return stdout.String(), nil
}

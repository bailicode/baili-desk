package processes

// calcSystemCPUPercent computes host CPU usage percentage from two Windows
// GetSystemTimes snapshots (kernel time already includes idle time).
func calcSystemCPUPercent(prevIdle, prevKernel, prevUser, curIdle, curKernel, curUser uint64) float64 {
	if curKernel < prevKernel || curUser < prevUser || curIdle < prevIdle {
		return 0
	}
	idleDelta := curIdle - prevIdle
	kernelDelta := curKernel - prevKernel
	userDelta := curUser - prevUser
	total := kernelDelta + userDelta
	if total == 0 || idleDelta >= total {
		return 0
	}
	busy := total - idleDelta
	return clamp100(float64(busy) / float64(total) * 100)
}

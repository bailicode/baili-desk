//go:build !windows

package processes

import "time"

type systemSummarySampler struct{}

func (ss *systemSummarySampler) sample(gpu GPUContext) HostSummary {
	return HostSummary{
		GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
		Available:   false,
		Message:     ErrNotSupported.Error(),
		GPU:         gpu,
	}
}

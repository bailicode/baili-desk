//go:build !windows

package gpu

// RunNVMLSensorWorker is only implemented on Windows.
func RunNVMLSensorWorker() int {
	return 1
}

//go:build !windows

package winui

// TrimProcessWorkingSet is a no-op outside Windows.
func TrimProcessWorkingSet() {}

// TrimAppProcessTree is a no-op outside Windows.
func TrimAppProcessTree() int { return 0 }

package gpu

import (
	"strconv"
	"strings"
)

// parseEngineInstance parses a WDDM GPU Engine PDH instance string without regex allocations.
// Example: pid_16604_luid_0x00000000_0x00013485_phys_0_eng_5_engtype_3d
func parseEngineInstance(inst string) (pid int, luid string, engType string, ok bool) {
	if !strings.HasPrefix(inst, "pid_") {
		return 0, "", "", false
	}
	rest := inst[4:]
	pidEnd := strings.IndexByte(rest, '_')
	if pidEnd <= 0 {
		return 0, "", "", false
	}
	pidStr := rest[:pidEnd]
	if !isASCIIAllDigits(pidStr) {
		return 0, "", "", false
	}
	v, err := strconv.Atoi(pidStr)
	if err != nil {
		return 0, "", "", false
	}

	afterPID := rest[pidEnd+1:]
	engIdx := strings.Index(afterPID, "_eng_")
	if engIdx <= 0 {
		return 0, "", "", false
	}
	luidPart := afterPID[:engIdx]
	if !isValidLUID(luidPart) {
		return 0, "", "", false
	}

	afterEng := afterPID[engIdx+5:]
	engNumEnd := strings.Index(afterEng, "_engtype_")
	if engNumEnd <= 0 || !isASCIIAllDigits(afterEng[:engNumEnd]) {
		return 0, "", "", false
	}
	rawType := afterEng[engNumEnd+9:]
	if len(rawType) == 0 || !isASCIIWord(rawType) {
		return 0, "", "", false
	}
	return v, luidPart, strings.ToLower(rawType), true
}

// parseProcMemInstance parses a WDDM GPU Process Memory PDH instance string without regex allocations.
// Example: pid_16604_luid_0x00000000_0x00013485_phys_0
func parseProcMemInstance(inst string) (pid int, luid string, ok bool) {
	if !strings.HasPrefix(inst, "pid_") {
		return 0, "", false
	}
	rest := inst[4:]
	pidEnd := strings.IndexByte(rest, '_')
	if pidEnd <= 0 {
		return 0, "", false
	}
	pidStr := rest[:pidEnd]
	if !isASCIIAllDigits(pidStr) {
		return 0, "", false
	}
	v, err := strconv.Atoi(pidStr)
	if err != nil {
		return 0, "", false
	}
	luidPart := rest[pidEnd+1:]
	if !isValidLUID(luidPart) {
		return 0, "", false
	}
	return v, luidPart, true
}

// isValidLUID checks: luid_<hex>_<hex>_phys_<digits>
func isValidLUID(s string) bool {
	if !strings.HasPrefix(s, "luid_") {
		return false
	}
	rest := s[5:]
	u1 := strings.IndexByte(rest, '_')
	if u1 <= 0 || !isHexToken(rest[:u1]) {
		return false
	}
	rest = rest[u1+1:]
	physIdx := strings.Index(rest, "_phys_")
	if physIdx <= 0 || !isHexToken(rest[:physIdx]) {
		return false
	}
	phys := rest[physIdx+6:]
	return isASCIIAllDigits(phys)
}

func isASCIIAllDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isHexToken(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') || c == 'x') {
			return false
		}
	}
	return true
}

func isASCIIWord(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_') {
			return false
		}
	}
	return true
}

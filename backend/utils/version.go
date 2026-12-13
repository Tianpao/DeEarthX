package utils

import (
	"strconv"
	"strings"
)

// VersionCompare compares two dotted version strings.
// Returns 1 if v1 > v2, -1 if v1 < v2, 0 if equal.
// Non-numeric segments are treated as 0.
func VersionCompare(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		var n1, n2 int
		if i < len(parts1) {
			n1, _ = strconv.Atoi(parts1[i])
		}
		if i < len(parts2) {
			n2, _ = strconv.Atoi(parts2[i])
		}

		switch {
		case n1 > n2:
			return 1
		case n1 < n2:
			return -1
		}
	}

	return 0
}

package format

import (
	"fmt"
	"strconv"
)

// Size formats n bytes. When human is true, uses binary units (1024): B, K, M, G, T.
func Size(n int64, human bool) string {
	if !human {
		return strconv.FormatInt(n, 10)
	}
	if n < 0 {
		n = 0
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%dB", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	value := float64(n) / float64(div)
	suffixes := []string{"K", "M", "G", "T", "P"}
	if exp >= len(suffixes) {
		exp = len(suffixes) - 1
		div = 1
		for i := 0; i <= exp; i++ {
			div *= unit
		}
		value = float64(n) / float64(div)
	}
	if value >= 100 || value == float64(int64(value)) {
		return fmt.Sprintf("%.0f%s", value, suffixes[exp])
	}
	if value >= 10 {
		return fmt.Sprintf("%.1f%s", value, suffixes[exp])
	}
	return fmt.Sprintf("%.1f%s", value, suffixes[exp])
}

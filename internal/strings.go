package internal

import "strings"

// TrimSuffixToEnd removes the last occurrence of suffix and anything that
// follows it. If suffix does not occur in s, s is returned unchanged.
func TrimSuffixToEnd(s, suffix string) string {
	if idx := strings.LastIndex(s, suffix); idx >= 0 {
		return s[:idx]
	}
	return s
}

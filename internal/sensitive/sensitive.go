package sensitive

import "strings"

var patterns = []string{"TOKEN", "SECRET", "PASSWORD", "KEY"}

// IsSensitive reports whether name contains a sensitive pattern
// (TOKEN, SECRET, PASSWORD, or KEY), case-insensitive.
func IsSensitive(name string) bool {
	upper := strings.ToUpper(name)
	for _, p := range patterns {
		if strings.Contains(upper, p) {
			return true
		}
	}
	return false
}

// Mask returns "****" if name is sensitive, otherwise returns value unchanged.
func Mask(name, value string) string {
	if IsSensitive(name) {
		return "****"
	}
	return value
}

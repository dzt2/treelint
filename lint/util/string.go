package util

import "strings"

// IsBlankString returns true if the string is empty or contains only blank characters.
func IsBlankString(s string) bool {
	return strings.TrimSpace(s) == ""
}

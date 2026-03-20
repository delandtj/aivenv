package compress

import "regexp"

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]|\x1b\].*?\x07|\x1b\(B`)

// StripANSI removes ANSI escape codes (colors, cursor movement) from s.
func StripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

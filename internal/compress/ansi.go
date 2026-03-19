package compress

import "regexp"

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]|\x1b\].*?\x07|\x1b\(B`)

func StripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

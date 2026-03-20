package compress

import (
	"regexp"
	"strings"
)

var (
	trailingWS   = regexp.MustCompile(`[ \t]+\n`)
	decorativeLn = regexp.MustCompile(`(?m)^[=\-~*]{3,}\s*$`)
	progressBar  = regexp.MustCompile(`(?m)^.*\[#+[= ]*\].*\d+%.*$`)
	spinnerLn    = regexp.MustCompile(`(?m)^.*[⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏|/\-\\][ \t]+\w.*$`)
	multiNewline = regexp.MustCompile(`\n{2,}`)
)

// NormalizeWhitespace strips trailing spaces, collapses blank lines, and removes decorative/progress lines.
func NormalizeWhitespace(s string) string {
	s = trailingWS.ReplaceAllString(s, "\n")
	s = decorativeLn.ReplaceAllString(s, "")
	s = progressBar.ReplaceAllString(s, "")
	s = spinnerLn.ReplaceAllString(s, "")
	s = multiNewline.ReplaceAllString(s, "\n")
	s = strings.TrimSpace(s) + "\n"
	return s
}

package compress

import (
	"regexp"
	"strings"
)

var multiSpace = regexp.MustCompile(`[ \t]{2,}`)

// CompressTables detects tabular output with multi-space alignment and compresses it to tab-separated format.
func CompressTables(s string) string {
	lines := strings.Split(s, "\n")
	if len(lines) < 2 {
		return s
	}

	// Detect tabular output: multiple lines with consistent multi-space gaps
	tabularCount := 0
	for _, line := range lines {
		if multiSpace.MatchString(line) && len(line) > 10 {
			tabularCount++
		}
	}

	// If >50% of lines look tabular, compress them
	if tabularCount > len(lines)/2 && tabularCount > 2 {
		var result []string
		for _, line := range lines {
			if line == "" {
				result = append(result, "")
				continue
			}
			compressed := multiSpace.ReplaceAllString(strings.TrimSpace(line), "\t")
			result = append(result, compressed)
		}
		return strings.Join(result, "\n")
	}

	return s
}

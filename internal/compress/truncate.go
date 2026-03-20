package compress

import (
	"fmt"
	"strings"
)

const (
	maxLinesSuccess = 30
	maxLinesFailure = 80
)

// SmartTruncate limits output length based on exit code. Success output is truncated aggressively; failure output preserves error lines with context.
func SmartTruncate(s string, exitCode int) string {
	lines := strings.Split(s, "\n")
	maxLines := maxLinesSuccess
	if exitCode != 0 {
		maxLines = maxLinesFailure
	}

	if len(lines) <= maxLines {
		return s
	}

	if exitCode != 0 {
		// For failures: keep lines with errors/warnings, trim the rest
		return truncateKeepErrors(lines, maxLines)
	}

	// For success: keep first few, last few, summarize middle
	return truncateSuccessOutput(lines, maxLines)
}

func truncateKeepErrors(lines []string, max int) string {
	// Collect error/warning lines and their surrounding context
	var important []int
	for i, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") ||
			strings.Contains(lower, "fail") ||
			strings.Contains(lower, "panic") ||
			strings.Contains(lower, "fatal") ||
			strings.Contains(lower, "warning") ||
			strings.Contains(lower, "warn") {
			// Mark this line and 2 lines of context
			for j := max0(i - 2); j <= min0(i+2, len(lines)-1); j++ {
				important = append(important, j)
			}
		}
	}

	if len(important) == 0 {
		// No obvious errors found, fall back to tail
		return truncateTail(lines, max)
	}

	// Deduplicate and sort
	seen := make(map[int]bool)
	var result []string
	lastIdx := -1
	for _, idx := range important {
		if seen[idx] {
			continue
		}
		seen[idx] = true
		if lastIdx >= 0 && idx > lastIdx+1 {
			result = append(result, fmt.Sprintf("... (%d lines skipped)", idx-lastIdx-1))
		}
		result = append(result, lines[idx])
		lastIdx = idx
	}

	if lastIdx < len(lines)-1 {
		result = append(result, fmt.Sprintf("... (%d more lines)", len(lines)-lastIdx-1))
	}

	return strings.Join(result, "\n")
}

func truncateSuccessOutput(lines []string, max int) string {
	head := max / 3
	tail := max / 3
	var result []string
	result = append(result, lines[:head]...)
	result = append(result, fmt.Sprintf("\n... (%d lines omitted)\n", len(lines)-head-tail))
	result = append(result, lines[len(lines)-tail:]...)
	return strings.Join(result, "\n")
}

func truncateTail(lines []string, max int) string {
	skipped := len(lines) - max
	result := []string{fmt.Sprintf("... (%d lines skipped)", skipped)}
	result = append(result, lines[skipped:]...)
	return strings.Join(result, "\n")
}

func max0(a int) int {
	if a < 0 {
		return 0
	}
	return a
}

func min0(a, b int) int {
	if a < b {
		return a
	}
	return b
}

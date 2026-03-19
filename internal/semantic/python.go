package semantic

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	pytestPassed  = regexp.MustCompile(`(\d+) passed`)
	pytestFailed  = regexp.MustCompile(`(\d+) failed`)
	pytestError   = regexp.MustCompile(`(\d+) error`)
	pytestWarning = regexp.MustCompile(`(\d+) warning`)
	pytestFAILED  = regexp.MustCompile(`(?m)^FAILED (.+)$`)
	pytestERROR   = regexp.MustCompile(`(?m)^ERROR (.+)$`)
	pytestShort   = regexp.MustCompile(`(?m)^(FAILED|ERROR|PASSED)\s+(.+)$`)
)

func compressPython(text string, exitCode int) string {
	// Detect pytest output
	if strings.Contains(text, "passed") || strings.Contains(text, "failed") || strings.Contains(text, "FAILED") {
		return compressPytest(text, exitCode)
	}
	// Detect pip install
	if strings.Contains(text, "Successfully installed") || strings.Contains(text, "Requirement already satisfied") {
		return compressPip(text)
	}
	return text
}

func compressPytest(text string, exitCode int) string {
	var result []string
	lines := strings.Split(text, "\n")

	// Find summary line
	for _, line := range lines {
		if pytestPassed.MatchString(line) || pytestFailed.MatchString(line) {
			result = append(result, strings.TrimSpace(line))
			break
		}
	}

	// If failures, extract FAILED lines and relevant tracebacks
	if exitCode != 0 {
		inTraceback := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "FAILED") || strings.HasPrefix(trimmed, "ERROR") {
				result = append(result, trimmed)
			}
			if strings.Contains(trimmed, "FAILURES") || strings.Contains(trimmed, "ERRORS") {
				inTraceback = true
				continue
			}
			if inTraceback {
				if strings.HasPrefix(trimmed, "=") && len(trimmed) > 3 {
					inTraceback = false
					continue
				}
				// Keep assertion errors and relevant lines
				if strings.Contains(trimmed, "assert") ||
					strings.Contains(trimmed, "Error") ||
					strings.Contains(trimmed, "raise") ||
					strings.Contains(trimmed, ">") {
					result = append(result, "  "+trimmed)
				}
			}
		}
	}

	if len(result) == 0 {
		return text
	}
	return strings.Join(result, "\n") + "\n"
}

func compressPip(text string) string {
	lines := strings.Split(text, "\n")
	var installed []string
	var skipped int
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Successfully installed") {
			installed = append(installed, trimmed)
		} else if strings.HasPrefix(trimmed, "Requirement already satisfied") {
			skipped++
		}
	}
	var result []string
	if skipped > 0 {
		result = append(result, fmt.Sprintf("(%d already satisfied)", skipped))
	}
	result = append(result, installed...)
	if len(result) == 0 {
		return text
	}
	return strings.Join(result, "\n") + "\n"
}

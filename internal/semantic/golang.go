package semantic

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	goTestPass = regexp.MustCompile(`(?m)^--- PASS: (\S+)`)
	goTestFail = regexp.MustCompile(`(?m)^--- FAIL: (\S+)`)
	goTestRun  = regexp.MustCompile(`(?m)^=== RUN\s+(.+)$`)
	goTestOk   = regexp.MustCompile(`(?m)^ok\s+(\S+)\s+(.+)$`)
	goTestFAIL = regexp.MustCompile(`(?m)^FAIL\s+(\S+)\s+(.+)$`)
	goBuildErr = regexp.MustCompile(`(?m)^(.+\.go:\d+:\d+:)\s+(.+)$`)
)

func compressGo(text string, exitCode int) string {
	// Detect go test output
	if goTestRun.MatchString(text) || goTestOk.MatchString(text) || goTestFAIL.MatchString(text) {
		return compressGoTest(text, exitCode)
	}
	// Detect go build errors
	if goBuildErr.MatchString(text) {
		return compressGoBuild(text)
	}
	return text
}

func compressGoTest(text string, exitCode int) string {
	passes := goTestPass.FindAllStringSubmatch(text, -1)
	fails := goTestFail.FindAllStringSubmatch(text, -1)

	var result []string

	// Summarize passes
	if len(passes) > 0 {
		names := make([]string, len(passes))
		for i, m := range passes {
			names[i] = m[1]
		}
		if len(names) <= 5 {
			result = append(result, "PASS: "+strings.Join(names, ", "))
		} else {
			result = append(result, fmt.Sprintf("PASS: %d tests", len(names)))
		}
	}

	// Show failures in detail
	if len(fails) > 0 {
		for _, m := range fails {
			result = append(result, "FAIL: "+m[1])
		}
		// Include failure details — lines between --- FAIL: and next marker
		lines := strings.Split(text, "\n")
		inFail := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "--- FAIL:") {
				inFail = true
				continue
			}
			if strings.HasPrefix(trimmed, "--- PASS:") || strings.HasPrefix(trimmed, "=== RUN") ||
				trimmed == "FAIL" || trimmed == "PASS" || trimmed == "ok" ||
				goTestOk.MatchString(trimmed) || goTestFAIL.MatchString(trimmed) {
				inFail = false
				continue
			}
			if inFail && trimmed != "" {
				result = append(result, "  "+trimmed)
			}
		}
	}

	// Package summaries
	for _, m := range goTestOk.FindAllStringSubmatch(text, -1) {
		result = append(result, fmt.Sprintf("ok %s %s", m[1], m[2]))
	}
	for _, m := range goTestFAIL.FindAllStringSubmatch(text, -1) {
		result = append(result, fmt.Sprintf("%s %s", m[1], m[2]))
	}

	if len(result) == 0 {
		return text
	}
	return strings.Join(result, "\n") + "\n"
}

func compressGoBuild(text string) string {
	// Keep only the actual error lines, strip verbose context
	lines := strings.Split(text, "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if goBuildErr.MatchString(trimmed) {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		return text
	}
	return strings.Join(result, "\n") + "\n"
}

package semantic

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	cargoTestResult = regexp.MustCompile(`test result: (\w+)\. (\d+) passed; (\d+) failed`)
	cargoTestLine   = regexp.MustCompile(`(?m)^test (\S+) \.\.\. (\w+)$`)
	cargoError      = regexp.MustCompile(`(?m)^error(\[E\d+\])?: (.+)$`)
	cargoWarning    = regexp.MustCompile(`(?m)^warning: (.+)$`)
	cargoCompiling  = regexp.MustCompile(`(?m)^\s*Compiling .+$`)
	cargoDownload   = regexp.MustCompile(`(?m)^\s*Downloading .+$`)
)

func compressRust(text string, exitCode int) string {
	if cargoTestResult.MatchString(text) || cargoTestLine.MatchString(text) {
		return compressCargoTest(text, exitCode)
	}
	if cargoCompiling.MatchString(text) || cargoError.MatchString(text) {
		return compressCargoBuild(text, exitCode)
	}
	return text
}

func compressCargoTest(text string, exitCode int) string {
	var result []string
	tests := cargoTestLine.FindAllStringSubmatch(text, -1)

	var passed, failed []string
	for _, m := range tests {
		if m[2] == "ok" {
			passed = append(passed, m[1])
		} else {
			failed = append(failed, m[1])
		}
	}

	if len(passed) > 0 {
		if len(passed) <= 5 {
			result = append(result, "PASS: "+strings.Join(passed, ", "))
		} else {
			result = append(result, fmt.Sprintf("PASS: %d tests", len(passed)))
		}
	}

	if len(failed) > 0 {
		result = append(result, "FAIL: "+strings.Join(failed, ", "))
		// Include failure details
		lines := strings.Split(text, "\n")
		inFailure := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.Contains(trimmed, "failures ---") {
				inFailure = true
				continue
			}
			if inFailure && (strings.HasPrefix(trimmed, "---") || strings.HasPrefix(trimmed, "test result:")) {
				inFailure = false
				continue
			}
			if inFailure && trimmed != "" {
				result = append(result, "  "+trimmed)
			}
		}
	}

	if m := cargoTestResult.FindStringSubmatch(text); m != nil {
		result = append(result, fmt.Sprintf("result: %s (%s passed, %s failed)", m[1], m[2], m[3]))
	}

	if len(result) == 0 {
		return text
	}
	return strings.Join(result, "\n") + "\n"
}

func compressCargoBuild(text string, exitCode int) string {
	var result []string
	lines := strings.Split(text, "\n")

	compilingCount := 0
	var errors []string
	var warnings []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if cargoCompiling.MatchString(line) || cargoDownload.MatchString(line) {
			compilingCount++
			continue
		}
		if cargoError.MatchString(trimmed) {
			errors = append(errors, trimmed)
		} else if cargoWarning.MatchString(trimmed) {
			warnings = append(warnings, trimmed)
		}
	}

	if compilingCount > 0 {
		result = append(result, fmt.Sprintf("compiled %d crates", compilingCount))
	}
	result = append(result, errors...)
	if len(warnings) <= 3 {
		result = append(result, warnings...)
	} else {
		result = append(result, fmt.Sprintf("(%d warnings)", len(warnings)))
	}

	if len(result) == 0 {
		return text
	}
	return strings.Join(result, "\n") + "\n"
}

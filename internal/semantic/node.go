package semantic

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	npmWarn     = regexp.MustCompile(`(?m)^npm warn .+$`)
	npmAdded    = regexp.MustCompile(`added (\d+) packages`)
	npmAudit    = regexp.MustCompile(`(\d+) vulnerabilities`)
	jestPass    = regexp.MustCompile(`Tests:\s+(\d+) passed`)
	jestFail    = regexp.MustCompile(`Tests:\s+(\d+) failed`)
	jestSuites  = regexp.MustCompile(`Test Suites:\s+(.+)$`)
	mochaPass   = regexp.MustCompile(`(\d+) passing`)
	mochaFail   = regexp.MustCompile(`(\d+) failing`)
)

func compressNode(text string, exitCode int) string {
	if npmAdded.MatchString(text) || strings.Contains(text, "npm warn") {
		return compressNpmInstall(text)
	}
	if jestPass.MatchString(text) || jestFail.MatchString(text) {
		return compressJest(text, exitCode)
	}
	if mochaPass.MatchString(text) || mochaFail.MatchString(text) {
		return compressMocha(text, exitCode)
	}
	return text
}

func compressNpmInstall(text string) string {
	var result []string
	warnCount := len(npmWarn.FindAllString(text, -1))
	if m := npmAdded.FindStringSubmatch(text); m != nil {
		result = append(result, "added "+m[1]+" packages")
	}
	if warnCount > 0 {
		result = append(result, fmt.Sprintf("(%d warnings)", warnCount))
	}
	if m := npmAudit.FindStringSubmatch(text); m != nil {
		result = append(result, m[0])
	}
	if len(result) == 0 {
		return text
	}
	return strings.Join(result, " ") + "\n"
}

func compressJest(text string, exitCode int) string {
	var result []string
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Tests:") || strings.HasPrefix(trimmed, "Test Suites:") ||
			strings.HasPrefix(trimmed, "Time:") {
			result = append(result, trimmed)
		}
		if exitCode != 0 && (strings.Contains(trimmed, "FAIL") || strings.Contains(trimmed, "●")) {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		return text
	}
	return strings.Join(result, "\n") + "\n"
}

func compressMocha(text string, exitCode int) string {
	var result []string
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if mochaPass.MatchString(trimmed) || mochaFail.MatchString(trimmed) {
			result = append(result, trimmed)
		}
		if exitCode != 0 && strings.Contains(trimmed, "AssertionError") {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		return text
	}
	return strings.Join(result, "\n") + "\n"
}

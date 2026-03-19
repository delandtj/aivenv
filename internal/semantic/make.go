package semantic

import (
	"strings"
)

func compressMake(text string, exitCode int) string {
	if exitCode != 0 {
		return text // preserve full error output
	}
	// For success, strip make's own echoing of commands
	lines := strings.Split(text, "\n")
	var result []string
	for _, line := range lines {
		// make echoes commands it runs — skip those
		if strings.HasPrefix(line, "make[") || strings.HasPrefix(line, "make:") {
			continue
		}
		result = append(result, line)
	}
	return strings.Join(result, "\n")
}

package semantic

import (
	"fmt"
	"strings"
)

func compressHelp(text string, exitCode int) string {
	lines := strings.Split(text, "\n")
	var result []string

	// Help text is almost never what an AI agent needs.
	// Extract just the command signature and available subcommands.
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		lower := strings.ToLower(trimmed)
		// Keep usage lines
		if strings.HasPrefix(lower, "usage:") || strings.HasPrefix(lower, "synopsis") {
			result = append(result, trimmed)
			continue
		}
		// Keep lines that look like subcommand/flag definitions
		if (strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, "--")) && strings.Contains(trimmed, " ") {
			result = append(result, "  "+trimmed)
		}
	}

	if len(result) == 0 {
		// Couldn't parse — truncate aggressively
		if len(lines) > 10 {
			result = lines[:10]
			result = append(result, fmt.Sprintf("... (%d more lines of help text)", len(lines)-10))
		} else {
			return text
		}
	}
	return strings.Join(result, "\n") + "\n"
}

package semantic

import (
	"strings"
	"testing"
)

func TestCompressHelp(t *testing.T) {
	input := `Usage: myapp [command] [flags]

A powerful CLI tool for managing deployments across
multiple environments with ease and confidence.

Commands:
  deploy    Deploy the application
  rollback  Rollback to previous version
  status    Show deployment status

Flags:
  -v, --verbose    Enable verbose output
  -h, --help       Show this help
  --env ENV        Target environment
  --timeout SECS   Timeout in seconds

Use "myapp [command] --help" for more information about a command.
`
	got := Compress("help", input, 0)
	if !strings.Contains(got, "Usage:") {
		t.Errorf("should keep usage line, got:\n%s", got)
	}
	if !strings.Contains(got, "--verbose") {
		t.Errorf("should keep flags, got:\n%s", got)
	}
	if len(got) >= len(input) {
		t.Errorf("should compress, input=%d output=%d", len(input), len(got))
	}
}

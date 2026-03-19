package compress

import (
	"fmt"
	"strings"
	"testing"
)

func TestSmartTruncate_Short(t *testing.T) {
	text := "line1\nline2\nline3\n"
	got := SmartTruncate(text, 0)
	if got != text {
		t.Errorf("short text should pass through unchanged")
	}
}

func TestSmartTruncate_SuccessLong(t *testing.T) {
	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, fmt.Sprintf("line %d", i))
	}
	text := strings.Join(lines, "\n")
	got := SmartTruncate(text, 0)
	if len(strings.Split(got, "\n")) >= 100 {
		t.Errorf("success output should be truncated, got %d lines", len(strings.Split(got, "\n")))
	}
	if !strings.Contains(got, "omitted") {
		t.Errorf("should contain 'omitted' marker")
	}
}

func TestSmartTruncate_FailureKeepsErrors(t *testing.T) {
	var lines []string
	for i := 0; i < 200; i++ {
		if i == 50 {
			lines = append(lines, "error: something failed at line 50")
		} else {
			lines = append(lines, fmt.Sprintf("ok line %d", i))
		}
	}
	text := strings.Join(lines, "\n")
	got := SmartTruncate(text, 1)
	if !strings.Contains(got, "error: something failed") {
		t.Errorf("failure output should preserve error lines")
	}
}

package wireformat

import (
	"strings"
	"testing"
)

func TestCompactGitStatus(t *testing.T) {
	result := CompactGitStatus("main", "ok",
		[]string{"M:src/main.go", "M:src/handler.go"},
		[]string{"M:README.md"},
		nil,
	)
	if !strings.Contains(result, "b=main") {
		t.Errorf("should contain branch, got: %s", result)
	}
	if !strings.Contains(result, "s=ok") {
		t.Errorf("should contain sync, got: %s", result)
	}
	if !strings.Contains(result, "+M:src/main.go") {
		t.Errorf("should contain staged files, got: %s", result)
	}
	// Should be very compact
	if len(result) > 100 {
		t.Errorf("wire format too long: %d chars", len(result))
	}
}

func TestCompactTestResult(t *testing.T) {
	result := CompactTestResult(45, 2, "0.3s", []string{"TestMultiply:math_test.go:25:expected 6 got 5"})
	if !strings.Contains(result, "45p") {
		t.Errorf("should contain pass count, got: %s", result)
	}
	if !strings.Contains(result, "2f") {
		t.Errorf("should contain fail count, got: %s", result)
	}
	if !strings.Contains(result, "TestMultiply") {
		t.Errorf("should contain failure detail, got: %s", result)
	}
}

func TestCompactBuildResultOK(t *testing.T) {
	result := CompactBuildResult(true, 12, "0.5s", nil, 3)
	if !strings.Contains(result, "ok") {
		t.Errorf("should say ok, got: %s", result)
	}
	if !strings.Contains(result, "3w") {
		t.Errorf("should show warning count, got: %s", result)
	}
}

func TestCompactBuildResultFail(t *testing.T) {
	result := CompactBuildResult(false, 12, "0.5s",
		[]string{"main.go:42:5 undefined foo"},
		0,
	)
	if !strings.Contains(result, "fail") {
		t.Errorf("should say fail, got: %s", result)
	}
	if !strings.Contains(result, "undefined foo") {
		t.Errorf("should contain error, got: %s", result)
	}
}

func TestCompactFileOutline(t *testing.T) {
	entries := []OutlineEntry{
		{Kind: "f", Name: "main", Line: 1},
		{Kind: "t", Name: "Config", Line: 15},
		{Kind: "m", Name: "Start", Line: 30},
	}
	result := CompactFileOutline("server.go", 150, entries)
	if !strings.Contains(result, "server.go 150L") {
		t.Errorf("should contain filename and lines, got: %s", result)
	}
	if !strings.Contains(result, "f:main:1") {
		t.Errorf("should contain function entry, got: %s", result)
	}
}

func TestCompactDirBriefing(t *testing.T) {
	result := CompactDirBriefing("src", 3, 12, 1500, []string{"main.go", "Makefile"})
	if !strings.Contains(result, "src/") {
		t.Errorf("should contain dir name, got: %s", result)
	}
	if !strings.Contains(result, "1500L") {
		t.Errorf("should contain LOC, got: %s", result)
	}
	if !strings.Contains(result, "k:main.go,Makefile") {
		t.Errorf("should contain key files, got: %s", result)
	}
}

func TestWireMessage(t *testing.T) {
	w := &WireMessage{}
	w.Add(LvlSuccess, "build ok 12pkg 0.3s")
	w.Add(LvlWarning, "3 deprecation warnings")
	result := w.String()
	if !strings.HasPrefix(result, "S:") {
		t.Errorf("should start with S:, got: %s", result)
	}
	if !strings.Contains(result, "W:") {
		t.Errorf("should contain W:, got: %s", result)
	}
}

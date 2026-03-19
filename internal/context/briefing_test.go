package context

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateBriefing(t *testing.T) {
	dir := t.TempDir()

	// Create some files
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {}\n"), 0644)
	os.WriteFile(filepath.Join(dir, "util.go"), []byte("package main\nfunc helper() {}\n"), 0644)
	os.Mkdir(filepath.Join(dir, "pkg"), 0755)
	os.WriteFile(filepath.Join(dir, "Makefile"), []byte("build:\n\tgo build\n"), 0644)

	brief := GenerateBriefing(dir)

	if brief == "" {
		t.Fatal("briefing should not be empty")
	}
	if !strings.Contains(brief, "3 files") {
		t.Errorf("should count files, got:\n%s", brief)
	}
	if !strings.Contains(brief, "1 dirs") {
		t.Errorf("should count dirs, got:\n%s", brief)
	}
	if !strings.Contains(brief, "LOC") {
		t.Errorf("should show LOC count, got:\n%s", brief)
	}
	if !strings.Contains(brief, "main.go") {
		t.Errorf("should mention key files, got:\n%s", brief)
	}
}

func TestGenerateBriefingEmpty(t *testing.T) {
	dir := t.TempDir()
	brief := GenerateBriefing(dir)
	if brief == "" {
		t.Error("should produce some output even for empty dir")
	}
}

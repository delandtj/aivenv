package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectGoProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test\n"), 0644)
	os.WriteFile(filepath.Join(dir, "Makefile"), []byte("build:\n"), 0644)
	os.Mkdir(filepath.Join(dir, ".git"), 0755)

	proj := DetectProject(dir)
	if proj.Type != "go" {
		t.Errorf("expected go project, got %s", proj.Type)
	}
	if !proj.HasMake {
		t.Error("should detect Makefile")
	}
	if !proj.HasGit {
		t.Error("should detect .git")
	}
}

func TestDetectPythonProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "pyproject.toml"), []byte("[project]\n"), 0644)

	proj := DetectProject(dir)
	if proj.Type != "python" {
		t.Errorf("expected python project, got %s", proj.Type)
	}
}

func TestDetectUnknownProject(t *testing.T) {
	dir := t.TempDir()
	proj := DetectProject(dir)
	if proj.Type != "unknown" {
		t.Errorf("expected unknown project, got %s", proj.Type)
	}
}

func TestToolsToShim(t *testing.T) {
	proj := Project{Type: "go", Dir: "/tmp"}
	tools := ToolsToShim(proj)
	if len(tools) == 0 {
		t.Error("should find some tools to shim")
	}

	// Should include at least cat and git (which should be available in test env)
	hasGit := false
	hasCat := false
	for _, tool := range tools {
		if tool.Name == "git" {
			hasGit = true
		}
		if tool.Name == "cat" {
			hasCat = true
		}
	}
	if !hasCat {
		t.Error("should shim cat")
	}
	if !hasGit {
		t.Error("should shim git")
	}
}

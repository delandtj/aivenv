package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSessionFileTracking(t *testing.T) {
	dir := t.TempDir()
	sess := NewSession(dir)

	// Create a temp file
	filePath := filepath.Join(dir, "test.go")
	content := []byte("package main\nfunc main() {}\n")
	os.WriteFile(filePath, content, 0644)

	// First check — should be new
	status := sess.CheckFile(filePath, content)
	if status != FileNew {
		t.Errorf("first check should be FileNew, got %d", status)
	}

	// Record it
	sess.RecordFile(filePath, content)

	// Second check — should be unchanged
	status = sess.CheckFile(filePath, content)
	if status != FileUnchanged {
		t.Errorf("second check should be FileUnchanged, got %d", status)
	}

	// Modify content
	newContent := []byte("package main\nfunc main() { fmt.Println() }\n")
	status = sess.CheckFile(filePath, newContent)
	if status != FileChanged {
		t.Errorf("modified check should be FileChanged, got %d", status)
	}

	// Get file info
	info := sess.GetFileInfo(filePath)
	if info == nil {
		t.Fatal("info should not be nil")
	}
	if info.Lines != 2 {
		t.Errorf("expected 2 lines, got %d", info.Lines)
	}
}

func TestSessionDiff(t *testing.T) {
	dir := t.TempDir()
	sess := NewSession(dir)

	filePath := filepath.Join(dir, "test.go")
	old := []byte("line1\nline2\nline3\n")
	sess.RecordFile(filePath, old)

	new := []byte("line1\nmodified\nline3\n")
	diff := sess.GetDiff(filePath, new)
	if diff == "" {
		t.Error("diff should not be empty")
	}
	if len(diff) == 0 {
		t.Error("should produce diff output")
	}
}

func TestSessionPersistence(t *testing.T) {
	dir := t.TempDir()

	// Create session and record a file
	sess1 := NewSession(dir)
	filePath := filepath.Join(dir, "test.go")
	content := []byte("hello\n")
	sess1.RecordFile(filePath, content)

	// Create new session from same dir — should load cache
	sess2 := NewSession(dir)
	status := sess2.CheckFile(filePath, content)
	if status != FileUnchanged {
		t.Errorf("persisted session should recognize unchanged file, got %d", status)
	}
}

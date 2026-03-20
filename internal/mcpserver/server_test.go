package mcpserver

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	return New(dir)
}

func callTool(t *testing.T, s *Server, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	req := mcp.CallToolRequest{}
	req.Method = "tools/call"
	req.Params.Name = name
	req.Params.Arguments = args

	// Find the handler by going through the MCP server's tool list
	// We'll use the handler directly via our Server methods
	ctx := context.Background()
	var result *mcp.CallToolResult
	var err error

	switch name {
	case "read_file":
		result, err = s.handleReadFile(ctx, req)
	case "read_file_full":
		result, err = s.handleReadFileFull(ctx, req)
	case "read_file_lines":
		result, err = s.handleReadFileLines(ctx, req)
	case "list_directory":
		result, err = s.handleListDirectory(ctx, req)
	case "run_command":
		result, err = s.handleRunCommand(ctx, req)
	case "search_files":
		result, err = s.handleSearchFiles(ctx, req)
	}

	if err != nil {
		t.Fatalf("tool %s returned error: %v", name, err)
	}
	return result
}

func resultText(r *mcp.CallToolResult) string {
	if len(r.Content) == 0 {
		return ""
	}
	tc, ok := r.Content[0].(mcp.TextContent)
	if !ok {
		return ""
	}
	return tc.Text
}

func TestReadFile_Outline(t *testing.T) {
	s := newTestServer(t)
	tmp := filepath.Join(t.TempDir(), "test.go")
	os.WriteFile(tmp, []byte("package main\n\nfunc main() {}\n\nfunc helper() {}\n"), 0644)

	result := callTool(t, s, "read_file", map[string]any{"path": tmp})
	text := resultText(result)

	if text == "" {
		t.Fatal("expected outline output")
	}
	if !contains(text, "main") || !contains(text, "helper") {
		t.Errorf("outline should contain function names, got:\n%s", text)
	}
}

func TestReadFile_Cache(t *testing.T) {
	s := newTestServer(t)
	tmp := filepath.Join(t.TempDir(), "test.go")
	os.WriteFile(tmp, []byte("package main\n\nfunc main() {}\n"), 0644)

	// First read
	callTool(t, s, "read_file", map[string]any{"path": tmp})

	// Second read — should be unchanged
	result := callTool(t, s, "read_file", map[string]any{"path": tmp})
	text := resultText(result)
	if !contains(text, "unchanged") {
		t.Errorf("second read should say unchanged, got:\n%s", text)
	}
}

func TestReadFile_Diff(t *testing.T) {
	s := newTestServer(t)
	tmp := filepath.Join(t.TempDir(), "test.go")
	os.WriteFile(tmp, []byte("package main\n\nfunc main() {}\n"), 0644)

	// First read
	callTool(t, s, "read_file", map[string]any{"path": tmp})

	// Modify
	os.WriteFile(tmp, []byte("package main\n\nfunc main() { fmt.Println() }\n"), 0644)

	// Second read — should show diff
	result := callTool(t, s, "read_file", map[string]any{"path": tmp})
	text := resultText(result)
	if !contains(text, "change") {
		t.Errorf("modified read should show changes, got:\n%s", text)
	}
}

func TestReadFileFull(t *testing.T) {
	s := newTestServer(t)
	content := "package main\n\nfunc main() {}\n"
	tmp := filepath.Join(t.TempDir(), "test.go")
	os.WriteFile(tmp, []byte(content), 0644)

	result := callTool(t, s, "read_file_full", map[string]any{"path": tmp})
	text := resultText(result)
	if text != content {
		t.Errorf("full read should return exact content, got:\n%s", text)
	}
}

func TestReadFileLines(t *testing.T) {
	s := newTestServer(t)
	tmp := filepath.Join(t.TempDir(), "test.go")
	os.WriteFile(tmp, []byte("line1\nline2\nline3\nline4\nline5\n"), 0644)

	result := callTool(t, s, "read_file_lines", map[string]any{
		"path":  tmp,
		"start": float64(2),
		"end":   float64(4),
	})
	text := resultText(result)
	if !contains(text, "line2") || !contains(text, "line4") {
		t.Errorf("should contain lines 2-4, got:\n%s", text)
	}
	if contains(text, "line1") || contains(text, "line5") {
		t.Errorf("should not contain lines outside range, got:\n%s", text)
	}
}

func TestListDirectory(t *testing.T) {
	s := newTestServer(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0644)
	os.Mkdir(filepath.Join(dir, "pkg"), 0755)

	result := callTool(t, s, "list_directory", map[string]any{"path": dir})
	text := resultText(result)
	if text == "" {
		t.Fatal("expected briefing output")
	}
	if !contains(text, "1 dirs") || !contains(text, "1 files") {
		t.Errorf("should contain counts, got:\n%s", text)
	}
}

func TestRunCommand(t *testing.T) {
	s := newTestServer(t)

	result := callTool(t, s, "run_command", map[string]any{
		"command": "echo hello world",
	})
	text := resultText(result)
	if !contains(text, "hello world") {
		t.Errorf("should contain command output, got:\n%s", text)
	}
}

func TestRunCommand_ExitCode(t *testing.T) {
	s := newTestServer(t)

	result := callTool(t, s, "run_command", map[string]any{
		"command": "exit 1",
	})
	text := resultText(result)
	if !contains(text, "[exit 1]") {
		t.Errorf("should show exit code, got:\n%s", text)
	}
}

func TestSearchFiles(t *testing.T) {
	s := newTestServer(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package main\nfunc hello() {}\n"), 0644)
	os.WriteFile(filepath.Join(dir, "b.go"), []byte("package main\nfunc world() {}\n"), 0644)

	result := callTool(t, s, "search_files", map[string]any{
		"pattern": "func",
		"path":    dir,
	})
	text := resultText(result)
	if !contains(text, "hello") || !contains(text, "world") {
		t.Errorf("should find both functions, got:\n%s", text)
	}
}

func TestReadFile_NotFound(t *testing.T) {
	s := newTestServer(t)
	result := callTool(t, s, "read_file", map[string]any{"path": "/nonexistent/file.go"})
	if !result.IsError {
		t.Error("should return error for missing file")
	}
}

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && containsStr(s, substr)
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

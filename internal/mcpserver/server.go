// Package mcpserver implements an MCP server that exposes aienv's
// compression, outline, and caching capabilities as tools that
// AI coding agents can use instead of their built-in file/command tools.
package mcpserver

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/xmonader/aienv/internal/cache"
	"github.com/xmonader/aienv/internal/classify"
	"github.com/xmonader/aienv/internal/compress"
	mcpcontext "github.com/xmonader/aienv/internal/context"
	"github.com/xmonader/aienv/internal/llm"
	"github.com/xmonader/aienv/internal/outline"
	"github.com/xmonader/aienv/internal/semantic"
)

// Server wraps the MCP server with aienv's session state.
type Server struct {
	mcp     *server.MCPServer
	session *cache.Session
	llmCfg  llm.Config
}

// New creates and configures an MCP server with all aienv tools registered.
func New(sessionDir string) *Server {
	s := &Server{
		session: cache.NewSession(sessionDir),
		llmCfg:  llm.GetConfig(),
	}

	s.mcp = server.NewMCPServer(
		"aienv",
		"0.3.0",
		server.WithToolCapabilities(true),
		server.WithInstructions("aienv provides token-efficient tools for reading files, listing directories, and running commands. Use read_file instead of cat for compact outlines with caching. Use run_command for compressed build/test output."),
	)

	s.registerTools()
	return s
}

// MCPServer returns the underlying MCP server for serving.
func (s *Server) MCPServer() *server.MCPServer {
	return s.mcp
}

func (s *Server) registerTools() {
	s.mcp.AddTool(readFileTool(), s.handleReadFile)
	s.mcp.AddTool(readFileFullTool(), s.handleReadFileFull)
	s.mcp.AddTool(readFileLinesTool(), s.handleReadFileLines)
	s.mcp.AddTool(listDirectoryTool(), s.handleListDirectory)
	s.mcp.AddTool(runCommandTool(), s.handleRunCommand)
	s.mcp.AddTool(searchFilesTool(), s.handleSearchFiles)
}

// --- Tool definitions ---

func readFileTool() mcp.Tool {
	return mcp.NewTool("read_file",
		mcp.WithDescription("Read a file with smart compression. First read returns a structural outline (functions, types, classes with line numbers). Subsequent reads of unchanged files return '[unchanged]'. Modified files return only the diff. Use read_file_full for complete content when needed."),
		mcp.WithString("path", mcp.Required(), mcp.Description("Absolute or relative file path")),
	)
}

func readFileFullTool() mcp.Tool {
	return mcp.NewTool("read_file_full",
		mcp.WithDescription("Read the complete contents of a file without compression or outlining. Use this when you need the exact file content."),
		mcp.WithString("path", mcp.Required(), mcp.Description("Absolute or relative file path")),
	)
}

func readFileLinesTool() mcp.Tool {
	return mcp.NewTool("read_file_lines",
		mcp.WithDescription("Read specific line range from a file. Use after read_file to drill into a specific function or section."),
		mcp.WithString("path", mcp.Required(), mcp.Description("Absolute or relative file path")),
		mcp.WithNumber("start", mcp.Required(), mcp.Description("Start line number (1-based)")),
		mcp.WithNumber("end", mcp.Required(), mcp.Description("End line number (inclusive)")),
	)
}

func listDirectoryTool() mcp.Tool {
	return mcp.NewTool("list_directory",
		mcp.WithDescription("List directory contents with a compact briefing: file count, LOC, subdirectories, key files. Much more token-efficient than ls."),
		mcp.WithString("path", mcp.Required(), mcp.Description("Directory path")),
	)
}

func runCommandTool() mcp.Tool {
	return mcp.NewTool("run_command",
		mcp.WithDescription("Run a shell command with compressed output. Build/test output is semantically compressed (passes summarized, failures preserved). Supports git, go, cargo, npm, pytest, docker, make, and auto-detects unknown tools."),
		mcp.WithString("command", mcp.Required(), mcp.Description("Shell command to execute")),
		mcp.WithString("working_dir", mcp.Description("Working directory (defaults to current)")),
	)
}

func searchFilesTool() mcp.Tool {
	return mcp.NewTool("search_files",
		mcp.WithDescription("Search file contents with compressed results. Returns matching lines with file paths and line numbers, deduplicating and truncating for token efficiency."),
		mcp.WithString("pattern", mcp.Required(), mcp.Description("Search pattern (grep-compatible regex)")),
		mcp.WithString("path", mcp.Description("Directory to search in (defaults to current)")),
		mcp.WithString("glob", mcp.Description("File glob filter, e.g. '*.go', '*.py'")),
	)
}

// --- Tool handlers ---

func (s *Server) handleReadFile(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path := req.GetArguments()["path"].(string)
	path = resolvePath(path)

	content, err := os.ReadFile(path)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("error reading %s: %v", path, err)), nil
	}

	status := s.session.CheckFile(path, content)
	switch status {
	case cache.FileUnchanged:
		info := s.session.GetFileInfo(path)
		return mcp.NewToolResultText(fmt.Sprintf("[unchanged since last read, %d lines, hash=%s]", info.Lines, info.Hash[:8])), nil

	case cache.FileChanged:
		diff := s.session.GetDiff(path, content)
		s.session.RecordFile(path, content)
		return mcp.NewToolResultText(diff), nil

	default: // FileNew
		s.session.RecordFile(path, content)
		result := outline.Generate(path, string(content))
		return mcp.NewToolResultText(result), nil
	}
}

func (s *Server) handleReadFileFull(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path := req.GetArguments()["path"].(string)
	path = resolvePath(path)

	content, err := os.ReadFile(path)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("error reading %s: %v", path, err)), nil
	}

	s.session.RecordFile(path, content)
	return mcp.NewToolResultText(string(content)), nil
}

func (s *Server) handleReadFileLines(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path := req.GetArguments()["path"].(string)
	path = resolvePath(path)
	start := int(req.GetArguments()["start"].(float64))
	end := int(req.GetArguments()["end"].(float64))

	content, err := os.ReadFile(path)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("error reading %s: %v", path, err)), nil
	}

	rangeSpec := fmt.Sprintf("%d:%d", start, end)
	result := outline.ExtractLines(string(content), rangeSpec)
	return mcp.NewToolResultText(result), nil
}

func (s *Server) handleListDirectory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path := req.GetArguments()["path"].(string)
	path = resolvePath(path)

	result := mcpcontext.GenerateBriefing(path)
	if result == "" {
		return mcp.NewToolResultError(fmt.Sprintf("cannot read directory: %s", path)), nil
	}
	return mcp.NewToolResultText(result), nil
}

func (s *Server) handleRunCommand(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	command := req.GetArguments()["command"].(string)
	workDir := ""
	if wd, ok := req.GetArguments()["working_dir"].(string); ok && wd != "" {
		workDir = wd
	}

	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	if workDir != "" {
		cmd.Dir = workDir
	}

	output, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
	}

	text := string(output)

	// Compression pipeline
	text = compress.StripANSI(text)

	// Try to detect the tool from the command
	hint := detectHint(command)
	if hint == "" {
		outputType, confidence := classify.Classify(text)
		if confidence > 0.3 {
			hint = classify.HintFromClassification(outputType)
		}
	}
	if hint != "" {
		text = semantic.Compress(hint, text, exitCode)
	}

	text = compress.NormalizeWhitespace(text)
	text = compress.CompressTables(text)
	text = compress.SmartTruncate(text, exitCode)

	// LLM squeeze if still large
	if s.llmCfg.Enabled && len(text) > 300 {
		originalLen := len(output)
		ratio := float64(len(text)) / float64(originalLen+1)
		if ratio > 0.5 {
			text = llm.Squeeze(s.llmCfg, text, command)
		}
	}

	// Prepend exit code if non-zero
	if exitCode != 0 {
		text = fmt.Sprintf("[exit %d]\n%s", exitCode, text)
	}

	return mcp.NewToolResultText(text), nil
}

func (s *Server) handleSearchFiles(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	pattern := req.GetArguments()["pattern"].(string)
	searchPath := "."
	if p, ok := req.GetArguments()["path"].(string); ok && p != "" {
		searchPath = p
	}

	args := []string{"-rn", pattern, searchPath}
	if g, ok := req.GetArguments()["glob"].(string); ok && g != "" {
		args = []string{"-rn", "--include=" + g, pattern, searchPath}
	}

	cmd := exec.CommandContext(ctx, "grep", args...)
	cmd.Env = append(os.Environ(), "GREP_COLORS=", "GREP_OPTIONS=")
	output, _ := cmd.CombinedOutput()

	text := string(output)
	if text == "" {
		return mcp.NewToolResultText("no matches"), nil
	}

	// Compress: deduplicate paths, limit results
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > 50 {
		text = strings.Join(lines[:50], "\n") + fmt.Sprintf("\n... (%d more matches)", len(lines)-50)
	}

	return mcp.NewToolResultText(text), nil
}

// --- Helpers ---

func resolvePath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

func detectHint(command string) string {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return ""
	}
	cmd := filepath.Base(parts[0])
	hints := map[string]string{
		"git":     "git",
		"go":      "go",
		"cargo":   "cargo",
		"rustc":   "rustc",
		"npm":     "npm",
		"yarn":    "npm",
		"pnpm":    "npm",
		"bun":     "npm",
		"pytest":  "pytest",
		"python":  "python",
		"python3": "python",
		"make":    "make",
		"docker":  "docker",
	}
	if h, ok := hints[cmd]; ok {
		return h
	}
	return ""
}

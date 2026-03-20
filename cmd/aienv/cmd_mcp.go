package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mark3labs/mcp-go/server"
	mcpserver "github.com/xmonader/aienv/internal/mcpserver"
)

func cmdMCP() {
	// Session dir: use env var, or create in temp
	sessionDir := os.Getenv("AIENV_SESSION_DIR")
	if sessionDir == "" {
		sessionDir = filepath.Join(os.TempDir(), "aienv-mcp-session")
	}
	os.MkdirAll(sessionDir, 0755)

	s := mcpserver.New(sessionDir)

	fmt.Fprintln(os.Stderr, "aienv: MCP server starting on stdio")
	if err := server.ServeStdio(s.MCPServer()); err != nil {
		fmt.Fprintf(os.Stderr, "aienv mcp: %v\n", err)
		os.Exit(1)
	}
}

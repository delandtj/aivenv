package main

import (
	"fmt"
	"os"
)

// Version is set at build time via -ldflags="-X main.Version=v0.3.0".
var Version = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "activate":
		cmdActivate()
	case "compress":
		cmdCompress()
	case "outline":
		cmdOutline()
	case "briefing":
		cmdBriefing()
	case "squeeze":
		cmdSqueeze()
	case "mcp":
		cmdMCP()
	case "version":
		fmt.Printf("aienv %s\n", Version)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `Usage: aienv <command>

Commands:
  activate    Generate shell activation script
  compress    Compress stdin (used by shims)
  outline     Show file outline/map
  briefing    Show directory briefing
  squeeze     Pipe output through LLM for intelligent compression
  mcp         Run as MCP server (stdio transport)
  version     Print version`)
}

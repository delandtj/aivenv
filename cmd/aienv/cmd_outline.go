package main

import (
	"fmt"
	"os"

	"github.com/xmonader/aienv/internal/cache"
	"github.com/xmonader/aienv/internal/outline"
)

func cmdOutline() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: aienv outline <file> [-f] [-l start:end]")
		os.Exit(1)
	}

	filePath := os.Args[2]
	fullMode := false
	lineRange := ""

	for i := 3; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "-f", "--full":
			fullMode = true
		case "-l", "--lines":
			if i+1 < len(os.Args) {
				lineRange = os.Args[i+1]
				i++
			}
		}
	}

	sessionDir := os.Getenv("AIENV_SESSION_DIR")
	sess := cache.NewSession(sessionDir)

	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aienv outline: %v\n", err)
		os.Exit(1)
	}

	// Check cache — have we read this file before?
	status := sess.CheckFile(filePath, content)

	switch {
	case fullMode:
		// -f flag: return full content, update cache
		sess.RecordFile(filePath, content)
		fmt.Print(string(content))

	case lineRange != "":
		// -l flag: return specific line range
		result := outline.ExtractLines(string(content), lineRange)
		fmt.Print(result)

	case status == cache.FileUnchanged:
		// Already read, unchanged — return minimal
		info := sess.GetFileInfo(filePath)
		fmt.Printf("[unchanged since last read, %d lines, hash=%s]\n", info.Lines, info.Hash[:8])

	case status == cache.FileChanged:
		// Already read, but changed — return diff
		diff := sess.GetDiff(filePath, content)
		sess.RecordFile(filePath, content)
		fmt.Print(diff)

	default:
		// First read — return outline
		sess.RecordFile(filePath, content)
		result := outline.Generate(filePath, string(content))
		fmt.Print(result)
	}
}

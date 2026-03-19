package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/xmonader/aienv/internal/compress"
	"github.com/xmonader/aienv/internal/semantic"
)

func cmdCompress() {
	fs := flag.NewFlagSet("compress", flag.ExitOnError)
	hint := fs.String("hint", "", "tool hint (git, go, cargo, npm, pytest, etc.)")
	exitCode := fs.Int("exit-code", 0, "exit code of the original command")
	fs.Parse(os.Args[2:])

	// Also check env var for exit code (set by shim)
	if ec := os.Getenv("AIENV_EXIT_CODE"); ec != "" {
		if v, err := strconv.Atoi(ec); err == nil {
			*exitCode = v
		}
	}

	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aienv compress: %v\n", err)
		os.Exit(1)
	}

	text := string(input)

	// Layer 1: strip ANSI (always safe, no information loss)
	text = compress.StripANSI(text)

	// Layer 2: semantic compression (tool-aware) — runs on clean but unmodified text
	// so tool-specific regexes can match expected output formats
	if *hint != "" {
		text = semantic.Compress(*hint, text, *exitCode)
	}

	// Layer 3: universal cleanup on whatever remains
	text = compress.NormalizeWhitespace(text)
	text = compress.CompressTables(text)
	text = compress.SmartTruncate(text, *exitCode)

	fmt.Print(text)
}

package main

import (
	"fmt"
	"io"
	"os"

	"github.com/xmonader/aienv/internal/llm"
)

func cmdSqueeze() {
	cfg := llm.GetConfig()
	if !cfg.Enabled {
		fmt.Fprintln(os.Stderr, "aienv squeeze: no LLM configured")
		fmt.Fprintln(os.Stderr, "  set OPENROUTER_API_KEY or AIENV_LLM_API_KEY")
		// Pass through stdin unchanged
		io.Copy(os.Stdout, os.Stdin)
		return
	}

	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aienv squeeze: %v\n", err)
		os.Exit(1)
	}

	command := "stdin"
	if len(os.Args) > 2 {
		command = os.Args[2]
	}

	result := llm.Squeeze(cfg, string(input), command)
	fmt.Print(result)
}

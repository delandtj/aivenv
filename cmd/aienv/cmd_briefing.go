package main

import (
	"fmt"
	"os"

	"github.com/xmonader/aienv/internal/context"
)

func cmdBriefing() {
	dir := "."
	if len(os.Args) > 2 {
		dir = os.Args[2]
	}
	brief := context.GenerateBriefing(dir)
	if brief != "" {
		fmt.Print(brief)
	}
}

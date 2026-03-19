package main

import (
	"fmt"
	"os"
)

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
	case "version":
		fmt.Println("aienv 0.1.0")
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
  version     Print version`)
}

package outline

import (
	"regexp"
	"strings"
)

var (
	tsClass     = regexp.MustCompile(`(?m)^(?:export\s+)?(?:abstract\s+)?class\s+(\w+)`)
	tsInterface = regexp.MustCompile(`(?m)^(?:export\s+)?interface\s+(\w+)`)
	tsFunc      = regexp.MustCompile(`(?m)^(?:export\s+)?(?:async\s+)?function\s+(\w+)`)
	tsConst     = regexp.MustCompile(`(?m)^(?:export\s+)?const\s+(\w+)`)
	tsType      = regexp.MustCompile(`(?m)^(?:export\s+)?type\s+(\w+)`)
	tsArrowFn   = regexp.MustCompile(`(?m)^(?:export\s+)?(?:const|let)\s+(\w+)\s*=\s*(?:async\s+)?\(`)
)

func outlineTS(content string) []Entry {
	lines := strings.Split(content, "\n")
	var entries []Entry

	for i, line := range lines {
		lineNo := i + 1

		if m := tsClass.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "class",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := tsInterface.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "iface",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := tsFunc.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "func",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := tsArrowFn.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "func",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := tsType.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "type",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		// Only capture top-level exported consts (not inside functions)
		if m := tsConst.FindStringSubmatch(line); m != nil {
			if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
				// Skip arrow functions already captured
				if !tsArrowFn.MatchString(line) {
					entries = append(entries, Entry{
						Kind: "const",
						Name: m[1],
						Line: lineNo,
					})
				}
			}
			continue
		}
	}

	return entries
}

package outline

import (
	"regexp"
	"strings"
)

var (
	pyClass = regexp.MustCompile(`(?m)^class\s+(\w+)`)
	pyFunc  = regexp.MustCompile(`(?m)^def\s+(\w+)`)
	pyMeth  = regexp.MustCompile(`(?m)^    def\s+(\w+)`)
	pyDecor = regexp.MustCompile(`(?m)^@(\w+)`)
)

func outlinePython(content string) []Entry {
	lines := strings.Split(content, "\n")
	var entries []Entry
	currentClass := ""

	for i, line := range lines {
		lineNo := i + 1

		if m := pyClass.FindStringSubmatch(line); m != nil {
			currentClass = m[1]
			entries = append(entries, Entry{
				Kind: "class",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := pyMeth.FindStringSubmatch(line); m != nil && currentClass != "" {
			name := currentClass + "." + m[1]
			kind := "method"
			if m[1] == "__init__" {
				kind = "init"
			}
			entries = append(entries, Entry{
				Kind: kind,
				Name: name,
				Line: lineNo,
			})
			continue
		}

		if m := pyFunc.FindStringSubmatch(line); m != nil {
			currentClass = "" // top-level func exits class scope
			entries = append(entries, Entry{
				Kind: "func",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		// Track indentation to reset class scope
		if len(line) > 0 && line[0] != ' ' && line[0] != '\t' && !pyDecor.MatchString(line) {
			currentClass = ""
		}
	}

	return entries
}

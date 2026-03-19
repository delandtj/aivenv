package outline

import (
	"regexp"
	"strings"
)

var (
	genFunc    = regexp.MustCompile(`(?m)^(?:(?:pub|public|private|protected|static|async|export)\s+)*(?:func(?:tion)?|def|fn|sub)\s+(\w+)`)
	genClass   = regexp.MustCompile(`(?m)^(?:(?:pub|public|abstract|export)\s+)*class\s+(\w+)`)
	genStruct  = regexp.MustCompile(`(?m)^(?:(?:pub|public)\s+)?(?:struct|record)\s+(\w+)`)
	genSection = regexp.MustCompile(`(?m)^#{1,3}\s+(.+)$`) // markdown headers
)

func outlineGeneric(content string) []Entry {
	lines := strings.Split(content, "\n")
	var entries []Entry

	for i, line := range lines {
		lineNo := i + 1

		if m := genClass.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{Kind: "class", Name: m[1], Line: lineNo})
			continue
		}
		if m := genStruct.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{Kind: "struct", Name: m[1], Line: lineNo})
			continue
		}
		if m := genFunc.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{Kind: "func", Name: m[1], Line: lineNo})
			continue
		}
		if m := genSection.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{Kind: "section", Name: strings.TrimSpace(m[1]), Line: lineNo})
			continue
		}
	}

	return entries
}

package outline

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	rsFunc   = regexp.MustCompile(`(?m)^(?:pub\s+)?(?:async\s+)?fn\s+(\w+)`)
	rsStruct = regexp.MustCompile(`(?m)^(?:pub\s+)?struct\s+(\w+)`)
	rsEnum   = regexp.MustCompile(`(?m)^(?:pub\s+)?enum\s+(\w+)`)
	rsTrait  = regexp.MustCompile(`(?m)^(?:pub\s+)?trait\s+(\w+)`)
	rsImpl   = regexp.MustCompile(`(?m)^impl(?:<[^>]*>)?\s+(\w+)`)
	rsMod    = regexp.MustCompile(`(?m)^(?:pub\s+)?mod\s+(\w+)`)
	rsConst  = regexp.MustCompile(`(?m)^(?:pub\s+)?const\s+(\w+)`)
)

func outlineRust(content string) []Entry {
	lines := strings.Split(content, "\n")
	var entries []Entry
	currentImpl := ""

	for i, line := range lines {
		lineNo := i + 1

		if m := rsImpl.FindStringSubmatch(line); m != nil {
			currentImpl = m[1]
			// Count methods in impl block
			methods := countImplMethods(lines, i)
			entries = append(entries, Entry{
				Kind: "impl",
				Name: m[1],
				Line: lineNo,
				Info: fmt.Sprintf("%d methods", methods),
			})
			continue
		}

		if m := rsStruct.FindStringSubmatch(line); m != nil {
			fields := countRustFields(lines, i)
			entries = append(entries, Entry{
				Kind: "struct",
				Name: m[1],
				Line: lineNo,
				Info: fmt.Sprintf("%d fields", fields),
			})
			continue
		}

		if m := rsEnum.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "enum",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := rsTrait.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "trait",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := rsFunc.FindStringSubmatch(line); m != nil {
			kind := "func"
			name := m[1]
			if currentImpl != "" && (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) {
				kind = "method"
				name = currentImpl + "::" + m[1]
			}
			entries = append(entries, Entry{
				Kind: kind,
				Name: name,
				Line: lineNo,
			})
			continue
		}

		if m := rsMod.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "mod",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := rsConst.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "const",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		// Reset impl scope when we see a top-level item
		if len(line) > 0 && line[0] != ' ' && line[0] != '\t' && line[0] != '}' {
			if !rsImpl.MatchString(line) {
				currentImpl = ""
			}
		}
	}

	return entries
}

func countRustFields(lines []string, startIdx int) int {
	depth := 0
	fields := 0
	for i := startIdx; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.Contains(trimmed, "{") {
			depth++
		}
		if strings.Contains(trimmed, "}") {
			depth--
			if depth == 0 {
				break
			}
		}
		if depth == 1 && i > startIdx && trimmed != "" && !strings.HasPrefix(trimmed, "//") {
			if strings.Contains(trimmed, ":") {
				fields++
			}
		}
	}
	return fields
}

func countImplMethods(lines []string, startIdx int) int {
	depth := 0
	methods := 0
	for i := startIdx; i < len(lines); i++ {
		for _, ch := range lines[i] {
			if ch == '{' {
				depth++
			}
			if ch == '}' {
				depth--
			}
		}
		if depth == 0 && i > startIdx {
			break
		}
		if depth >= 1 && rsFunc.MatchString(lines[i]) {
			methods++
		}
	}
	return methods
}

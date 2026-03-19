package outline

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	goFunc      = regexp.MustCompile(`(?m)^func\s+(\w+)\s*\(`)
	goMethod    = regexp.MustCompile(`(?m)^func\s+\((\w+)\s+\*?(\w+)\)\s+(\w+)\s*\(`)
	goType      = regexp.MustCompile(`(?m)^type\s+(\w+)\s+(struct|interface)\s*\{`)
	goTypeAlias = regexp.MustCompile(`(?m)^type\s+(\w+)\s+\w`)
	goConst     = regexp.MustCompile(`(?m)^const\s+(\w+)`)
	goConstBlk  = regexp.MustCompile(`(?m)^const\s*\(`)
	goVar       = regexp.MustCompile(`(?m)^var\s+(\w+)`)
	goVarBlk    = regexp.MustCompile(`(?m)^var\s*\(`)
)

func outlineGo(content string) []Entry {
	lines := strings.Split(content, "\n")
	var entries []Entry

	for i, line := range lines {
		lineNo := i + 1

		if m := goMethod.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "method",
				Name: fmt.Sprintf("(%s).%s", m[2], m[3]),
				Line: lineNo,
			})
			continue
		}

		if m := goFunc.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "func",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if m := goType.FindStringSubmatch(line); m != nil {
			fields := countStructFields(lines, i)
			info := m[2]
			if m[2] == "struct" && fields > 0 {
				info = fmt.Sprintf("struct, %d fields", fields)
			}
			entries = append(entries, Entry{
				Kind: "type",
				Name: m[1],
				Line: lineNo,
				Info: info,
			})
			continue
		}

		if m := goTypeAlias.FindStringSubmatch(line); m != nil {
			if !goType.MatchString(line) { // not a struct/interface
				entries = append(entries, Entry{
					Kind: "type",
					Name: m[1],
					Line: lineNo,
				})
			}
			continue
		}

		if m := goConst.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "const",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if goConstBlk.MatchString(line) {
			count := countBlockEntries(lines, i)
			entries = append(entries, Entry{
				Kind: "const",
				Name: "(block)",
				Line: lineNo,
				Info: fmt.Sprintf("%d constants", count),
			})
			continue
		}

		if m := goVar.FindStringSubmatch(line); m != nil {
			entries = append(entries, Entry{
				Kind: "var",
				Name: m[1],
				Line: lineNo,
			})
			continue
		}

		if goVarBlk.MatchString(line) {
			count := countBlockEntries(lines, i)
			entries = append(entries, Entry{
				Kind: "var",
				Name: "(block)",
				Line: lineNo,
				Info: fmt.Sprintf("%d vars", count),
			})
			continue
		}
	}

	return entries
}

func countStructFields(lines []string, startIdx int) int {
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
		if depth == 1 && i > startIdx && trimmed != "" && !strings.HasPrefix(trimmed, "//") && !strings.HasPrefix(trimmed, "{") {
			fields++
		}
	}
	return fields
}

func countBlockEntries(lines []string, startIdx int) int {
	count := 0
	for i := startIdx + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == ")" {
			break
		}
		if trimmed != "" && !strings.HasPrefix(trimmed, "//") {
			count++
		}
	}
	return count
}

package outline

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Entry represents a single item in a file outline (function, type, method, etc.).
type Entry struct {
	Kind string // func, type, method, class, def, const, var, etc.
	Name string
	Line int
	Info string // extra info: "6 fields", "returns error", etc.
}

// Generate produces a compact structural outline of a source file based on its language.
func Generate(filePath string, content string) string {
	ext := filepath.Ext(filePath)
	lines := strings.Split(content, "\n")
	lineCount := len(lines)

	var entries []Entry
	switch ext {
	case ".go":
		entries = outlineGo(content)
	case ".py":
		entries = outlinePython(content)
	case ".rs":
		entries = outlineRust(content)
	case ".ts", ".tsx", ".js", ".jsx":
		entries = outlineTS(content)
	default:
		entries = outlineGeneric(content)
	}

	if len(entries) == 0 {
		// Fallback: if no structure detected, return head of file
		max := 40
		if lineCount < max {
			max = lineCount
		}
		return fmt.Sprintf("(%s — %d lines, no structure detected, showing first %d)\n%s\n",
			filepath.Base(filePath), lineCount, max, strings.Join(lines[:max], "\n"))
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("── %s (%d lines) ──\n", filepath.Base(filePath), lineCount))

	// Show imports summary if available
	imports := extractImports(content, ext)
	if imports != "" {
		b.WriteString("imports: " + imports + "\n\n")
	}

	for _, e := range entries {
		info := ""
		if e.Info != "" {
			info = " — " + e.Info
		}
		b.WriteString(fmt.Sprintf("  %-8s %-30s :%d%s\n", e.Kind, e.Name, e.Line, info))
	}

	b.WriteString(fmt.Sprintf("\n[full: cat -f %s] [lines: cat -l START:END %s]\n", filePath, filePath))
	return b.String()
}

// ExtractLines returns a specific line range from content, formatted with line numbers.
func ExtractLines(content string, rangeSpec string) string {
	lines := strings.Split(content, "\n")
	start, end := parseRange(rangeSpec, len(lines))

	if start < 1 {
		start = 1
	}
	if end > len(lines) {
		end = len(lines)
	}

	var b strings.Builder
	for i := start - 1; i < end; i++ {
		b.WriteString(fmt.Sprintf("%4d  %s\n", i+1, lines[i]))
	}
	return b.String()
}

func parseRange(spec string, maxLines int) (int, int) {
	parts := strings.SplitN(spec, ":", 2)
	start := 1
	end := maxLines

	if len(parts) >= 1 {
		fmt.Sscanf(parts[0], "%d", &start)
	}
	if len(parts) >= 2 {
		fmt.Sscanf(parts[1], "%d", &end)
	}
	return start, end
}

func extractImports(content string, ext string) string {
	lines := strings.Split(content, "\n")
	var imports []string

	switch ext {
	case ".go":
		inImport := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "import (" {
				inImport = true
				continue
			}
			if inImport {
				if trimmed == ")" {
					break
				}
				// Extract package name
				pkg := strings.Trim(trimmed, `"`)
				if idx := strings.LastIndex(pkg, "/"); idx >= 0 {
					pkg = pkg[idx+1:]
				}
				if pkg != "" {
					imports = append(imports, pkg)
				}
			}
			if strings.HasPrefix(trimmed, "import \"") {
				pkg := strings.TrimPrefix(trimmed, "import \"")
				pkg = strings.TrimSuffix(pkg, "\"")
				if idx := strings.LastIndex(pkg, "/"); idx >= 0 {
					pkg = pkg[idx+1:]
				}
				imports = append(imports, pkg)
			}
		}
	case ".py":
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "import ") || strings.HasPrefix(trimmed, "from ") {
				parts := strings.Fields(trimmed)
				if len(parts) >= 2 {
					imports = append(imports, parts[1])
				}
			}
		}
	case ".rs":
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "use ") {
				pkg := strings.TrimPrefix(trimmed, "use ")
				pkg = strings.TrimSuffix(pkg, ";")
				imports = append(imports, pkg)
			}
		}
	case ".ts", ".tsx", ".js", ".jsx":
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.Contains(trimmed, "import ") && (strings.Contains(trimmed, "from") || strings.Contains(trimmed, "require")) {
				imports = append(imports, trimmed)
			}
		}
	}

	if len(imports) == 0 {
		return ""
	}
	if len(imports) > 10 {
		return fmt.Sprintf("%s, ... (%d total)", strings.Join(imports[:8], ", "), len(imports))
	}
	return strings.Join(imports, ", ")
}

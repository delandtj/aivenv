package context

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GenerateBriefing returns a compact summary of a directory's contents including file counts, LOC, and key files.
func GenerateBriefing(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}

	var (
		files    []string
		dirs     []string
		totalLOC int
		byExt    = make(map[string]int)
	)

	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") && name != ".gitignore" {
			continue
		}
		if isNoiseDir(name) {
			continue
		}

		if e.IsDir() {
			dirs = append(dirs, name+"/")
		} else {
			info, _ := e.Info()
			size := int64(0)
			if info != nil {
				size = info.Size()
			}
			files = append(files, fmt.Sprintf("%s (%s)", name, humanSize(size)))

			ext := filepath.Ext(name)
			if isCodeExt(ext) {
				content, err := os.ReadFile(filepath.Join(dir, name))
				if err == nil {
					loc := strings.Count(string(content), "\n")
					totalLOC += loc
					byExt[ext] += loc
				}
			}
		}
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("%s/", filepath.Base(dir)))

	if len(dirs) > 0 {
		b.WriteString(fmt.Sprintf(" — %d dirs: %s", len(dirs), strings.Join(dirs, " ")))
	}
	b.WriteString(fmt.Sprintf(", %d files", len(files)))

	if totalLOC > 0 {
		b.WriteString(fmt.Sprintf(", %d LOC", totalLOC))
		if len(byExt) > 0 {
			var parts []string
			for ext, loc := range byExt {
				parts = append(parts, fmt.Sprintf("%s:%d", ext, loc))
			}
			b.WriteString(fmt.Sprintf(" (%s)", strings.Join(parts, " ")))
		}
	}

	// Show key files
	keyFiles := findKeyFiles(dir)
	if len(keyFiles) > 0 {
		b.WriteString("\nkey: " + strings.Join(keyFiles, ", "))
	}

	b.WriteString("\n")
	return b.String()
}

func findKeyFiles(dir string) []string {
	candidates := []string{
		"main.go", "main.rs", "main.py", "index.ts", "index.js",
		"app.go", "app.py", "app.ts",
		"server.go", "server.py", "server.ts",
		"lib.rs", "mod.rs",
		"Makefile", "Dockerfile",
		"README.md",
	}

	var found []string
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(dir, c)); err == nil {
			found = append(found, c)
		}
	}
	return found
}

func isNoiseDir(name string) bool {
	noise := map[string]bool{
		"node_modules": true,
		"vendor":       true,
		"target":       true,
		".git":         true,
		"__pycache__":  true,
		".venv":        true,
		"venv":         true,
		"dist":         true,
		"build":        true,
		".aienv":       true,
	}
	return noise[name]
}

func isCodeExt(ext string) bool {
	code := map[string]bool{
		".go": true, ".rs": true, ".py": true,
		".ts": true, ".tsx": true, ".js": true, ".jsx": true,
		".c": true, ".h": true, ".cpp": true, ".cc": true,
		".java": true, ".rb": true, ".sh": true, ".zig": true,
	}
	return code[ext]
}

func humanSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%dB", bytes)
	}
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.1fK", float64(bytes)/1024)
	}
	return fmt.Sprintf("%.1fM", float64(bytes)/(1024*1024))
}

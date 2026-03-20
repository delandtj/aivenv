package detect

import (
	"os"
	"path/filepath"
)

// Project holds detected metadata about the current project directory.
type Project struct {
	Type      string // go, rust, python, node, unknown
	Dir       string
	BuildFile string // go.mod, Cargo.toml, etc.
	HasMake   bool
	HasGit    bool
	Languages []string
}

// DetectProject scans dir for build files to determine the project type, language, and tooling.
func DetectProject(dir string) Project {
	p := Project{
		Dir:  dir,
		Type: "unknown",
	}

	checks := []struct {
		file     string
		projType string
		lang     string
	}{
		{"go.mod", "go", "go"},
		{"Cargo.toml", "rust", "rust"},
		{"pyproject.toml", "python", "python"},
		{"setup.py", "python", "python"},
		{"requirements.txt", "python", "python"},
		{"package.json", "node", "typescript"},
		{"deno.json", "deno", "typescript"},
		{"bun.lockb", "bun", "typescript"},
	}

	for _, c := range checks {
		if _, err := os.Stat(filepath.Join(dir, c.file)); err == nil {
			if p.Type == "unknown" {
				p.Type = c.projType
				p.BuildFile = c.file
			}
			p.Languages = append(p.Languages, c.lang)
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "Makefile")); err == nil {
		p.HasMake = true
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		p.HasGit = true
	}

	return p
}

package detect

import (
	"os/exec"
)

type ToolInfo struct {
	Name     string
	RealPath string
	Hint     string // semantic hint for compressor
}

// Always-shimmed tools
var baseTools = []string{
	"cat", "ls", "find", "grep", "head", "tail", "wc",
}

// Per-project-type tools
var projectTools = map[string][]struct {
	name string
	hint string
}{
	"go": {
		{"go", "go"},
		{"git", "git"},
		{"make", "make"},
		{"golangci-lint", "go"},
	},
	"rust": {
		{"cargo", "cargo"},
		{"rustc", "rustc"},
		{"git", "git"},
		{"make", "make"},
	},
	"python": {
		{"python3", "python"},
		{"python", "python"},
		{"pip", "python"},
		{"pip3", "python"},
		{"pytest", "pytest"},
		{"git", "git"},
		{"make", "make"},
	},
	"node": {
		{"npm", "npm"},
		{"yarn", "yarn"},
		{"pnpm", "pnpm"},
		{"bun", "bun"},
		{"node", "npm"},
		{"npx", "npm"},
		{"git", "git"},
		{"make", "make"},
	},
	"deno": {
		{"deno", "npm"},
		{"git", "git"},
		{"make", "make"},
	},
	"bun": {
		{"bun", "bun"},
		{"git", "git"},
		{"make", "make"},
	},
}

func ToolsToShim(proj Project) []ToolInfo {
	seen := make(map[string]bool)
	var tools []ToolInfo

	add := func(name, hint string) {
		if seen[name] {
			return
		}
		path, err := exec.LookPath(name)
		if err != nil {
			return // tool not installed, skip
		}
		seen[name] = true
		tools = append(tools, ToolInfo{
			Name:     name,
			RealPath: path,
			Hint:     hint,
		})
	}

	// Base tools (always shimmed but only compress output, not replace behavior)
	for _, t := range baseTools {
		add(t, "")
	}

	// Project-specific tools
	if pts, ok := projectTools[proj.Type]; ok {
		for _, pt := range pts {
			add(pt.name, pt.hint)
		}
	}

	// Always shim docker/kubectl if available
	add("docker", "docker")
	add("kubectl", "docker")
	add("curl", "")

	return tools
}

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.CatMode != "outline" {
		t.Errorf("default cat_mode should be outline, got %s", cfg.CatMode)
	}
	if !cfg.CdBriefing {
		t.Error("cd_briefing should default to true")
	}
	if cfg.LLMEnabled != nil {
		t.Error("LLMEnabled should default to nil (auto)")
	}
}

func TestLoadProjectConfig(t *testing.T) {
	dir := t.TempDir()
	rcPath := filepath.Join(dir, ".aienvrc")
	os.WriteFile(rcPath, []byte(`# Project config
[shims]
add = kubectl, helm, terraform
skip = curl

[hints]
mycompany-cli = build
deploy-tool = docker

[behavior]
cat_mode = full
cd_briefing = false
verbose = true

[llm]
enabled = true
model = anthropic/claude-haiku
threshold = 500
`), 0644)

	cfg := DefaultConfig()
	parseFile(rcPath, &cfg)

	// Check shims
	if len(cfg.ExtraShims) != 3 {
		t.Errorf("expected 3 extra shims, got %d: %v", len(cfg.ExtraShims), cfg.ExtraShims)
	}
	if len(cfg.SkipShims) != 1 || cfg.SkipShims[0] != "curl" {
		t.Errorf("expected skip curl, got %v", cfg.SkipShims)
	}

	// Check hints
	if cfg.CustomHints["mycompany-cli"] != "build" {
		t.Errorf("expected build hint, got %s", cfg.CustomHints["mycompany-cli"])
	}
	if cfg.CustomHints["deploy-tool"] != "docker" {
		t.Errorf("expected docker hint, got %s", cfg.CustomHints["deploy-tool"])
	}

	// Check behavior
	if cfg.CatMode != "full" {
		t.Errorf("expected full cat_mode, got %s", cfg.CatMode)
	}
	if cfg.CdBriefing {
		t.Error("cd_briefing should be false")
	}
	if !cfg.Verbose {
		t.Error("verbose should be true")
	}

	// Check LLM
	if cfg.LLMEnabled == nil || !*cfg.LLMEnabled {
		t.Error("LLM should be enabled")
	}
	if cfg.LLMModel != "anthropic/claude-haiku" {
		t.Errorf("expected claude-haiku model, got %s", cfg.LLMModel)
	}
	if cfg.LLMThreshold != 500 {
		t.Errorf("expected 500 threshold, got %d", cfg.LLMThreshold)
	}
}

func TestMergeGlobalAndProject(t *testing.T) {
	// Create global config
	globalDir := t.TempDir()
	globalRC := filepath.Join(globalDir, ".aienvrc")
	os.WriteFile(globalRC, []byte(`[shims]
add = kubectl

[behavior]
cat_mode = outline
cd_briefing = true
`), 0644)

	// Create project config that overrides some settings
	projectDir := t.TempDir()
	projectRC := filepath.Join(projectDir, ".aienvrc")
	os.WriteFile(projectRC, []byte(`[shims]
add = helm

[behavior]
cat_mode = full
`), 0644)

	// Simulate merge: global first, then project
	cfg := DefaultConfig()
	parseFile(globalRC, &cfg)
	parseFile(projectRC, &cfg)

	// Extra shims should accumulate
	if len(cfg.ExtraShims) != 2 {
		t.Errorf("should have kubectl + helm, got %v", cfg.ExtraShims)
	}

	// Cat mode should be overridden by project
	if cfg.CatMode != "full" {
		t.Errorf("project should override cat_mode to full, got %s", cfg.CatMode)
	}

	// cd_briefing should stay from global (project didn't override)
	if !cfg.CdBriefing {
		t.Error("cd_briefing should remain true from global")
	}
}

func TestCommentsAndEmptyLines(t *testing.T) {
	dir := t.TempDir()
	rcPath := filepath.Join(dir, ".aienvrc")
	os.WriteFile(rcPath, []byte(`
# This is a comment
[behavior]

# Another comment
cat_mode = full

# Empty lines above and below should be fine
`), 0644)

	cfg := DefaultConfig()
	parseFile(rcPath, &cfg)

	if cfg.CatMode != "full" {
		t.Errorf("should parse through comments, got %s", cfg.CatMode)
	}
}

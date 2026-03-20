package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds all aienv settings loaded from ~/.aienvrc and .aienvrc files.
type Config struct {
	// Shims
	ExtraShims  []string          // additional commands to shim
	SkipShims   []string          // commands to NOT shim
	CustomHints map[string]string // command → compressor hint mapping

	// Behavior
	CatMode     string // "outline" (default), "full", "head"
	HeadLines   int    // lines to show in head mode (default 40)
	MaxTruncate int    // max lines before truncation (default 30 success, 80 fail)
	CdBriefing  bool   // show briefing on cd (default true)
	Verbose     bool   // show compression stats

	// LLM
	LLMEnabled   *bool  // nil = auto (use if key available), true/false = override
	LLMModel     string // override default model
	LLMBaseURL   string // override default base URL
	LLMThreshold int    // min chars to trigger LLM (default 300)
}

// DefaultConfig returns a Config with sensible default values.
func DefaultConfig() Config {
	return Config{
		CustomHints:  make(map[string]string),
		CatMode:      "outline",
		HeadLines:    40,
		MaxTruncate:  30,
		CdBriefing:   true,
		LLMThreshold: 300,
	}
}

// Load reads global (~/.aienvrc) and project (.aienvrc) configs, merging them.
// Project config overrides global config.
func Load(projectDir string) Config {
	cfg := DefaultConfig()

	// Global config
	home, err := os.UserHomeDir()
	if err == nil {
		globalPath := filepath.Join(home, ".aienvrc")
		parseFile(globalPath, &cfg)
	}

	// Project config
	if projectDir != "" {
		projectPath := filepath.Join(projectDir, ".aienvrc")
		parseFile(projectPath, &cfg)
	}

	return cfg
}

func parseFile(path string, cfg *Config) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	section := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Section headers
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.Trim(line, "[]"))
			continue
		}

		// key = value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		applyConfig(cfg, section, key, value)
	}
}

func applyConfig(cfg *Config, section, key, value string) {
	switch section {
	case "shims", "shim":
		switch key {
		case "add":
			for _, s := range splitList(value) {
				cfg.ExtraShims = append(cfg.ExtraShims, s)
			}
		case "skip":
			for _, s := range splitList(value) {
				cfg.SkipShims = append(cfg.SkipShims, s)
			}
		}

	case "hints", "hint":
		// hint section: mycommand = build
		cfg.CustomHints[key] = value

	case "behavior", "":
		switch key {
		case "cat_mode":
			if value == "outline" || value == "full" || value == "head" {
				cfg.CatMode = value
			}
		case "head_lines":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				cfg.HeadLines = n
			}
		case "max_truncate":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				cfg.MaxTruncate = n
			}
		case "cd_briefing":
			cfg.CdBriefing = parseBool(value)
		case "verbose":
			cfg.Verbose = parseBool(value)
		}

	case "llm":
		switch key {
		case "enabled":
			b := parseBool(value)
			cfg.LLMEnabled = &b
		case "model":
			cfg.LLMModel = value
		case "base_url":
			cfg.LLMBaseURL = value
		case "threshold":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				cfg.LLMThreshold = n
			}
		}
	}
}

func splitList(s string) []string {
	var result []string
	for _, item := range strings.Split(s, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func parseBool(s string) bool {
	s = strings.ToLower(s)
	return s == "true" || s == "1" || s == "yes" || s == "on"
}

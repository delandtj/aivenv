package llm

import (
	"os"
	"testing"
)

func TestGetConfigNoKeys(t *testing.T) {
	// Save and clear env
	orKey := os.Getenv("OPENROUTER_API_KEY")
	llmKey := os.Getenv("AIENV_LLM_API_KEY")
	os.Unsetenv("OPENROUTER_API_KEY")
	os.Unsetenv("AIENV_LLM_API_KEY")
	defer func() {
		if orKey != "" {
			os.Setenv("OPENROUTER_API_KEY", orKey)
		}
		if llmKey != "" {
			os.Setenv("AIENV_LLM_API_KEY", llmKey)
		}
	}()

	cfg := GetConfig()
	if cfg.Enabled {
		t.Error("should not be enabled without API keys")
	}
}

func TestGetConfigOpenRouter(t *testing.T) {
	orKey := os.Getenv("OPENROUTER_API_KEY")
	os.Setenv("OPENROUTER_API_KEY", "test-key-123")
	defer func() {
		if orKey != "" {
			os.Setenv("OPENROUTER_API_KEY", orKey)
		} else {
			os.Unsetenv("OPENROUTER_API_KEY")
		}
	}()

	cfg := GetConfig()
	if !cfg.Enabled {
		t.Error("should be enabled with OPENROUTER_API_KEY")
	}
	if cfg.APIKey != "test-key-123" {
		t.Errorf("wrong API key: %s", cfg.APIKey)
	}
	if cfg.BaseURL != "https://openrouter.ai/api/v1" {
		t.Errorf("wrong base URL: %s", cfg.BaseURL)
	}
	if cfg.Model != defaultModel {
		t.Errorf("wrong default model: %s", cfg.Model)
	}
}

func TestSqueezeShortOutput(t *testing.T) {
	cfg := Config{Enabled: true, APIKey: "test"}
	short := "ok"
	result := Squeeze(cfg, short, "test")
	if result != short {
		t.Errorf("short output should pass through, got: %s", result)
	}
}

func TestSqueezeDisabled(t *testing.T) {
	cfg := Config{Enabled: false}
	text := "some long output that would normally be squeezed but LLM is disabled so it should pass through unchanged"
	result := Squeeze(cfg, text, "test")
	if result != text {
		t.Error("disabled LLM should pass through unchanged")
	}
}

package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	minOutputForLLM = 500  // don't bother LLM for small outputs
	maxOutputForLLM = 8000 // truncate before sending to LLM
	llmTimeout      = 10 * time.Second
	defaultModel    = "google/gemini-2.0-flash-001"
)

// Config holds LLM API connection settings for the squeeze feature.
type Config struct {
	APIKey  string
	Model   string
	BaseURL string
	Enabled bool
}

// GetConfig reads LLM configuration from environment variables.
func GetConfig() Config {
	cfg := Config{}

	// Check OpenRouter first (cheapest multi-model gateway)
	if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
		cfg.APIKey = key
		cfg.BaseURL = "https://openrouter.ai/api/v1"
		cfg.Model = envOr("AIENV_LLM_MODEL", defaultModel)
		cfg.Enabled = true
		return cfg
	}

	// Check OpenAI-compatible endpoint
	if key := os.Getenv("AIENV_LLM_API_KEY"); key != "" {
		cfg.APIKey = key
		cfg.BaseURL = envOr("AIENV_LLM_BASE_URL", "https://openrouter.ai/api/v1")
		cfg.Model = envOr("AIENV_LLM_MODEL", defaultModel)
		cfg.Enabled = true
		return cfg
	}

	return cfg
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Squeeze sends output to a cheap LLM for intelligent summarization.
// Returns the original text if LLM is unavailable or fails.
func Squeeze(cfg Config, output string, command string) string {
	if !cfg.Enabled {
		return output
	}
	if len(output) < minOutputForLLM {
		return output
	}

	// Truncate input to avoid blowing up costs
	truncated := output
	if len(truncated) > maxOutputForLLM {
		truncated = truncated[:maxOutputForLLM] + fmt.Sprintf("\n... (%d more bytes truncated)", len(output)-maxOutputForLLM)
	}

	prompt := fmt.Sprintf(`You are a CLI output compressor for AI coding agents. Your goal: MINIMUM tokens, MAXIMUM signal. The reader is an AI that needs facts, not prose.

Rules:
- AGGRESSIVELY compress. Fewer lines = better. Target 50-80%% reduction.
- Errors/failures: keep file path, line number, error message verbatim. These are critical.
- Warnings: summarize as count + category. "9 deprecation warnings" not 9 individual lines.
- Success/progress: one-line summary. "compiled 50 crates" not 50 individual lines.
- Remove ALL: help text, suggestions ("run npm audit fix"), decorative lines, funding notices, "did you mean" hints.
- Remove ALL: markdown formatting, code fences, backticks. Output plain text only.
- Keep: exact counts, versions, package names that errored, file paths with errors.
- Output ONLY the compressed text. No preamble, no explanation, no wrapping.

Command: %s
Output:
%s`, command, truncated)

	result, err := chatCompletion(cfg, prompt)
	if err != nil {
		return output // fail open — return original
	}
	return result
}

type chatRequest struct {
	Model     string        `json:"model"`
	Messages  []chatMessage `json:"messages"`
	MaxTokens int           `json:"max_tokens"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func chatCompletion(cfg Config, prompt string) (string, error) {
	reqBody := chatRequest{
		Model: cfg.Model,
		Messages: []chatMessage{
			{Role: "user", Content: prompt},
		},
		MaxTokens: 1024,
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", cfg.BaseURL+"/chat/completions", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	client := &http.Client{Timeout: llmTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("llm request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var chatResp chatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return "", fmt.Errorf("llm response parse error: %w", err)
	}

	if chatResp.Error != nil {
		return "", fmt.Errorf("llm error: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("llm returned no choices")
	}

	return chatResp.Choices[0].Message.Content, nil
}

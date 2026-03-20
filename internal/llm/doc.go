// Package llm provides LLM-powered output compression via OpenRouter
// or any OpenAI-compatible API. It sends large, poorly-compressed output
// to a cheap model for intelligent semantic summarization, failing open
// to the original text if the API is unavailable.
package llm

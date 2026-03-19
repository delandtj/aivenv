package semantic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

func compressJSON(text string, exitCode int) string {
	trimmed := strings.TrimSpace(text)

	// Try to parse as JSON
	var data any
	if err := json.Unmarshal([]byte(trimmed), &data); err != nil {
		return text // not valid JSON, pass through
	}

	switch v := data.(type) {
	case []any:
		return compressJSONArray(v)
	case map[string]any:
		return compressJSONObject(v)
	default:
		return text
	}
}

func compressJSONArray(arr []any) string {
	if len(arr) == 0 {
		return "[]\n"
	}

	// Show first item fully, summarize rest
	first, _ := json.Marshal(arr[0])

	if len(arr) == 1 {
		// Compact single-element array
		var compact bytes.Buffer
		json.Compact(&compact, first)
		return compact.String() + "\n"
	}

	// Show first element's keys (if object) + count
	var result strings.Builder
	result.WriteString(fmt.Sprintf("[%d items] ", len(arr)))

	if obj, ok := arr[0].(map[string]any); ok {
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		result.WriteString(fmt.Sprintf("keys: %s\n", strings.Join(keys, ",")))
	}

	// Show first item compact
	var compact bytes.Buffer
	json.Compact(&compact, first)
	result.WriteString("[0]: " + compact.String() + "\n")

	if len(arr) > 1 {
		last, _ := json.Marshal(arr[len(arr)-1])
		json.Compact(&compact, last)
		result.WriteString(fmt.Sprintf("[%d]: %s\n", len(arr)-1, compact.String()))
	}

	return result.String()
}

func compressJSONObject(obj map[string]any) string {
	// Compact the JSON
	data, _ := json.Marshal(obj)
	compacted := string(data)

	// If it's short enough, just compact it
	if len(compacted) < 300 {
		return compacted + "\n"
	}

	// Show top-level keys with value types/previews
	var result strings.Builder
	result.WriteString(fmt.Sprintf("{%d keys} ", len(obj)))

	var parts []string
	for k, v := range obj {
		switch val := v.(type) {
		case string:
			if len(val) > 30 {
				parts = append(parts, fmt.Sprintf("%s=%q...", k, val[:30]))
			} else {
				parts = append(parts, fmt.Sprintf("%s=%q", k, val))
			}
		case float64:
			parts = append(parts, fmt.Sprintf("%s=%g", k, val))
		case bool:
			parts = append(parts, fmt.Sprintf("%s=%v", k, val))
		case []any:
			parts = append(parts, fmt.Sprintf("%s=[%d]", k, len(val)))
		case map[string]any:
			parts = append(parts, fmt.Sprintf("%s={%d}", k, len(val)))
		case nil:
			parts = append(parts, fmt.Sprintf("%s=null", k))
		}
	}
	result.WriteString(strings.Join(parts, " "))
	result.WriteString("\n")
	return result.String()
}

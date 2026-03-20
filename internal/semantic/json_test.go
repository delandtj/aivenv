package semantic

import (
	"strings"
	"testing"
)

func TestCompressJSONSmallObject(t *testing.T) {
	input := `{"id": 1, "name": "test", "active": true}`
	got := Compress("json", input, 0)
	if !strings.Contains(got, "id") {
		t.Errorf("small JSON should pass through compact, got:\n%s", got)
	}
}

func TestCompressJSONArray(t *testing.T) {
	input := `[{"id": 1, "name": "alice"}, {"id": 2, "name": "bob"}, {"id": 3, "name": "charlie"}]`
	got := Compress("json", input, 0)
	if !strings.Contains(got, "3 items") {
		t.Errorf("should show item count, got:\n%s", got)
	}
}

func TestCompressJSONInvalid(t *testing.T) {
	input := `not json at all`
	got := Compress("json", input, 0)
	if got != input {
		t.Errorf("invalid JSON should pass through, got:\n%s", got)
	}
}

func TestCompressJSONEmpty(t *testing.T) {
	input := `[]`
	got := Compress("json", input, 0)
	if !strings.Contains(got, "[]") {
		t.Errorf("empty array should show [], got:\n%s", got)
	}
}

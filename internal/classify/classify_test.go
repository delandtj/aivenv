package classify

import (
	"testing"
)

func TestClassifyTestOutput(t *testing.T) {
	input := `=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
=== RUN   TestSub
--- FAIL: TestSub (0.00s)
FAIL`
	typ, conf := Classify(input)
	if typ != TypeTestOutput {
		t.Errorf("expected test output, got %s (conf=%.2f)", typ, conf)
	}
}

func TestClassifyBuildOutput(t *testing.T) {
	input := `   Compiling serde v1.0.200
   Compiling tokio v1.35.0
error[E0308]: mismatched types
  --> src/main.rs:42:5`
	typ, conf := Classify(input)
	if typ != TypeBuildOutput {
		t.Errorf("expected build output, got %s (conf=%.2f)", typ, conf)
	}
}

func TestClassifyGitOutput(t *testing.T) {
	input := `On branch main
Changes to be committed:
        modified:   src/main.go
Untracked files:
        new_file.go`
	typ, conf := Classify(input)
	if typ != TypeGitOutput {
		t.Errorf("expected git output, got %s (conf=%.2f)", typ, conf)
	}
}

func TestClassifyJSON(t *testing.T) {
	input := `{"id": 1, "name": "test", "items": [1,2,3]}`
	typ, _ := Classify(input)
	if typ != TypeJSONOutput {
		t.Errorf("expected json output, got %s", typ)
	}
}

func TestClassifyJSONArray(t *testing.T) {
	input := `[{"id": 1}, {"id": 2}]`
	typ, _ := Classify(input)
	if typ != TypeJSONOutput {
		t.Errorf("expected json output, got %s", typ)
	}
}

func TestClassifyHelpOutput(t *testing.T) {
	input := `Usage: mycommand [options] <file>

Options:
  -v, --verbose    Enable verbose output
  -h, --help       Show this help
  --output FILE    Output file path

Commands:
  build    Build the project
  test     Run tests`
	typ, conf := Classify(input)
	if typ != TypeHelpOutput {
		t.Errorf("expected help output, got %s (conf=%.2f)", typ, conf)
	}
}

func TestClassifyEmpty(t *testing.T) {
	typ, conf := Classify("")
	if typ != TypeUnknown {
		t.Errorf("expected unknown for empty, got %s", typ)
	}
	if conf != 0 {
		t.Errorf("expected 0 confidence, got %.2f", conf)
	}
}

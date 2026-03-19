package semantic

import (
	"strings"
	"testing"
)

func TestCompressGoTest(t *testing.T) {
	input := `=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
=== RUN   TestSubtract
--- PASS: TestSubtract (0.00s)
=== RUN   TestMultiply
--- FAIL: TestMultiply (0.00s)
    math_test.go:25: expected 6, got 5
FAIL
FAIL    github.com/user/pkg/math  0.003s
FAIL
`
	got := Compress("go", input, 1)

	if !strings.Contains(got, "PASS:") {
		t.Errorf("should summarize passing tests, got:\n%s", got)
	}
	if !strings.Contains(got, "FAIL: TestMultiply") {
		t.Errorf("should show failing test, got:\n%s", got)
	}
	if !strings.Contains(got, "expected 6, got 5") {
		t.Errorf("should include failure detail, got:\n%s", got)
	}
	if len(got) < len(input)/2 {
		// Should be shorter
		t.Logf("compressed from %d to %d bytes", len(input), len(got))
	}
}

func TestCompressGoTestAllPass(t *testing.T) {
	input := `=== RUN   TestA
--- PASS: TestA (0.00s)
=== RUN   TestB
--- PASS: TestB (0.00s)
ok      github.com/user/pkg  0.001s
`
	got := Compress("go", input, 0)
	if !strings.Contains(got, "PASS:") {
		t.Errorf("should summarize passes, got:\n%s", got)
	}
	if strings.Contains(got, "=== RUN") {
		t.Errorf("should not contain RUN lines, got:\n%s", got)
	}
}

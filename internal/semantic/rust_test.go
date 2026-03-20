package semantic

import (
	"strings"
	"testing"
)

func TestCompressCargoTest(t *testing.T) {
	input := `
test tests::test_add ... ok
test tests::test_sub ... ok
test tests::test_mul ... ok
test tests::test_div ... FAILED

failures:

---- tests::test_div stdout ----
thread 'tests::test_div' panicked at 'assertion failed: div(10, 0)', src/lib.rs:42:5

failures:
    tests::test_div

test result: FAILED. 3 passed; 1 failed; 0 ignored
`
	got := Compress("cargo", input, 1)
	if !strings.Contains(got, "PASS:") {
		t.Errorf("should summarize passes, got:\n%s", got)
	}
	if !strings.Contains(got, "FAIL:") {
		t.Errorf("should show failures, got:\n%s", got)
	}
	if !strings.Contains(got, "test_div") {
		t.Errorf("should include failing test name, got:\n%s", got)
	}
}

func TestCompressCargoBuild(t *testing.T) {
	input := `   Compiling serde v1.0.200
   Compiling tokio v1.35.0
   Compiling myapp v0.1.0
warning: unused variable: x
  --> src/main.rs:10:5
warning: unused import
  --> src/lib.rs:3:5
error[E0308]: mismatched types
  --> src/main.rs:42:5
`
	got := Compress("cargo", input, 1)
	if !strings.Contains(got, "compiled") || !strings.Contains(got, "3") {
		t.Errorf("should summarize compilations, got:\n%s", got)
	}
	if !strings.Contains(got, "error") {
		t.Errorf("should contain error, got:\n%s", got)
	}
}

func TestCompressCargoBuildSuccess(t *testing.T) {
	input := `   Compiling serde v1.0.200
   Compiling tokio v1.35.0
   Compiling myapp v0.1.0
    Finished dev [unoptimized + debuginfo] target(s) in 2.34s
`
	got := Compress("cargo", input, 0)
	if !strings.Contains(got, "compiled") {
		t.Errorf("should summarize, got:\n%s", got)
	}
	if strings.Contains(got, "Compiling serde") {
		t.Errorf("should not contain individual crate lines, got:\n%s", got)
	}
}

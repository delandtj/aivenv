package semantic

import (
	"strings"
	"testing"
)

func TestCompressPytest(t *testing.T) {
	input := `============================= test session starts ==============================
collected 5 items

tests/test_math.py::test_add PASSED                                      [ 20%]
tests/test_math.py::test_sub PASSED                                      [ 40%]
tests/test_math.py::test_mul PASSED                                      [ 60%]
tests/test_math.py::test_div PASSED                                      [ 80%]
tests/test_math.py::test_mod FAILED                                      [100%]

=================================== FAILURES ====================================
_________________________________ test_mod _____________________________________

    def test_mod():
>       assert mod(10, 3) == 2
E       assert 1 == 2

tests/test_math.py:25: AssertionError
=========================== short test summary info ============================
FAILED tests/test_math.py::test_mod - assert 1 == 2
============================= 4 passed, 1 failed ===============================
`
	got := Compress("pytest", input, 1)
	if !strings.Contains(got, "4 passed") || !strings.Contains(got, "1 failed") {
		t.Errorf("should contain summary, got:\n%s", got)
	}
	if !strings.Contains(got, "FAILED") {
		t.Errorf("should contain failure, got:\n%s", got)
	}
}

func TestCompressPip(t *testing.T) {
	input := `Requirement already satisfied: flask in /usr/lib/python3/dist-packages (2.3.2)
Requirement already satisfied: requests in /usr/lib/python3/dist-packages (2.31.0)
Requirement already satisfied: click in /usr/lib/python3/dist-packages (8.1.6)
Successfully installed gunicorn-21.2.0 uvicorn-0.24.0
`
	got := Compress("python", input, 0)
	if !strings.Contains(got, "already satisfied") || !strings.Contains(got, "3") {
		t.Errorf("should summarize satisfied, got:\n%s", got)
	}
	if !strings.Contains(got, "Successfully installed") {
		t.Errorf("should keep installed line, got:\n%s", got)
	}
}

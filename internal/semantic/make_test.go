package semantic

import (
	"strings"
	"testing"
)

func TestCompressMakeSuccess(t *testing.T) {
	input := `make[1]: Entering directory '/home/user/project'
go build -o app ./cmd/app
make[1]: Leaving directory '/home/user/project'
`
	got := Compress("make", input, 0)
	if strings.Contains(got, "make[1]") {
		t.Errorf("should strip make directory messages, got:\n%s", got)
	}
	if !strings.Contains(got, "go build") {
		t.Errorf("should keep actual commands, got:\n%s", got)
	}
}

func TestCompressMakeError(t *testing.T) {
	input := `go build -o app ./cmd/app
cmd/app/main.go:10:5: undefined: foo
make: *** [Makefile:3: build] Error 1
`
	got := Compress("make", input, 1)
	if !strings.Contains(got, "undefined: foo") {
		t.Errorf("should preserve errors, got:\n%s", got)
	}
}

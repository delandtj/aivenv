package semantic

import (
	"strings"
	"testing"
)

func TestCompressGitStatus(t *testing.T) {
	input := `On branch main
Your branch is up to date with 'origin/main'.

Changes to be committed:
  (use "git restore --staged <file>..." to unstage)
        modified:   src/main.go
        modified:   src/handler.go

Changes not staged for commit:
  (use "git add <file>..." to update what will be committed)
  (use "git restore <file>..." to discard changes in working directory)
        modified:   README.md
`
	got := Compress("git", input, 0)

	if !strings.Contains(got, "branch=main") {
		t.Errorf("should contain branch=main, got:\n%s", got)
	}
	if !strings.Contains(got, "staged:") {
		t.Errorf("should contain staged section, got:\n%s", got)
	}
	if !strings.Contains(got, "M src/main.go") {
		t.Errorf("should contain modified file, got:\n%s", got)
	}
	if !strings.Contains(got, "unstaged:") {
		t.Errorf("should contain unstaged section, got:\n%s", got)
	}
	// Should be much shorter than input
	if len(got) > len(input)/2 {
		t.Errorf("compressed output should be <50%% of input. input=%d, output=%d", len(input), len(got))
	}
}

func TestCompressGitStatusClean(t *testing.T) {
	input := `On branch main
Your branch is up to date with 'origin/main'.

nothing to commit, working tree clean
`
	got := Compress("git", input, 0)
	if !strings.Contains(got, "clean") {
		t.Errorf("should say clean, got:\n%s", got)
	}
}

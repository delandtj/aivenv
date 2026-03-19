package classify

import (
	"strings"
)

// OutputType represents the detected type of command output
type OutputType string

const (
	TypeTestOutput  OutputType = "test"
	TypeBuildOutput OutputType = "build"
	TypeErrorOutput OutputType = "error"
	TypeGitOutput   OutputType = "git"
	TypeListOutput  OutputType = "list"
	TypeLogOutput   OutputType = "log"
	TypeHelpOutput  OutputType = "help"
	TypeJSONOutput  OutputType = "json"
	TypeUnknown     OutputType = "unknown"
)

// Signature is a set of weighted keywords for a category
type Signature struct {
	Type     OutputType
	Keywords []string
	Weight   int // how many keywords must match
}

var signatures = []Signature{
	{
		Type:   TypeTestOutput,
		Weight: 2,
		Keywords: []string{
			"PASS", "FAIL", "test", "assert", "expect",
			"--- PASS", "--- FAIL", "=== RUN",
			"test result", "passed", "failed",
			"Test Suites:", "Tests:", "ok ",
			"✓", "✗", "✘",
		},
	},
	{
		Type:   TypeBuildOutput,
		Weight: 2,
		Keywords: []string{
			"Compiling", "Linking", "Building",
			"compiled", "built", "error[",
			"warning:", "error:", "undefined",
			"cannot find", "no such file",
			"ld:", "gcc:", "clang:",
		},
	},
	{
		Type:   TypeGitOutput,
		Weight: 2,
		Keywords: []string{
			"branch", "commit", "On branch",
			"Changes to be committed", "Changes not staged",
			"Untracked files", "nothing to commit",
			"HEAD detached", "merge", "rebase",
			"diff --git", "index ", "--- a/", "+++ b/",
		},
	},
	{
		Type:   TypeErrorOutput,
		Weight: 1,
		Keywords: []string{
			"Error", "error", "ERROR",
			"fatal", "Fatal", "FATAL",
			"panic", "Panic", "PANIC",
			"traceback", "Traceback",
			"exception", "Exception",
			"stack trace",
		},
	},
	{
		Type:   TypeListOutput,
		Weight: 3,
		Keywords: []string{
			"total ", "drwx", "-rw-",
			"CONTAINER ID", "IMAGE",
			"NAME ", "STATUS",
			"NAMESPACE", "READY",
		},
	},
	{
		Type:   TypeLogOutput,
		Weight: 2,
		Keywords: []string{
			"INFO", "DEBUG", "WARN", "ERROR",
			"[info]", "[debug]", "[warn]", "[error]",
			"timestamp", "level", "msg",
		},
	},
	{
		Type:   TypeHelpOutput,
		Weight: 2,
		Keywords: []string{
			"Usage:", "usage:", "USAGE:",
			"--help", "-h,", "Options:",
			"Commands:", "flags:", "Flags:",
			"SYNOPSIS", "DESCRIPTION",
		},
	},
	{
		Type:   TypeJSONOutput,
		Weight: 1,
		Keywords: []string{
			`{"`, `[{`, `"id"`, `"name"`,
		},
	},
}

// Classify determines the type of command output using keyword matching.
// Returns the best match and a confidence score (0.0-1.0).
func Classify(output string) (OutputType, float64) {
	if len(output) == 0 {
		return TypeUnknown, 0
	}

	// Quick structural checks
	trimmed := strings.TrimSpace(output)
	if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
		(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
		return TypeJSONOutput, 0.9
	}

	bestType := TypeUnknown
	bestScore := 0.0

	for _, sig := range signatures {
		matches := 0
		for _, kw := range sig.Keywords {
			if strings.Contains(output, kw) {
				matches++
			}
		}

		if matches >= sig.Weight {
			score := float64(matches) / float64(len(sig.Keywords))
			if score > bestScore {
				bestScore = score
				bestType = sig.Type
			}
		}
	}

	return bestType, bestScore
}

// HintFromClassification returns a compressor hint based on output classification
func HintFromClassification(t OutputType) string {
	switch t {
	case TypeTestOutput:
		return "test"
	case TypeBuildOutput:
		return "build"
	case TypeGitOutput:
		return "git"
	case TypeErrorOutput:
		return "error"
	case TypeHelpOutput:
		return "help"
	case TypeJSONOutput:
		return "json"
	default:
		return ""
	}
}

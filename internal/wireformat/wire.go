package wireformat

import (
	"fmt"
	"strings"
)

// Encode converts structured command output into an ultra-compact wire format
// designed to minimize token count while remaining readable by AI agents.
//
// The format uses single-char prefixes and terse separators:
//   E: = error, W: = warning, I: = info, S: = success
//   + = added, ~ = modified, - = removed, ? = untracked
//   | separates fields, , separates items in a list
//
// Examples:
//   "S:build ok 12pkg 0.3s"
//   "E:main.go:42:5 undefined foo"
//   "T:5/5pass 0fail 0.1s"
//   "G:b=main s=ok +M:src/main.go,src/handler.go ~M:README.md"

type Entry struct {
	Level   Level
	Content string
}

type Level byte

const (
	LvlSuccess Level = 'S'
	LvlError   Level = 'E'
	LvlWarning Level = 'W'
	LvlInfo    Level = 'I'
	LvlTest    Level = 'T'
	LvlGit     Level = 'G'
	LvlFile    Level = 'F'
	LvlRaw     Level = 'R'
)

type WireMessage struct {
	Entries []Entry
}

func (w *WireMessage) Add(level Level, content string) {
	w.Entries = append(w.Entries, Entry{Level: level, Content: content})
}

func (w *WireMessage) String() string {
	var parts []string
	for _, e := range w.Entries {
		parts = append(parts, fmt.Sprintf("%c:%s", e.Level, e.Content))
	}
	return strings.Join(parts, "\n")
}

// CompactGitStatus converts parsed git info into wire format
func CompactGitStatus(branch string, sync string, staged []string, unstaged []string, untracked []string) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("b=%s s=%s", branch, sync))

	if len(staged) > 0 {
		parts = append(parts, "+"+strings.Join(staged, ","))
	}
	if len(unstaged) > 0 {
		parts = append(parts, "~"+strings.Join(unstaged, ","))
	}
	if len(untracked) > 0 {
		if len(untracked) > 5 {
			parts = append(parts, fmt.Sprintf("?%d files", len(untracked)))
		} else {
			parts = append(parts, "?"+strings.Join(untracked, ","))
		}
	}
	return strings.Join(parts, " ")
}

// CompactTestResult converts test results into wire format
func CompactTestResult(passed int, failed int, duration string, failures []string) string {
	summary := fmt.Sprintf("%dp %df %s", passed, failed, duration)
	if len(failures) == 0 {
		return summary
	}

	var parts []string
	parts = append(parts, summary)
	for _, f := range failures {
		parts = append(parts, f)
	}
	return strings.Join(parts, "|")
}

// CompactBuildResult converts build output into wire format
func CompactBuildResult(ok bool, packages int, duration string, errors []string, warnCount int) string {
	if ok {
		s := fmt.Sprintf("ok %dpkg %s", packages, duration)
		if warnCount > 0 {
			s += fmt.Sprintf(" %dw", warnCount)
		}
		return s
	}

	var parts []string
	parts = append(parts, fmt.Sprintf("fail %dpkg %s", packages, duration))
	parts = append(parts, errors...)
	return strings.Join(parts, "|")
}

// CompactFileOutline converts file outline into wire format
func CompactFileOutline(filename string, lines int, entries []OutlineEntry) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("%s %dL", filename, lines))
	for _, e := range entries {
		parts = append(parts, fmt.Sprintf("%s:%s:%d", e.Kind, e.Name, e.Line))
	}
	return strings.Join(parts, " ")
}

type OutlineEntry struct {
	Kind string // f=func t=type m=method c=class i=impl
	Name string
	Line int
}

// CompactDirBriefing converts directory info into wire format
func CompactDirBriefing(name string, dirs int, files int, loc int, keyFiles []string) string {
	s := fmt.Sprintf("%s/ %dd %df %dL", name, dirs, files, loc)
	if len(keyFiles) > 0 {
		s += " k:" + strings.Join(keyFiles, ",")
	}
	return s
}

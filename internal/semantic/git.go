package semantic

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	gitBranchRe  = regexp.MustCompile(`On branch (\S+)`)
	gitSyncRe    = regexp.MustCompile(`Your branch is (.+?)\.`)
	gitStagedRe  = regexp.MustCompile(`(?m)^\s+(modified|new file|deleted|renamed):\s+(.+)$`)
	gitHintRe    = regexp.MustCompile(`(?m)^\s*\(use "git .+$`)
	gitBlankHead = regexp.MustCompile(`(?m)^Changes (to be committed|not staged for commit):$`)
	gitUntracked = regexp.MustCompile(`(?m)^Untracked files:$`)
)

func compressGit(text string, exitCode int) string {
	// Detect subcommand from content patterns
	if gitBranchRe.MatchString(text) && (gitStagedRe.MatchString(text) || strings.Contains(text, "nothing to commit")) {
		return compressGitStatus(text)
	}
	if strings.Contains(text, "commit ") && strings.Contains(text, "Author:") {
		return compressGitLog(text)
	}
	return text
}

func compressGitStatus(text string) string {
	var parts []string

	// Branch info
	if m := gitBranchRe.FindStringSubmatch(text); m != nil {
		branch := "branch=" + m[1]
		if s := gitSyncRe.FindStringSubmatch(text); s != nil {
			branch += " " + compactSync(s[1])
		}
		parts = append(parts, branch)
	}

	if strings.Contains(text, "nothing to commit") {
		parts = append(parts, "clean")
		return strings.Join(parts, "\n")
	}

	// Parse staged files
	staged := extractFileChanges(text, "Changes to be committed:", "Changes not staged")
	if len(staged) > 0 {
		parts = append(parts, "staged: "+strings.Join(staged, ", "))
	}

	// Parse unstaged files
	unstaged := extractFileChanges(text, "Changes not staged for commit:", "Untracked files:")
	if len(unstaged) > 0 {
		parts = append(parts, "unstaged: "+strings.Join(unstaged, ", "))
	}

	// Parse untracked
	untracked := extractUntracked(text)
	if len(untracked) > 0 {
		if len(untracked) <= 5 {
			parts = append(parts, "untracked: "+strings.Join(untracked, ", "))
		} else {
			parts = append(parts, fmt.Sprintf("untracked: %d files", len(untracked)))
		}
	}

	if len(parts) == 0 {
		return text
	}
	return strings.Join(parts, "\n") + "\n"
}

func extractFileChanges(text, startMarker, endMarker string) []string {
	start := strings.Index(text, startMarker)
	if start < 0 {
		return nil
	}
	end := len(text)
	if endMarker != "" {
		if idx := strings.Index(text[start+len(startMarker):], endMarker); idx >= 0 {
			end = start + len(startMarker) + idx
		}
	}
	section := text[start:end]

	var files []string
	for _, m := range gitStagedRe.FindAllStringSubmatch(section, -1) {
		prefix := shortStatus(m[1])
		files = append(files, prefix+" "+strings.TrimSpace(m[2]))
	}
	return files
}

func extractUntracked(text string) []string {
	idx := strings.Index(text, "Untracked files:")
	if idx < 0 {
		return nil
	}
	section := text[idx:]
	lines := strings.Split(section, "\n")
	var files []string
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "(") {
			continue
		}
		if strings.HasPrefix(line, "nothing added") {
			break
		}
		files = append(files, line)
	}
	return files
}

func shortStatus(status string) string {
	switch status {
	case "modified":
		return "M"
	case "new file":
		return "A"
	case "deleted":
		return "D"
	case "renamed":
		return "R"
	default:
		return "?"
	}
}

func compactSync(s string) string {
	if strings.Contains(s, "up to date") {
		return "sync=ok"
	}
	if strings.Contains(s, "ahead") {
		return "sync=ahead"
	}
	if strings.Contains(s, "behind") {
		return "sync=behind"
	}
	return "sync=" + s
}

func compressGitLog(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Skip empty lines, merge/author/date lines for compactness
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "Author:") || strings.HasPrefix(trimmed, "Date:") || strings.HasPrefix(trimmed, "Merge:") {
			continue
		}
		result = append(result, trimmed)
	}
	return strings.Join(result, "\n") + "\n"
}

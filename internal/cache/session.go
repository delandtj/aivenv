package cache

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileStatus indicates whether a file is new, unchanged, or changed since last read.
type FileStatus int

const (
	FileNew FileStatus = iota
	FileUnchanged
	FileChanged
)

// FileInfo stores metadata about a previously read file.
type FileInfo struct {
	Hash    string `json:"hash"`
	Lines   int    `json:"lines"`
	Size    int64  `json:"size"`
	Content string `json:"-"` // not persisted, used for diff
}

// Session tracks file reads within an aienv activation for cache and diff support.
type Session struct {
	dir   string
	files map[string]*FileInfo
}

// NewSession creates or loads a session from the given directory.
func NewSession(dir string) *Session {
	s := &Session{
		dir:   dir,
		files: make(map[string]*FileInfo),
	}
	s.load()
	return s
}

// CheckFile returns the status of a file relative to the last recorded read.
func (s *Session) CheckFile(path string, content []byte) FileStatus {
	hash := hashContent(content)
	abs, _ := filepath.Abs(path)

	info, exists := s.files[abs]
	if !exists {
		return FileNew
	}
	if info.Hash == hash {
		return FileUnchanged
	}
	return FileChanged
}

// RecordFile stores the file's content hash and metadata in the session cache.
func (s *Session) RecordFile(path string, content []byte) {
	abs, _ := filepath.Abs(path)
	hash := hashContent(content)
	lines := strings.Count(string(content), "\n")
	if len(content) > 0 && content[len(content)-1] != '\n' {
		lines++
	}

	s.files[abs] = &FileInfo{
		Hash:    hash,
		Lines:   lines,
		Size:    int64(len(content)),
		Content: string(content),
	}
	s.saveContent(hash, content)
	s.save()
}

// GetFileInfo returns stored metadata for a previously read file.
func (s *Session) GetFileInfo(path string) *FileInfo {
	abs, _ := filepath.Abs(path)
	return s.files[abs]
}

// GetDiff returns a simple line-by-line diff between the cached and new content.
func (s *Session) GetDiff(path string, newContent []byte) string {
	abs, _ := filepath.Abs(path)
	oldInfo := s.files[abs]
	if oldInfo == nil {
		return "[file changed, previous content not cached — showing outline]\n"
	}

	// Try in-memory content first, then disk cache
	oldContent := oldInfo.Content
	if oldContent == "" {
		oldContent = s.loadContent(oldInfo.Hash)
	}
	if oldContent == "" {
		return "[file changed, previous content not cached — showing outline]\n"
	}

	oldLines := strings.Split(oldContent, "\n")
	newLines := strings.Split(string(newContent), "\n")

	return simpleDiff(oldLines, newLines)
}

func simpleDiff(old, new []string) string {
	var b strings.Builder
	changes := 0

	// Simple line-by-line diff — not a full diff algorithm, but good enough
	// for showing what changed between reads
	maxLen := len(old)
	if len(new) > maxLen {
		maxLen = len(new)
	}

	i, j := 0, 0
	for i < len(old) && j < len(new) {
		if old[i] == new[j] {
			i++
			j++
			continue
		}
		// Lines differ — show the change
		changes++
		b.WriteString(fmt.Sprintf("@@ line %d @@\n", j+1))
		b.WriteString("- " + old[i] + "\n")
		b.WriteString("+ " + new[j] + "\n")
		i++
		j++

		if changes > 30 {
			b.WriteString(fmt.Sprintf("... (%d+ more changes, use cat -f for full file)\n", maxLen-j))
			break
		}
	}

	// Handle length differences
	if i < len(old) {
		b.WriteString(fmt.Sprintf("(%d lines removed at end)\n", len(old)-i))
	}
	if j < len(new) {
		b.WriteString(fmt.Sprintf("(%d lines added at end)\n", len(new)-j))
	}

	if changes == 0 {
		return "[no changes detected]\n"
	}

	return fmt.Sprintf("[%d changes since last read]\n%s", changes, b.String())
}

func hashContent(content []byte) string {
	h := sha256.Sum256(content)
	return fmt.Sprintf("%x", h)
}

func (s *Session) load() {
	if s.dir == "" {
		return
	}
	path := filepath.Join(s.dir, "cache.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	json.Unmarshal(data, &s.files)
}

func (s *Session) save() {
	if s.dir == "" {
		return
	}
	os.MkdirAll(s.dir, 0755)
	data, err := json.Marshal(s.files)
	if err != nil {
		return
	}
	os.WriteFile(filepath.Join(s.dir, "cache.json"), data, 0644)
}

func (s *Session) saveContent(hash string, content []byte) {
	if s.dir == "" {
		return
	}
	contentDir := filepath.Join(s.dir, "content")
	os.MkdirAll(contentDir, 0755)
	os.WriteFile(filepath.Join(contentDir, hash[:16]), content, 0644)
}

func (s *Session) loadContent(hash string) string {
	if s.dir == "" || hash == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(s.dir, "content", hash[:16]))
	if err != nil {
		return ""
	}
	return string(data)
}

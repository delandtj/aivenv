// Package cache provides per-session file tracking for aienv.
// It records content hashes of files read during a session so that
// subsequent reads can return "unchanged" or a diff instead of the full content,
// dramatically reducing token usage for repeated file reads.
package cache

// Package detect identifies project types and determines which tools
// should be shimmed. It scans for build files (go.mod, Cargo.toml,
// package.json, etc.) and resolves real tool paths for shim generation.
package detect

// Package config handles loading and merging of aienv configuration from
// ~/.aienvrc (global) and .aienvrc (per-project) files. Project config
// overrides global; list fields (shims, skip) accumulate across both.
package config

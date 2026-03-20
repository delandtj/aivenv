// Package shim generates executable shell scripts that intercept tool
// invocations. Each shim calls the real tool via its absolute path,
// captures the output, and pipes it through aienv's compression pipeline.
package shim

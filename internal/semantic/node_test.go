package semantic

import (
	"strings"
	"testing"
)

func TestCompressNpmInstall(t *testing.T) {
	input := `npm warn deprecated inflight@1.0.6: This module is not supported
npm warn deprecated rimraf@3.0.2: Rimraf versions prior to v4 are no longer supported
npm warn deprecated glob@7.2.3: Glob versions prior to v9 are no longer supported

added 487 packages, and audited 488 packages in 12s

73 packages are looking for funding
  run ` + "`npm fund`" + ` for details

2 high severity vulnerabilities
`
	got := Compress("npm", input, 0)
	if !strings.Contains(got, "487") {
		t.Errorf("should contain package count, got:\n%s", got)
	}
	if !strings.Contains(got, "warning") {
		t.Errorf("should contain warning info, got:\n%s", got)
	}
	if len(got) > len(input)/2 {
		t.Errorf("should compress significantly, input=%d output=%d", len(input), len(got))
	}
}

func TestCompressJest(t *testing.T) {
	input := `PASS src/utils.test.ts
PASS src/auth.test.ts
FAIL src/api.test.ts
  ● API > should handle errors

Tests:       1 failed, 15 passed, 16 total
Test Suites: 1 failed, 2 passed, 3 total
Time:        2.345 s
`
	got := Compress("npm", input, 1)
	if !strings.Contains(got, "Tests:") {
		t.Errorf("should contain test summary, got:\n%s", got)
	}
	if !strings.Contains(got, "FAIL") {
		t.Errorf("should contain failure, got:\n%s", got)
	}
}

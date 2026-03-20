package shim

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmonader/aienv/internal/config"
	"github.com/xmonader/aienv/internal/detect"
)

const catShimTemplate = `#!/bin/sh
# aienv shim for cat — returns outline on first read, supports -f and -l
if [ "$AIENV_RAW" = "1" ]; then
    exec %REAL_PATH% "$@"
fi

# Parse flags
full=0
lines=""
files=""
passthrough_args=""
while [ $# -gt 0 ]; do
    case "$1" in
        -f|--full)
            full=1
            shift
            ;;
        -l|--lines)
            lines="$2"
            shift 2
            ;;
        -*)
            passthrough_args="$passthrough_args $1"
            shift
            ;;
        *)
            files="$files $1"
            shift
            ;;
    esac
done

for f in $files; do
    if [ "$full" = "1" ]; then
        %AIENV_BIN% outline "$f" -f
    elif [ -n "$lines" ]; then
        %AIENV_BIN% outline "$f" -l "$lines"
    else
        %AIENV_BIN% outline "$f"
    fi
done
`

const genericShimTemplate = `#!/bin/sh
# aienv shim for %TOOL_NAME%
if [ "$AIENV_RAW" = "1" ]; then
    exec %REAL_PATH% "$@"
fi

# Run real command, capture output and exit code
tmpout=$(mktemp)
%REAL_PATH% "$@" > "$tmpout" 2>&1
ec=$?

# Compress output
AIENV_EXIT_CODE=$ec %AIENV_BIN% compress --hint=%HINT% --exit-code=$ec --command="%TOOL_NAME% $*" < "$tmpout"
rm -f "$tmpout"
exit $ec
`

const lsShimTemplate = `#!/bin/sh
# aienv shim for ls — compact output, skip noise dirs
if [ "$AIENV_RAW" = "1" ]; then
    exec %REAL_PATH% "$@"
fi

tmpout=$(mktemp)
%REAL_PATH% "$@" > "$tmpout" 2>&1
ec=$?

AIENV_EXIT_CODE=$ec %AIENV_BIN% compress --exit-code=$ec < "$tmpout"
rm -f "$tmpout"
exit $ec
`

// GenerateShims creates executable shim scripts in shimDir for each tool.
func GenerateShims(shimDir string, aienvBin string, tools []detect.ToolInfo, cfg config.Config) error {
	if err := os.MkdirAll(shimDir, 0755); err != nil {
		return fmt.Errorf("create shim dir: %w", err)
	}

	for _, tool := range tools {
		var content string
		switch tool.Name {
		case "cat":
			if cfg.CatMode == "full" {
				content = genericShimTemplate // full mode: just compress, no outline
			} else {
				content = catShimTemplate
			}
		case "ls":
			content = lsShimTemplate
		default:
			content = genericShimTemplate
		}

		content = strings.ReplaceAll(content, "%REAL_PATH%", tool.RealPath)
		content = strings.ReplaceAll(content, "%AIENV_BIN%", aienvBin)
		content = strings.ReplaceAll(content, "%TOOL_NAME%", tool.Name)

		hint := tool.Hint
		if hint == "" {
			hint = tool.Name
		}
		content = strings.ReplaceAll(content, "%HINT%", hint)

		shimPath := filepath.Join(shimDir, tool.Name)
		if err := os.WriteFile(shimPath, []byte(content), 0755); err != nil {
			return fmt.Errorf("write shim %s: %w", tool.Name, err)
		}
	}

	return nil
}

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xmonader/aienv/internal/detect"
	"github.com/xmonader/aienv/internal/shim"
)

func cmdActivate() {
	dir, _ := os.Getwd()
	aienvBin, _ := os.Executable()
	aienvBin, _ = filepath.Abs(aienvBin)

	proj := detect.DetectProject(dir)
	shimDir := filepath.Join(dir, ".aienv", "shims")
	sessionDir := filepath.Join(dir, ".aienv", "session")

	tools := detect.ToolsToShim(proj)

	err := shim.GenerateShims(shimDir, aienvBin, tools)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aienv: failed to generate shims: %v\n", err)
		os.Exit(1)
	}

	// Output shell script to stdout — caller evals it via source <(aienv activate)
	fmt.Printf(`# aienv activation script — eval this with: source <(aienv activate)
_AIENV_OLD_PATH="$PATH"
_AIENV_OLD_PS1="${PS1:-}"
_AIENV_DIR="%s"
_AIENV_BIN="%s"
export AIENV_ACTIVE=1
export AIENV_SESSION_DIR="%s"
export AIENV_PROJECT_DIR="%s"
export AIENV_PROJECT_TYPE="%s"
export PATH="%s:$PATH"

mkdir -p "%s"

# cd hook — provides directory briefing
_aienv_cd() {
    builtin cd "$@" && "$_AIENV_BIN" briefing "$(pwd)" 2>/dev/null
}
alias cd='_aienv_cd'

deactivate() {
    export PATH="$_AIENV_OLD_PATH"
    PS1="$_AIENV_OLD_PS1"
    unset AIENV_ACTIVE AIENV_SESSION_DIR AIENV_PROJECT_DIR AIENV_PROJECT_TYPE
    unset _AIENV_OLD_PATH _AIENV_OLD_PS1 _AIENV_DIR _AIENV_BIN
    unalias cd 2>/dev/null
    unset -f deactivate _aienv_cd
}

PS1="(aienv) ${PS1:-}"
echo "aienv: %s project detected" >&2
echo "aienv: shimming %d commands" >&2
echo "aienv: session cache at %s" >&2
echo "aienv: ready" >&2
`,
		filepath.Join(dir, ".aienv"),
		aienvBin,
		sessionDir,
		dir,
		proj.Type,
		shimDir,
		sessionDir,
		proj.Type,
		len(tools),
		sessionDir,
	)
}

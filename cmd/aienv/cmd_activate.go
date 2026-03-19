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

	llmStatus := "off"
	if os.Getenv("OPENROUTER_API_KEY") != "" || os.Getenv("AIENV_LLM_API_KEY") != "" {
		llmStatus = "on (LLM squeeze available)"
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

# Bash global output hook — intercepts ALL non-shimmed commands
# Uses DEBUG trap + PROMPT_COMMAND to capture and compress output
# Only active when AIENV_BASH_HOOK=1 (opt-in for global interception)
if [ "${AIENV_BASH_HOOK:-0}" = "1" ]; then
    _aienv_exec() {
        # Skip internal commands, builtins, and already-shimmed commands
        local cmd="${BASH_COMMAND%% *}"
        case "$cmd" in
            _aienv_*|deactivate|source|.|eval|exec|cd|export|unset|alias|unalias)
                return
                ;;
        esac
        # Check if this command has a shim (already handled)
        if [ -x "%s/$cmd" ]; then
            return
        fi
        # Set flag for PROMPT_COMMAND to know we ran an external command
        _AIENV_LAST_CMD="$BASH_COMMAND"
    }
    trap '_aienv_exec' DEBUG

    _aienv_old_prompt_command="${PROMPT_COMMAND:-}"
    _aienv_prompt_hook() {
        local ec=$?
        # Run original PROMPT_COMMAND
        if [ -n "$_aienv_old_prompt_command" ]; then
            eval "$_aienv_old_prompt_command"
        fi
        _AIENV_LAST_CMD=""
    }
    PROMPT_COMMAND="_aienv_prompt_hook"
fi

# aienv exec wrapper — run any command through the compressor
# Usage: aie <command> [args...]   (short alias)
#        aienv-exec <command> [args...]
aienv-exec() {
    if [ $# -eq 0 ]; then
        echo "usage: aienv-exec <command> [args...]" >&2
        return 1
    fi
    local cmd="$1"
    shift
    local tmpout
    tmpout=$(mktemp)
    # Find real command (bypass shims)
    local real_cmd
    real_cmd=$(PATH="$_AIENV_OLD_PATH" command -v "$cmd" 2>/dev/null || echo "$cmd")
    "$real_cmd" "$@" > "$tmpout" 2>&1
    local ec=$?
    AIENV_EXIT_CODE=$ec "$_AIENV_BIN" compress --command="$cmd $*" --exit-code=$ec < "$tmpout"
    rm -f "$tmpout"
    return $ec
}
alias aie='aienv-exec'

# aienv squeeze — pipe any output through LLM compression
# Usage: <command> | aienv-squeeze
# Only works when OPENROUTER_API_KEY or AIENV_LLM_API_KEY is set
aienv-squeeze() {
    "$_AIENV_BIN" compress --command="${1:-stdin}" --exit-code=0 < /dev/stdin
}
alias ais='aienv-squeeze'

deactivate() {
    export PATH="$_AIENV_OLD_PATH"
    PS1="$_AIENV_OLD_PS1"
    if [ "${AIENV_BASH_HOOK:-0}" = "1" ]; then
        trap - DEBUG
        PROMPT_COMMAND="$_aienv_old_prompt_command"
        unset _aienv_old_prompt_command _AIENV_LAST_CMD
    fi
    unset AIENV_ACTIVE AIENV_SESSION_DIR AIENV_PROJECT_DIR AIENV_PROJECT_TYPE AIENV_BASH_HOOK
    unset _AIENV_OLD_PATH _AIENV_OLD_PS1 _AIENV_DIR _AIENV_BIN
    unalias cd aie ais 2>/dev/null
    unset -f deactivate _aienv_cd _aienv_exec _aienv_prompt_hook aienv-exec aienv-squeeze
}

PS1="(aienv) ${PS1:-}"
echo "aienv: %s project detected" >&2
echo "aienv: shimming %d commands" >&2
echo "aienv: LLM squeeze: %s" >&2
echo "aienv: session cache at %s" >&2
echo "aienv: helpers: aie <cmd> (compress any command), ais (pipe squeeze)" >&2
echo "aienv: ready" >&2
`,
		filepath.Join(dir, ".aienv"),
		aienvBin,
		sessionDir,
		dir,
		proj.Type,
		shimDir,
		sessionDir,
		shimDir, // for the shim check in _aienv_exec
		proj.Type,
		len(tools),
		llmStatus,
		sessionDir,
	)
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmonader/aienv/internal/config"
	"github.com/xmonader/aienv/internal/detect"
	"github.com/xmonader/aienv/internal/shim"
)

func cmdActivate() {
	dir, _ := os.Getwd()
	aienvBin, _ := os.Executable()
	aienvBin, _ = filepath.Abs(aienvBin)

	proj := detect.DetectProject(dir)
	cfg := config.Load(dir)
	shimDir := filepath.Join(dir, ".aienv", "shims")
	sessionDir := filepath.Join(dir, ".aienv", "session")
	aienvDir := filepath.Join(dir, ".aienv")

	tools := detect.ToolsToShim(proj)

	// Apply config: add extra shims
	for _, name := range cfg.ExtraShims {
		tools = detect.AddTool(tools, name, cfg.CustomHints[name])
	}
	// Apply config: remove skipped shims
	tools = detect.RemoveTools(tools, cfg.SkipShims)
	// Apply config: custom hints
	for name, hint := range cfg.CustomHints {
		tools = detect.SetHint(tools, name, hint)
	}

	err := shim.GenerateShims(shimDir, aienvBin, tools, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aienv: failed to generate shims: %v\n", err)
		os.Exit(1)
	}

	// Determine status strings for output
	llmStatus := "off"
	if cfg.LLMEnabled != nil && !*cfg.LLMEnabled {
		llmStatus = "disabled (config)"
	} else if os.Getenv("OPENROUTER_API_KEY") != "" || os.Getenv("AIENV_LLM_API_KEY") != "" {
		llmStatus = "on"
	}

	configSources := "defaults"
	home, _ := os.UserHomeDir()
	if _, serr := os.Stat(filepath.Join(home, ".aienvrc")); serr == nil {
		configSources = "~/.aienvrc"
	}
	if _, serr := os.Stat(filepath.Join(dir, ".aienvrc")); serr == nil {
		configSources += " + .aienvrc"
	}

	cdHook := ` && "$_AIENV_BIN" briefing "$(pwd)" 2>/dev/null`
	if !cfg.CdBriefing {
		cdHook = ""
	}

	var b strings.Builder

	// Shell preamble
	b.WriteString("# aienv activation script — eval with: source <(aienv activate)\n")
	fmt.Fprintf(&b, `_AIENV_OLD_PATH="$PATH"
_AIENV_OLD_PS1="${PS1:-}"
_AIENV_DIR="%s"
_AIENV_BIN="%s"
export AIENV_ACTIVE=1
export AIENV_SESSION_DIR="%s"
export AIENV_PROJECT_DIR="%s"
export AIENV_PROJECT_TYPE="%s"
export PATH="%s:$PATH"
`, aienvDir, aienvBin, sessionDir, dir, proj.Type, shimDir)

	fmt.Fprintf(&b, "\nmkdir -p \"%s\"\n", sessionDir)

	// cd hook
	fmt.Fprintf(&b, `
_aienv_cd() {
    builtin cd "$@"%s
}
alias cd='_aienv_cd'
`, cdHook)

	// Bash global hook (opt-in)
	fmt.Fprintf(&b, `
if [ "${AIENV_BASH_HOOK:-0}" = "1" ]; then
    _aienv_exec() {
        local cmd="${BASH_COMMAND%%%% *}"
        case "$cmd" in
            _aienv_*|deactivate|source|.|eval|exec|cd|export|unset|alias|unalias)
                return ;;
        esac
        if [ -x "%s/$cmd" ]; then
            return
        fi
        _AIENV_LAST_CMD="$BASH_COMMAND"
    }
    trap '_aienv_exec' DEBUG

    _aienv_old_prompt_command="${PROMPT_COMMAND:-}"
    _aienv_prompt_hook() {
        local ec=$?
        if [ -n "$_aienv_old_prompt_command" ]; then
            eval "$_aienv_old_prompt_command"
        fi
        _AIENV_LAST_CMD=""
    }
    PROMPT_COMMAND="_aienv_prompt_hook"
fi
`, shimDir)

	// Helper functions
	b.WriteString(`
aienv-exec() {
    if [ $# -eq 0 ]; then
        echo "usage: aienv-exec <command> [args...]" >&2
        return 1
    fi
    local cmd="$1"
    shift
    local tmpout
    tmpout=$(mktemp)
    local real_cmd
    real_cmd=$(PATH="$_AIENV_OLD_PATH" command -v "$cmd" 2>/dev/null || echo "$cmd")
    "$real_cmd" "$@" > "$tmpout" 2>&1
    local ec=$?
    AIENV_EXIT_CODE=$ec "$_AIENV_BIN" compress --command="$cmd $*" --exit-code=$ec < "$tmpout"
    rm -f "$tmpout"
    return $ec
}
alias aie='aienv-exec'

aienv-squeeze() {
    "$_AIENV_BIN" compress --command="${1:-stdin}" --exit-code=0 < /dev/stdin
}
alias ais='aienv-squeeze'
`)

	// Deactivate
	b.WriteString(`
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
`)

	// Activation messages
	fmt.Fprintf(&b, `
PS1="(aienv) ${PS1:-}"
echo "aienv: %s project detected" >&2
echo "aienv: shimming %d commands" >&2
echo "aienv: config: %s" >&2
echo "aienv: LLM squeeze: %s" >&2
echo "aienv: ready" >&2
`, proj.Type, len(tools), configSources, llmStatus)

	fmt.Print(b.String())
}

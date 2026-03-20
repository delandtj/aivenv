# aienv

An AI-optimized virtual environment for shell commands. Like Python's `venv`, but instead of isolating packages, it intercepts CLI output and compresses it for AI agent consumption — saving 40-90% of tokens.

```bash
source <(aienv activate)    # activate
cat server.go               # → file outline, not 500 raw lines
go test -v ./...            # → passes summarized, failures detailed
git status                  # → 3 compact lines, not 15 verbose ones
deactivate                  # → back to normal
```

Zero config. One binary. Works with any project.

## Why

AI coding agents (Claude Code, Cursor, Aider, etc.) read command output as tokens. Every token costs money and context window. Most CLI output is designed for humans — color codes, alignment padding, progress bars, verbose help text, decorative borders. An AI doesn't need any of that.

aienv sits between the AI agent and the shell, compressing output through 4 layers:

```
Command → ANSI Strip → Semantic Compress → Universal Cleanup → LLM Squeeze → Output
```

The result: the AI gets the same information in far fewer tokens.

## Install

```bash
# Build from source (requires Go 1.21+)
git clone https://github.com/xmonader/aienv
cd aienv
make build

# Optional: install to PATH
cp aienv /usr/local/bin/
```

## Quick Start

```bash
# Activate in any project directory
source <(aienv activate)

# That's it. All commands now produce compressed output.
# Use your AI agent normally — it sees compressed output automatically.

# When done
deactivate
```

## What It Does

### Smart File Reading

`cat` returns a file outline instead of raw content. The AI sees the structure and can request specific sections:

```
$ cat server.go

── server.go (487 lines) ──
imports: net/http, encoding/json, log, auth

  func     main                          :1   — entry point
  type     Config                        :15  — 6 fields
  type     Server                        :28  — 4 fields
  func     NewServer                     :35  — constructor
  method   (Server).Start                :52  — starts listener
  method   (Server).Stop                 :89  — graceful shutdown
  func     handleRequest                 :112 — main handler
  func     handleHealth                  :156 — health endpoint
  func     parseConfig                   :178 — reads env vars

[full: cat -f server.go] [lines: cat -l 112:140 server.go]
```

Then drill into what's needed:

```
$ cat -l 112:140 server.go    # just the function it needs
$ cat -f server.go            # full file when necessary
```

### Session Cache

aienv remembers what the AI has already read. Re-reading an unchanged file costs 1 line instead of hundreds:

```
$ cat main.go          # first read: outline (12 lines)
$ cat main.go          # second read:
[unchanged since last read, 142 lines, hash=a3f2b1c0]
```

If the file changed, it shows only the diff:

```
$ cat main.go          # after editing:
[2 changes since last read]
@@ line 42 @@
-     listener, err := net.Listen("tcp", s.addr)
+     listener, err := net.Listen("tcp", s.config.Addr)
@@ line 58 @@
-     log.Println("starting")
+     log.Printf("starting on %s", s.config.Addr)
```

### Semantic Compression

Each tool gets purpose-built compression that understands its output format:

**git status** — 15 lines → 3 lines:
```
branch=main sync=ok
staged: M src/main.go, M src/handler.go
unstaged: M README.md
```

**go test** — passes summarized, failures preserved:
```
PASS: TestAdd, TestSubtract, TestMultiply, TestDivide
FAIL: TestModulo
  math_test.go:42: expected 1, got 0
FAIL github.com/user/mathlib 0.003s
```

**npm install** — 20 lines → 2 lines:
```
added 487 packages (9 deprecated warnings)
2 high severity vulnerabilities
```

**docker build** — 35 lines → 1 line:
```
12 steps, downloaded 5 deps. Built lmn890opq123, tagged myapp:latest
```

Supported tools: git, go, python/pytest, cargo/rustc, npm/yarn/bun/pnpm, make, docker, plus auto-detection for unknown tools.

### Auto-Classification

When aienv doesn't know what tool produced the output, it classifies it automatically by analyzing the content:

```
# No hint needed — aienv detects this is test output and compresses accordingly
$ some-custom-test-runner | aienv-exec some-custom-test-runner
PASS: 45 tests
FAIL: TestEdgeCase at test_edge.py:23: assertion error
```

Detects: test output, build output, git output, errors, help text, JSON, log output.

### LLM Squeeze

For output that heuristics can't compress well, aienv can pipe it through a cheap LLM for intelligent summarization. Set `OPENROUTER_API_KEY` and it works automatically:

```bash
export OPENROUTER_API_KEY=sk-or-...    # any OpenRouter key
source <(aienv activate)

# LLM squeeze activates automatically when:
# - Output is still >300 chars after heuristic compression
# - Heuristic compression ratio was poor (>50% remaining)
# - An API key is available
```

The default model is `google/gemini-2.0-flash-001` (extremely cheap on OpenRouter). You can change it:

```bash
export AIENV_LLM_MODEL=anthropic/claude-haiku    # or any model
```

LLM squeeze fails open — if the API is down or slow, original output passes through unchanged.

### Directory Briefings

When you `cd` into a directory, aienv gives the AI a micro-summary:

```
$ cd src/server/
src/server/ — 3 dirs: handlers/ middleware/ models/, 12 files, 2.1K LOC (.go:1800 .go:300)
key: main.go, Makefile
```

The AI now knows the lay of the land without running `ls`, `wc -l`, `grep struct`, etc.

## Shell Helpers

```bash
# Compress any command's output (even non-shimmed ones)
aie kubectl get pods -A

# Pipe anything through the compressor
curl -s https://api.example.com/data | ais

# Bypass compression for one command
AIENV_RAW=1 cat server.go

# Full file content through the shim
cat -f server.go

# Specific line range
cat -l 50:80 server.go
```

## Configuration

aienv works with zero configuration. For customization, create `~/.aienvrc` (global) and/or `.aienvrc` (per-project):

```ini
# ~/.aienvrc — applies to all projects

[shims]
add = kubectl, helm, terraform    # extra commands to shim
skip = curl                       # commands to NOT shim

[hints]
terraform = build                 # treat terraform output like build output
helm = build
mycompany-cli = docker            # use docker compressor for this tool

[behavior]
cat_mode = outline                # outline (default), full, head
cd_briefing = true                # auto-briefing on cd (default: true)

[llm]
model = google/gemini-2.0-flash-001    # LLM model for squeeze
threshold = 300                        # min chars to trigger LLM
```

```ini
# .aienvrc — project-specific, overrides global

[shims]
add = mytest-runner
skip = docker                     # don't need docker compression here

[hints]
mytest-runner = go                # compress like go test output

[behavior]
cat_mode = full                   # this project wants full cat

[llm]
enabled = false                   # no LLM for this project
```

**Merge rules:** `add` and `skip` lists accumulate across global + project. Everything else: project overrides global.

## Using with AI Coding Agents

### MCP Server (Recommended)

The MCP server is the deepest integration — it replaces the agent's built-in file reading, directory listing, and command execution with aienv's compressed versions. This catches file reads that shell shims can't intercept.

```bash
# Build
make build

# Test it works
echo '{}' | ./aienv mcp
```

**Claude Code** — add to `.claude/settings.json` or `~/.claude/settings.json`:

```json
{
  "mcpServers": {
    "aienv": {
      "command": "/path/to/aienv",
      "args": ["mcp"]
    }
  }
}
```

**OpenCode** — add to your `opencode.json` or config:

```json
{
  "mcpServers": {
    "aienv": {
      "command": "/path/to/aienv",
      "args": ["mcp"]
    }
  }
}
```

The MCP server provides these tools to the agent:

| Tool | Purpose | Token Savings |
|------|---------|---------------|
| `read_file` | Outline on first read, "unchanged" on re-read, diff on modified | 90-99% |
| `read_file_full` | Full content when the agent needs it | 0% (escape hatch) |
| `read_file_lines` | Specific line range after seeing the outline | 80-95% |
| `list_directory` | Compact briefing instead of `ls` | 60-80% |
| `run_command` | Full compression pipeline for any shell command | 40-90% |
| `search_files` | Compressed grep results with truncation | 40-60% |

**With LLM squeeze** — set the env var before the agent launches:

```json
{
  "mcpServers": {
    "aienv": {
      "command": "/path/to/aienv",
      "args": ["mcp"],
      "env": {
        "OPENROUTER_API_KEY": "sk-or-..."
      }
    }
  }
}
```

### Shell Shims (Fallback)

For agents that don't support MCP, or as an additional layer on top of MCP, activate shell shims before launching the agent:

### Claude Code (shell shims)

Claude Code runs shell commands via its Bash tool. To make Claude Code use aienv, activate it in your shell before launching `claude`:

```bash
# 1. Build and install aienv
cd /path/to/aienv && make build
cp aienv /usr/local/bin/

# 2. Activate aienv in your terminal
source <(aienv activate)

# 3. Launch Claude Code from the same shell
claude
```

Claude Code will now inherit the modified `$PATH` with aienv shims. Every `cat`, `git`, `go test`, etc. that Claude runs goes through the compressor automatically. Claude doesn't need to know aienv exists — it just sees smaller output.

For persistent use, add activation to your shell profile:

```bash
# ~/.bashrc or ~/.zshrc
export PATH="/usr/local/bin:$PATH"
source <(aienv activate) 2>/dev/null
```

To enable LLM squeeze for maximum compression:

```bash
export OPENROUTER_API_KEY=sk-or-...
source <(aienv activate)
claude
```

**Tip:** Claude Code has its own `Read` tool for files, which bypasses `cat`. aienv's `cat` shim helps when Claude falls back to `cat` via the Bash tool, and the `git`/`go`/`make` shims help with every build and test command Claude runs.

### OpenCode

[OpenCode](https://github.com/opencode-ai/opencode) runs shell commands similarly. Activate aienv before launching:

```bash
# Activate aienv
source <(aienv activate)

# Launch OpenCode
opencode
```

OpenCode relies more heavily on shell commands for file reading and code exploration than Claude Code does, so aienv's `cat` outline shim and session cache have a bigger impact. Every file OpenCode reads through `cat` gets the outline treatment — structure first, details on demand.

For a project-specific setup, create a `.aienvrc` in your repo:

```ini
# .aienvrc — checked into the repo, works for all team members

[shims]
add = pnpm

[behavior]
cat_mode = outline

[llm]
enabled = true
```

Then anyone on the team gets the same optimized experience:

```bash
cd myproject/
source <(aienv activate)    # picks up .aienvrc automatically
opencode                     # compressed output for all commands
```

### Other Agents (Aider, Cursor, Copilot CLI)

The pattern is the same for any agent that runs shell commands:

```bash
source <(aienv activate)
<launch-your-agent>
```

aienv works at the `$PATH` level, so it's agent-agnostic. Any process that calls `git`, `cat`, `go`, `make`, etc. in the activated shell gets compressed output.

For agents that spawn their own shell (like Cursor's integrated terminal), you may need to add the activation to your shell profile (`~/.bashrc`) so child shells inherit it.

### What Gets Compressed (and What Doesn't)

When an AI agent runs commands through aienv:

| Agent Action | Without aienv | With aienv |
|---|---|---|
| Reads a 500-line file | 500 lines, ~2000 tokens | 12-line outline, ~50 tokens |
| Reads same file again | 500 lines again | "unchanged" — 1 line |
| Runs `go test -v` (all pass) | 50+ lines of RUN/PASS | 1 summary line |
| Runs `go test` (2 failures) | 50+ lines | 2 failure details only |
| Runs `git status` | 15 verbose lines | 3 compact lines |
| Runs `npm install` | 30+ lines of warnings | 2-3 summary lines |
| Runs `git diff` | Full diff | Full diff (errors/diffs are never compressed away) |

Things aienv intentionally does **not** compress:
- Error output when commands fail (preserved in full)
- `git diff` content (exact changes matter)
- Short output (<30 lines on success) that's already compact
- Any command run with `AIENV_RAW=1`

## How It Works

### Architecture

```
┌─────────────┐     ┌──────────────┐     ┌────────────┐     ┌──────────────┐
│  AI Agent    │────▶│  aienv shims │────▶│  real tool  │────▶│  compressor  │
│  (runs git)  │     │  (in PATH)   │     │  (/usr/bin) │     │  pipeline    │
└─────────────┘     └──────────────┘     └────────────┘     └──────────────┘
```

On activation, aienv:

1. Detects your project type (Go, Rust, Python, Node, etc.)
2. Reads `~/.aienvrc` + `.aienvrc` for custom config
3. Generates shim scripts in `.aienv/shims/` for each tool
4. Prepends `.aienv/shims/` to `$PATH`
5. Creates a session cache in `.aienv/session/`

Each shim:

1. Calls the real tool (absolute path — no recursion)
2. Captures stdout + stderr
3. Pipes through the 4-layer compressor
4. Returns compressed output with the original exit code preserved

### Compression Layers

| Layer | What | When |
|-------|------|------|
| **1. ANSI Strip** | Remove color codes, escape sequences | Always |
| **2. Semantic** | Tool-specific compression (git, go, cargo, etc.) | When tool is known or auto-classified |
| **3. Universal** | Whitespace normalization, table compression, smart truncation | Always |
| **4. LLM Squeeze** | Cheap LLM summarization | When heuristics weren't effective enough and API key is set |

### File Outline Languages

| Language | Detection | What's Extracted |
|----------|-----------|------------------|
| Go | `.go` | funcs, methods, types (with field count), consts, vars |
| Python | `.py` | classes, methods, functions, `__init__` |
| Rust | `.rs` | fn, struct, enum, trait, impl (with method count), mod, const |
| TypeScript/JS | `.ts` `.tsx` `.js` `.jsx` | classes, interfaces, functions, arrow functions, types, consts |
| Generic | anything else | regex-based: function/class/struct detection |

### Escape Hatches

| Method | Effect |
|--------|--------|
| `AIENV_RAW=1 <cmd>` | Bypass compression for one command |
| `cat -f <file>` | Full file content |
| `cat -l 50:80 <file>` | Specific line range |
| `deactivate` | Restore original environment |
| `[shims] skip = <tool>` | Never shim a specific tool |
| `[behavior] cat_mode = full` | Disable outline mode globally |

## Environment Variables

| Variable | Purpose |
|----------|---------|
| `OPENROUTER_API_KEY` | Enable LLM squeeze via OpenRouter |
| `AIENV_LLM_API_KEY` | Enable LLM squeeze via any OpenAI-compatible API |
| `AIENV_LLM_BASE_URL` | Custom LLM API endpoint |
| `AIENV_LLM_MODEL` | Override default LLM model |
| `AIENV_RAW` | Set to `1` to bypass compression |
| `AIENV_BASH_HOOK` | Set to `1` before activation for global bash interception |
| `AIENV_ACTIVE` | Set automatically — indicates aienv is active |
| `AIENV_SESSION_DIR` | Set automatically — path to session cache |

## Token Savings

Measured on real-world output:

| Scenario | Before | After | Reduction |
|----------|--------|-------|-----------|
| Read 500-line Go file | ~2000 tokens | ~50 tokens (outline) | **97%** |
| Re-read unchanged file | ~2000 tokens | ~10 tokens | **99%** |
| Re-read modified file | ~2000 tokens | ~30 tokens (diff) | **98%** |
| `go test -v` (50 tests, 2 failures) | ~400 tokens | ~40 tokens | **90%** |
| `git status` (typical) | ~120 tokens | ~25 tokens | **79%** |
| `npm install` (verbose) | ~300 tokens | ~20 tokens | **93%** |
| `docker build` (12 steps) | ~500 tokens | ~30 tokens | **94%** |
| Help text (any `--help`) | ~200 tokens | ~40 tokens | **80%** |
| JSON API response (large) | ~500 tokens | ~50 tokens | **90%** |

Conservative overall estimate: **40-90% token reduction** depending on the mix of commands.

## Project Structure

```
aienv/
├── cmd/aienv/              # CLI entry point and subcommands
├── internal/
│   ├── cache/              # Session cache (file hashes, re-read detection, diffs)
│   ├── classify/           # Auto-classification of unknown command output
│   ├── compress/           # Universal compressors (ANSI, whitespace, tables, truncation)
│   ├── config/             # ~/.aienvrc and .aienvrc parser
│   ├── context/            # Directory briefings
│   ├── detect/             # Project type detection, tool discovery
│   ├── llm/                # LLM squeeze (OpenRouter/OpenAI-compatible)
│   ├── outline/            # File outline generators (Go, Python, Rust, TS, generic)
│   ├── semantic/           # Per-tool compressors (git, go, cargo, npm, docker, etc.)
│   └── shim/               # Shell shim generator
├── Makefile
├── go.mod
└── README.md
```

## License

MIT

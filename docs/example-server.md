---
title: Example server
description: Run tiny-mcp, install it into every host in a scratch directory, and inspect the tool with mcpdev.
icon: lucide/play
---

# Example server

`examples/tiny-mcp` is a small MCP server you can build and run from a fresh
clone. It uses only the Go standard library and `mcpinstall`'s public packages,
adds no dependency to `go.mod`, and shows both halves of a real host project:
one tool served over stdio and the same binary handing every other command to
`cli.Run`.

## Try it in a scratch directory

This sequence always passes a scratch `--root` and `HOME`, so it never touches
your real host configuration. Build before changing `HOME` so the Go build
cache stays out of the scratch tree.

```sh
scratch="$(mktemp -d)"
tools="$(mktemp -d)"
go build -o "$tools/tiny-mcp" ./examples/tiny-mcp

mkdir -p "$scratch/project" "$scratch/agent-home"
unset XDG_CONFIG_HOME APPDATA LOCALAPPDATA CLAUDE_CONFIG_DIR CODEX_HOME \
  GROK_HOME KIMI_CODE_HOME KIRO_HOME COPILOT_HOME \
  PRIME_AGENT_CODING_AGENT_DIR PI_CODING_AGENT_DIR OMP_PROFILE PI_PROFILE \
  PI_CONFIG_DIR

run() {
  HOME="$scratch/agent-home" "$tools/tiny-mcp" "$@"
}

run install --host all --scope project --root "$scratch/project"
run install --host all --scope global --root "$scratch/agent-home"
run install-guidance --root "$scratch/project"
run install-skills --agent all --scope project --root "$scratch/project"
run install-hooks --agent claude --scope project --root "$scratch/project"

# Inspect a few generated files.
cat "$scratch/project/.mcp.json"
cat "$scratch/project/.codex/config.toml"
cat "$scratch/agent-home/.gemini/settings.json"

# Undo everything and confirm no files remain in the scratch tree.
run uninstall-hooks --agent claude --scope project --root "$scratch/project"
run uninstall-skills --agent all --scope project --root "$scratch/project"
run uninstall-guidance --root "$scratch/project"
run uninstall --host all --scope global --root "$scratch/agent-home"
run uninstall --host all --scope project --root "$scratch/project"
find "$scratch" -type f

rm -rf "$scratch" "$tools"
```

`--host all --scope project` configures the eight project hosts and reports
the global-only hosts as skipped with a reason. `--host all --scope global`
configures the twenty-three user-level hosts and skips Swival, which is
project-only, and ZCode, which accepts only HTTP entries.

`go run ./examples/tiny-mcp install --host all --scope project --root "$scratch/project"`
works from a fresh clone as well; create the scratch directory first.

## The server and its tool

With no arguments, `tiny-mcp` reads newline-delimited JSON-RPC messages from
stdin and writes one response per request to stdout. Notifications get no
response. It implements the tools surface of MCP:

- `initialize` returns the requested protocol version, the `tools`
  capability, and `serverInfo` naming `tiny-mcp` and its version.
- `ping` returns an empty object.
- `tools/list` returns one tool, `echo`, whose required `text` argument is a
  string.
- `tools/call` for `echo` returns the text unchanged as a text content item.

Unknown methods return JSON-RPC `-32601`; invalid parameters return `-32602`.
The server writes protocol bytes only to stdout, keeping errors on stderr.

Any argument selects the CLI instead: `tiny-mcp install --host all` writes host
configuration, `tiny-mcp hosts` lists the host matrix, and `tiny-mcp version`
prints the example's version.

## Embedded guidance, skill, and hook

The example's [Spec](embedding.md) declares all three extension surfaces:

- `guidance/claude.md` and `guidance/codex.md` install with
  `install-guidance` into `.claude/CLAUDE.md` and `AGENTS.md`.
- One Agent Skill named `tiny-mcp-guide` installs with `install-skills`.
- One `session-start` hook, `tiny-mcp hook --event session-start`, installs
  with `install-hooks`. It is illustrative: the example does not implement a
  `hook` subcommand.

## Golden tests and protocol proof

```sh
go test ./examples/...
mcpdev inspect -c "$tools/tiny-mcp"
mcpdev call echo -c "$tools/tiny-mcp" --args '{"text":"hello"}'
```

`go test ./examples/...` covers the stdout JSON-RPC exchange, the CLI handoff,
golden files for `.mcp.json`, `.cursor/mcp.json`, `.codex/config.toml`,
`opencode.json`, and `.gemini/settings.json`, the embedded guidance, skill,
and hook round trip, and a scratch tree with no remaining files after
`uninstall --host all`. `mcpdev` lists the single `echo` tool and calls it over
stdio, returning `hello` for the argument above.

## Limits

`tiny-mcp` is a fixture that proves `mcpinstall` works end to end, not a
production MCP server. It serves one stateless tool and does not implement
prompts, resources, or the hook command it registers. The example makes no
packaging or installation guarantees beyond what the tests in this repository
check.

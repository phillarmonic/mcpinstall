# tiny-mcp

`tiny-mcp` is a runnable example Model Context Protocol server built only on
the Go standard library and `mcpinstall`'s public packages. It serves one
`echo` tool over stdio and doubles as the starter template for a host command:
the same binary hands every other command to `mcpinstall/cli`.

It embeds a guidance directory, one Agent Skill, and one lifecycle hook. There
is no extra module dependency: the example only imports packages already in
`go.mod`.

## Build and run

From the repository root:

```sh
go build -o bin/tiny-mcp ./examples/tiny-mcp

# Serve the echo tool over stdio (the default when no arguments are given).
./bin/tiny-mcp

# Every other argument goes to the mcpinstall CLI.
./bin/tiny-mcp hosts
./bin/tiny-mcp version
```

The server writes JSON-RPC messages only to stdout and keeps diagnostics on
stderr. It implements `initialize`, `ping`, `tools/list`, and `tools/call` for
the single `echo` tool, which returns its `text` argument unchanged.

## Try it in a scratch directory

This sequence always passes a scratch `--root` and `HOME`, so it never touches
your real host configuration. Build before changing `HOME` so the Go build
cache is not written into the scratch tree.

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

`go run ./examples/tiny-mcp install --host all --scope project --root "$scratch/project"`
works too, as long as the scratch directory is created first.

## Protocol proof

With a binary built above, `mcpdev` can list and call the tool over stdio:

```sh
mcpdev inspect -c "$tools/tiny-mcp"
mcpdev call echo -c "$tools/tiny-mcp" --args '{"text":"hello"}'
```

`go test ./examples/...` covers the stdout JSON-RPC exchange, the CLI handoff,
golden install files, and the install/uninstall round trip without needing
`mcpdev`.

## Code layout

- `main.go` holds the `Spec`, the minimal stdio server, and the command
  dispatch. With no arguments it serves stdio; with any argument it calls
  `cli.Run`.
- `guidance/` holds embedded Markdown for Claude Code and Codex.
- `main_test.go` proves the server, golden files, embedded skill and hook, and
  the empty scratch tree after uninstall.
- `testdata/golden/` holds the expected configuration files written by
  `--host all`.

See `docs/example-server.md` for the full reference page.

## Limits

`tiny-mcp` is a fixture for `mcpinstall`, not a production MCP server. It
serves one tool, keeps no state, and does not implement prompts or resources.
The hook command it installs is illustrative; the example has no `hook`
subcommand of its own.

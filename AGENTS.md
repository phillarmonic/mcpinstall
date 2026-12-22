# Agent guidelines

This repository is the `github.com/phillarmonic/mcpinstall` Go module. It
installs MCP server entries, Agent Skills, lifecycle hooks, and guidance into
agent host configurations. Keep host knowledge in the host adapter or
descriptor, and keep orchestration in `install`.

## Package ownership

| Package | Single concern |
| --- | --- |
| `mcpinstall` (root) | Defines `Spec`, `Skill`, and `Hook`, the identity and embedded content a consumer supplies. |
| `cli` | Parses the command line, prints results, and returns exit codes. |
| `install` | Orchestrates MCP, skills, hooks, guidance, and legacy cleanup requests. |
| `platform` | Defines the adapter contract, scope, target, capabilities, and scope support. |
| `platform/catalog` | Resolves host names and aliases to adapters and reports their statuses. |
| `platform/common` | Merges and atomically writes shared JSON, JSONC, and TOML configuration. |
| `platform/hosts` | Holds the table-driven host matrix, descriptors, path builders, and entry builders. |
| `platform/skills` | Resolves Agent Skills roots and writes or removes managed skill files. |
| `platform/hooks` | Maps portable lifecycle events and writes host-specific hook configuration. |
| `platform/claude` | Adapts Claude Code's JSON MCP configuration. |
| `platform/codex` | Adapts Codex's TOML MCP configuration. |
| `platform/copilot` | Adapts Copilot in VS Code's JSON MCP configuration. |
| `platform/copilotjetbrains` | Adapts Copilot for JetBrains' JSON MCP configuration. |
| `platform/cursor` | Adapts Grok Build desktop's (formerly Cursor) JSON MCP configuration. |
| `platform/opencode` | Adapts OpenCode V1 and V2's JSON/JSONC MCP configuration. |

## Verification

Run the full local gate before considering a change complete:

```bash
xdrun ci
```

It runs dependency vulnerability checks, `go vet`, formatting and lint, unit
tests, build, source security checks, and the strict documentation build. For
automation changes, load the installed `drun` skill and edit
`.drun/spec.drun`; invoke tasks as `xdrun <task>`.

Tests and manual checks must never read or write a developer's real host
configuration. Use a scratch root and clear the host relocation variables
before resolving any user-level path: `XDG_CONFIG_HOME`, `APPDATA`,
`LOCALAPPDATA`, `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `GROK_HOME`,
`KIMI_CODE_HOME`, `KIRO_HOME`, `COPILOT_HOME`,
`PRIME_AGENT_CODING_AGENT_DIR`, `PI_CODING_AGENT_DIR`, `OMP_PROFILE`,
`PI_PROFILE`, and `PI_CONFIG_DIR`. Tests that can touch global paths must
set these variables to empty with `t.Setenv` before resolving a path.

## Documentation

The Zensical site lives at the repository root with pages under `docs/` and
configuration in `zensical.toml`. Build it strictly with
`uv run zensical build --clean --strict`; `xdrun ci` runs the same check.
When behaviour, CLI flags, supported hosts, or the development workflow
changes, update the affected documentation in the same commit. When a change
alters a page's visible UI or layout, inspect the rendered page in a browser
before calling the change complete.

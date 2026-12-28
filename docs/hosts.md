---
title: Hosts
description: The agent hosts mcpinstall configures, their files, keys, scope rules, and merge behavior.
icon: lucide/server
---

# Hosts

Each host has one adapter. The original six are small packages under
`platform/<host>`; the rest are descriptors in `platform/hosts`, where the path,
server table, and entry shape are data rather than hand-written code. The
[catalog](architecture.md#the-catalog) resolves a `--host` value onto the right
adapter.

This page covers MCP registration. Agent Skills and lifecycle hooks use their
own host matrices and configuration shapes; see
[Skills and hooks](skills-hooks.md). Persistent MCP tool approvals are covered
by [Trusting MCP tools](trust.md).

## Catalog

| Catalog name | Host | Scopes | Configuration file | Server key | Format |
| --- | --- | --- | --- | --- | --- |
| `claude` | Claude Code | project, global | `.mcp.json` (project), `~/.claude.json` or `$CLAUDE_CONFIG_DIR/.claude.json` (global) | `mcpServers` | JSON |
| `cursor` | Grok Build desktop (formerly Cursor) | project, global | `.cursor/mcp.json` (project and global) | `mcpServers` | JSON |
| `copilot` | Copilot in VS Code | project, global | `.vscode/mcp.json` (project), VS Code profile `mcp.json` (global) | `servers` | JSON |
| `copilot-jetbrains` | Copilot for JetBrains | project, global | `.github/mcp.json` (project); `$XDG_CONFIG_HOME/github-copilot/mcp.json` when `XDG_CONFIG_HOME` is absolute, otherwise `~/.config/github-copilot/intellij/mcp.json` (macOS/Linux) or `%LOCALAPPDATA%\github-copilot\intellij\mcp.json` (Windows) | `servers` | JSON |
| `codex` | Codex (ChatGPT) | project, global | `.codex/config.toml` or `$CODEX_HOME/config.toml` | `mcp_servers` | TOML |
| `opencode` | OpenCode V2 | project, global | `.opencode/opencode.json(c)` or `opencode.json(c)`; `$XDG_CONFIG_HOME/opencode/opencode.json(c)` globally | `mcp.servers` | JSON |
| `opencode1` | OpenCode V1 (legacy) | project, global | same file as OpenCode V2 | `mcp` | JSON |
| `claude-desktop` | Claude Desktop | global | `~/Library/Application Support/Claude/claude_desktop_config.json` (macOS), `%APPDATA%\Claude\...` (Windows), `$XDG_CONFIG_HOME/Claude/...` (Linux) | `mcpServers` | JSON |
| `gemini` | Gemini CLI | global | `~/.gemini/settings.json` | `mcpServers` | JSON |
| `openclaw` | OpenClaw | global | `~/.openclaw/config.json` | `mcp.servers` | JSON |
| `omp` | Oh My Pi / OMP | global | `~/.omp/agent/mcp.json`, a profile's `agent/mcp.json`, or `$PI_CODING_AGENT_DIR/mcp.json` | `mcpServers` | JSON |
| `antigravity` | Antigravity CLI | global | `~/.gemini/config/mcp_config.json` | `mcpServers` | JSON |
| `zero` | Zero | global | `$XDG_CONFIG_HOME/zero/config.json` (default `~/.config/zero/config.json`) | `mcp.servers` | JSON |
| `zcode` | ZCode | global | `~/.zcode/cli/config.json` | `mcp.servers` | JSON |
| `devin` | Devin CLI | global | `~/.config/devin/mcp_config.json` (macOS and Linux), `%APPDATA%\devin\mcp_config.json` (Windows) | `mcpServers` | JSON |
| `grok` | Grok Build terminal UI | project, global | `.grok/config.toml` (project), `$GROK_HOME/config.toml` (global, default `~/.grok/config.toml`) | `mcp_servers` | TOML |
| `kimi` | Kimi Code | global | `$KIMI_CODE_HOME/mcp.json` (default `~/.kimi-code/mcp.json`) | `mcpServers` | JSON |
| `kiro` | Kiro CLI | global | `$KIRO_HOME/settings/mcp.json` (default `~/.kiro/settings/mcp.json`) | `mcpServers` | JSON |
| `command-code` | Command Code | global | `~/.commandcode/mcp.json` | `mcpServers` | JSON |
| `ibm-bob` | IBM Bob | global | `~/.bob/settings/mcp.json` | `mcpServers` | JSON |
| `copilot-cli` | GitHub Copilot CLI | global | `$COPILOT_HOME/mcp-config.json` (default `~/.copilot/mcp-config.json`) | `mcpServers` | JSON |
| `droid` | Factory Droid | global | `~/.factory/mcp.json` | `mcpServers` | JSON |
| `swival` | Swival CLI | project | `.swival/mcp.json` at the nearest project root | `mcpServers` | JSON |
| `zed` | Zed | global | `~/.config/zed/settings.json` (macOS and Linux), `%APPDATA%\Zed\settings.json` (Windows) | `context_servers` | JSON |
| `muse` | Meta Muse Code | global | `$XDG_CONFIG_HOME/muse/settings.json` (default `~/.config/muse/settings.json`) | `mcpServers` or `mcp_servers` | JSON |
| `prime-agent` | Prime Agent | global | `$PRIME_AGENT_CODING_AGENT_DIR/settings.json` (default `~/.prime/agent/settings.json`) | `mcpServers` | JSON |

`--host all` expands to every name above except the legacy `opencode1`, which
shares OpenCode's configuration file with V2 and would otherwise write both
shapes into it. Two additional names are selectable but not swept into `all`:

| Catalog name | Host | Why it has no writer |
| --- | --- | --- |
| `dsh` | DeepSeek Harness | No fixed MCP file; the entry is a Cordis patch fragment. |
| `pi` | Pi | No native `mcp.json`; Pi uses a generated bridge extension. |

Selecting either explicitly returns that guidance instead of writing a file.

Values are case-insensitive, spaces and underscores fold to hyphens, and the
catalog accepts the aliases each host is commonly known by (`claude-code`,
`vscode-copilot`, `opencode2` and `opencode-v2` for OpenCode V2, `opencode-v1`
for OpenCode V1, `gemini-cli`, `agy`, `kimi-code`, `kiro-cli`, `cmdc`, `bob`,
`factory-droid`, `oh-my-pi`, `muse-code`, `primeagent`, `z-code`, `open-claw`,
`deepseek-harness`). The Grok Build rename adds `grok-build`, `grok-cli`, and
`grok-tui` for `grok`, and `grok-desktop` and `grok-build-desktop` for
`cursor`. The same aliases resolve in the Agent Skills and hooks host tables.

ai-memory documents hand-written recipes for Warp, Cline, Kilo Code, Goose,
Qwen Code, and OpenHuman but ships no `install-mcp` writer for them, so they are
not in this catalog. Crush, Pool, CodeBuddy, Hermes, and GrizzyBot are hook or
skill integrations rather than MCP config writers and are also out of scope. To
add a host that is missing here, follow [Adding a host](adding-a-host.md).

## Scope

A [scope](glossary.md#scope) decides the root the adapter resolves its path
against:

| Scope | Root | Example result |
| --- | --- | --- |
| `project` (default) | the current directory, or `--root` | `./.mcp.json` |
| `global` | the home directory, or `--root` | `~/.claude.json` |

`--root` overrides both. A host that has only a user-level file is reported as
skipped with a reason when a project-scope run includes it, rather than failing
the other hosts, and is counted as skipped in the summary instead of current. A
project-only host (`swival`) is skipped the same way in a global run. Paths
under the root print relative to it, even when `--root` is relative.

A host's own relocation variable (`CLAUDE_CONFIG_DIR`, `CODEX_HOME`,
`GROK_HOME`, `KIMI_CODE_HOME`, `KIRO_HOME`, `COPILOT_HOME`,
`PRIME_AGENT_CODING_AGENT_DIR`, `PI_CODING_AGENT_DIR`, `PI_CONFIG_DIR`,
`OMP_PROFILE` with its `PI_PROFILE` fallback, or `XDG_CONFIG_HOME`)
takes precedence over `--root`, because that is the path the host itself reads.
`GROK_HOME` relocates only the global Grok Build terminal UI file; its project
scope always writes `.grok/config.toml` under the project root. Clear a
variable when `--root` must be authoritative.

## Transport

A `Spec` can describe a stdio server or an HTTP one. Most hosts accept both;
the adapter translates the shared entry into the shape that host documents.

| Host | stdio | HTTP |
| --- | --- | --- |
| Claude Code | `command`/`args` | `type: http`, `url`, `headers` |
| Grok Build desktop (formerly Cursor) | `command`/`args` | `url`, `headers` |
| Copilot in VS Code | `type: stdio`, `command`, `args` | `type: http`, `url`, `headers` |
| Copilot for JetBrains | `command`/`args` | `type: http`, `url`, `headers` |
| Codex | `command`/`args` | `url`, `http_headers` or `bearer_token_env_var` |
| OpenCode V2 | `type: local`, one `command` array | `type: remote`, `url`, `headers`, `oauth: false` only with a header or token |
| OpenCode V1 | `type: local`, one `command` array, `enabled: true` | `type: remote`, `url`, `headers`, `enabled: true` |
| Gemini CLI | `command`/`args`, `timeout` | `httpUrl`, `timeout`, `headers` |
| Antigravity CLI | `command`/`args`, `timeout` | `serverUrl`, `timeout`, `headers` |
| OpenClaw | `command`/`args` | `url`, `transport: streamable-http` |
| OMP | `type: stdio`, `enabled` | `type: http`, `enabled` |
| Zero | `type: stdio` | `type: http`, `url`, `headers` |
| Devin | `command`/`args` | `url`, `transport: http` |
| Grok Build terminal UI | `command`/`args`, `enabled` | `url`, `enabled`, `headers` |
| Kimi Code | `command`/`args` | `url`, `headers` |
| Kiro CLI | `command`/`args` | `url`, `headers` (HTTPS or loopback HTTP) |
| Command Code | `transport: stdio`, `enabled` | `transport: http`, `enabled` |
| IBM Bob | `command`/`args` | `type: streamable-http`, `protocolNegotiation: legacy` |
| Copilot CLI | `type: local`, `tools: ["*"]` | `type: http`, `tools: ["*"]` |
| Factory Droid | `command`/`args` | `type: http`, `url`, `headers` |
| Swival | `type: stdio` | `type: http`, `url`, `headers` |
| Zed | `command`/`args` | `url`, `headers` |
| Muse | `type: stdio`, `mode: optional` | `type: http`, `mode: optional` |
| Prime Agent | `command`/`args` | `type: http`, `bearerTokenEnvVar` |
| ZCode | not supported; skipped with a warning | `type: http`, `url`, `headers` |

Claude Desktop's own file starts only stdio servers, so an HTTP Spec is bridged
through `npx -y mcp-remote <url>` and each header becomes an `mcp-remote
--header` argument.

## Per-host details

### Claude Code

Project scope uses the dedicated `.mcp.json`. Global scope keeps the server
alongside the rest of Claude Code's user state in `~/.claude.json`, or under
`$CLAUDE_CONFIG_DIR` when that variable relocates the config home.

### Grok Build desktop (formerly Cursor)

Cursor became Grok Build on 30 November 2026
(https://grok.com/news/cursor-is-now-grok-build): the desktop app is Grok Build
desktop and the terminal product is Grok Build terminal UI. The desktop app
still loads `.cursor/mcp.json` from the project and `~/.cursor/mcp.json` from
the home directory (https://cursor.com/docs/context/mcp), so the `cursor` host
keeps the historical `.cursor` paths for both scopes and writes the same
`mcpServers` entry in either. The catalog id stays `cursor`;
`grok-desktop` and `grok-build-desktop` are aliases for it. The desktop app's
data directory (for example `~/Library/Application Support/Cursor` on macOS)
is separate from the `.cursor` configuration directory and is not written by
this module.

Each Grok Build surface resolves its aliases and paths like this:

```mermaid
flowchart LR
  D1["grok-desktop<br/>grok-build-desktop"] --> DHost["cursor host<br/>Grok Build desktop"]
  DHost --> DF1[".cursor/mcp.json (project)"]
  DHost --> DF2["~/.cursor/mcp.json (global)"]
  T1["grok-build<br/>grok-cli<br/>grok-tui"] --> THost["grok host<br/>Grok Build terminal UI"]
  THost --> TF1[".grok/config.toml (project)"]
  THost --> TF2["$GROK_HOME/config.toml (global only)<br/>default ~/.grok/config.toml"]
  THost -. "compatibility read, config.toml wins" .-> Compat[".cursor/mcp.json"]
```

### Copilot in VS Code

Project scope writes the workspace `.vscode/mcp.json`. Global scope writes the
per-profile file, which lives outside the home directory on macOS and Windows.

VS Code names its server table `servers` and an earlier spelling used
`mcpServers`; the writer migrates that older key as it writes. Both forms carry
an explicit `type`.

### Copilot for JetBrains

Copilot for JetBrains reads a project file and a user-level file, as resolved by
plugin 1.21.1-261 (`McpConfigurationService.getConfigPath`,
`CopilotInstructionsConfigurationService`, and
`ProjectMcpConfigurationService`):

```mermaid
flowchart TD
  Start["copilot-jetbrains"] --> Scope{"scope"}
  Scope -->|project| Project[".github/mcp.json<br/>servers"]
  Scope -->|global| XDG{"XDG_CONFIG_HOME absolute?"}
  XDG -->|yes| Xdg["$XDG_CONFIG_HOME/github-copilot/mcp.json<br/>no intellij segment"]
  XDG -->|no| OS{"OS"}
  OS -->|macOS / Linux| Unix["~/.config/github-copilot/intellij/mcp.json"]
  OS -->|Windows| Win["%LOCALAPPDATA%\github-copilot\intellij\mcp.json<br/>or %USERPROFILE%\AppData\Local\..."]
  Project -. "warns if the same server is in .mcp.json" .-> McpJson[".mcp.json<br/>mcpServers, takes precedence"]
  Xdg -. "cleanup old location" .-> Old["$XDG_CONFIG_HOME/github-copilot/intellij/mcp.json"]
```

- **Project scope** writes `.github/mcp.json` under `servers`. The plugin reads
  `.github/mcp.json` first and `.mcp.json` (under `mcpServers`) after it, with
  the later entry winning; when `.mcp.json` defines the same server the adapter
  reports a warning because that entry takes precedence.
- **Global scope** uses `$XDG_CONFIG_HOME/github-copilot/mcp.json` when
  `XDG_CONFIG_HOME` is an absolute path, with no `intellij` segment. This
  branch applies on every OS, and a relative `XDG_CONFIG_HOME` is ignored.
- Otherwise global scope uses `%LOCALAPPDATA%\github-copilot\intellij\mcp.json`
  on Windows, falling back to
  `%USERPROFILE%\AppData\Local\github-copilot\intellij\mcp.json`, and
  `~/.config/github-copilot/intellij/mcp.json` on macOS and Linux. The
  `intellij` segment is a fixed literal in the plugin, so every JetBrains IDE
  shares one file in the fallback locations.
- When an absolute `XDG_CONFIG_HOME` is set, install and uninstall also remove
  the managed entry from the old
  `$XDG_CONFIG_HOME/github-copilot/intellij/mcp.json` location, so an entry
  written by an earlier release does not linger.

Global guidance (`global-copilot-instructions.md`) resolves its plugin
directory through the same function as `mcp.json`.

### Codex

Codex uses TOML under an `mcp_servers` table. The managed entry sets
`default_tools_approval_mode = "approve"`, because Codex otherwise prompts for
approval on every MCP tool call. An HTTP entry uses `http_headers` for a literal
header, or `bearer_token_env_var` when the caller names a variable through
`--token-env-var`.

### OpenCode

OpenCode V2 is the default `opencode` host. The documented locations are
`~/.config/opencode/opencode.json(c)` globally and `.opencode/opencode.json(c)`
or `opencode.json(c)` in a project
(https://v2.opencode.ai/config#locations,
https://v2.opencode.ai/mcp-servers.md, checked with OpenCode 2.5.1). The
undocumented global `config.json` is never chosen for a new entry; only a
managed entry left there by an older release is cleaned up. V2 merges
every discovered configuration file: any `.opencode` config overrides a direct
config, and `opencode.jsonc` overrides `opencode.json` in the same directory.
The adapter writes to the highest-precedence existing file so a lower-precedence
file cannot override the managed entry. When none exists, project scope defaults
to `opencode.json` (the file `opencode mcp add` creates) and global scope
defaults to `opencode.jsonc`.

V2 nests the server under `mcp.servers` and has no `enabled` field. A remote
entry sets `oauth: false` only when the server authenticates with a header or
token, because OAuth is enabled by default and disabling it blocks OAuth-only
servers. `opencode2` and `opencode-v2` remain aliases for `opencode`.

V1 stays selectable as `opencode1` or `opencode-v1` and writes the older shape
directly under `mcp`, with `enabled: true`. Installing V2 over an equal managed
V1 entry migrates it to `mcp.servers` and removes the V1 entry; a differing V1
entry is kept with a warning unless `--force` is passed. Uninstalling either
host removes the server from both shapes, so a V1 entry left by an older release
is cleaned up by a default `opencode` uninstall. Uninstall checks every OpenCode
config file in the scope, and installing V2 also migrates an equal entry found
outside the destination file.

V2 routes MCP tools through Code Mode by default, grouping them behind the
`execute` tool. `--tool-mode native` (or `ToolMode: "native"` on the Spec) adds
`"codemode": false` so each tool stays on the provider's native tool list.
V1 has no equivalent field and ignores the request.

### Gemini CLI and Antigravity CLI

Both use a 5000 ms `timeout`. Gemini names the remote URL `httpUrl`;
Antigravity names it `serverUrl`. Neither accepts the other's spelling.

### OpenClaw, Zero, and ZCode

These three nest their servers under `mcp.servers`. ZCode is additionally
HTTP-only: its schema keeps only `type`, `url`, `headers`, `enabled`, and
`timeoutMs`, and silently drops an entry with `command` or `args`.

### Grok Build terminal UI and Codex

Both are TOML. Grok Build terminal UI (the `grok` CLI/TUI) reads
`[mcp_servers]` from `.grok/config.toml` at project scope and
`~/.grok/config.toml` at global scope; `GROK_HOME` relocates the global file
only and does not affect project scope
(https://github.com/xai-org/grok-build, user guide 07). The terminal UI also
reads `.cursor/mcp.json` for compatibility, with `config.toml` winning on a
server-name clash. `grok-build`, `grok-cli`, and `grok-tui` resolve to
`grok`. Grok puts static headers under `[mcp_servers.<name>.headers]`;
Codex uses `[mcp_servers.<name>.http_headers]`. The key names are not
interchangeable.

### Kimi Code and Kiro CLI

Kimi Code treats an entry with `url` and no `transport` as streamable HTTP. Kiro
does the same. Kiro requires HTTPS for a remote server and accepts plain HTTP
only on loopback. Some upstreams need a schema-flavor query marker (`flavor=moonshot`
for Kimi, `flavor=bedrock` for Kiro); pass the full URL, marker included, when
your server needs one.

### IBM Bob

Bob's automatic negotiation probes `server/discover` before the standard MCP
initialize handshake, so the entry pins `protocolNegotiation` to `legacy`.

### Copilot CLI and Factory Droid

Copilot CLI's local and remote entries both carry `tools: ["*"]`. With
`--tool-mode native` they also carry `deferTools: "never"`, which keeps the
server's tools always loaded instead of deferred to tool search. Droid expands
`${VAR}` only inside headers, so a bearer supplied through `--token-env-var` is
written as a variable reference rather than copied into the file.

### Prime Agent

Prime Agent lists a user server only when it has an OAuth grant or a
`bearerTokenEnvVar` whose variable is set. The adapter writes the camelCase key
Prime Agent's loader reads.

### Muse

Muse drops its whole MCP block when both `mcpServers` and `mcp_servers` are
present, so the writer picks the map the file already uses and refuses a file
that holds both. A legacy `mcp_servers` entry renames `type` to `transport`, and
the file always carries `schema_version: 1`; Muse fails every command at startup
without it.

### Swival

Swival is project-scoped by design. The adapter walks up from the target root to
the nearest directory holding `.git` or `swival.toml`, then writes
`.swival/mcp.json`.

### Zed

Zed reads remote MCP servers from the top-level `context_servers` map in its
user `settings.json`.

### Claude Desktop

Claude Desktop's JSON config does not register HTTP transports directly. An
HTTP Spec is bridged through the community `mcp-remote` stdio shim, which needs
Node.js. The Windows MSIX package path is not auto-detected; point `--root` at
the active profile's `LocalCache\Roaming\Claude` directory when Claude Desktop
is installed as an MSIX package.

## Merge and safety rules

The JSON and TOML writers share one set of rules, built so an install never
damages a file the user also edits.

- **A valid container is required.** A file that is not valid JSON, JSONC, or
  TOML is preserved untouched and reported as a warning.
- **An existing entry is left alone.** Unless the caller passes `--force`, or the entry matches a known legacy template from an earlier version, the entry stays exactly as it was. When the existing entry differs from the requested one, the run exits 0 and reports `kept a different existing entry ... pass --force to overwrite` instead of `already current`. The report names only the config label and path, never entry fields, because headers can hold tokens. Equality compares decoded values regardless of map key order or numeric type, so an equal JSON or TOML entry still reports `already current`. Trust settings stored in the entry are not compared, and `--force` keeps them.
- **Emptying cleans up.** Removing the managed entry drops the server table
  when it empties, prunes a nested map, and drops the configuration file when
  nothing remains. A JSON table or file that still holds comments stays. Directories are left in place. Uninstall also removes the
  [tool approvals](trust.md#what-untrust-and-uninstall-remove) `trust` writes.
- **Writes are atomic.** Each write goes through a temporary `.mcpinstall-*.tmp` file in the target directory and a rename, so a process that dies mid-write cannot leave a half-written configuration.
- **A dry run changes nothing.** Adapters compute the same paths and warnings
  without touching the filesystem.
- **Devin entries moved.** Devin CLI v3000.3 and later read MCP servers from
  `mcp_config.json`, not `config.json`. An install moves a server that an
  earlier release wrote to `~/.devin/config.json` into the new file as it was,
  and deletes it from the old file once the new file is written. Uninstall
  removes it from both.

A JSON or [JSONC](glossary.md#jsonc) file is edited in place. Comments,
trailing commas, indentation, line endings, key order and every value the run
did not change stay as they were. Key order may matter to a host, for example in
OpenCode V1 `permission` patterns. Three cases differ:

- **A managed entry is replaced or removed.** Comments inside it go with it, and
  so does a comment at the end of a removed entry's last line. Comments on the
  lines above it stay.
- **The whole document is on one line.** Without comments it has no layout to
  keep, so it is spread over lines with two-space indentation.
- **The file has duplicate keys or invalid UTF-8.** It is rewritten as strict
  JSON with sorted keys and without comments.

TOML files are re-encoded, so their comments do not survive.

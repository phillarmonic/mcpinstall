---
title: Trusting MCP tools
description: How each host stores persistent MCP tool approvals, and what mcpinstall's trust and untrust commands write.
icon: lucide/shield-check
---

# Trusting MCP tools

Installing a server registers it, but most hosts still ask for approval the
first time an agent calls one of its tools. The `trust` and `untrust` commands
persist or remove server-wide approvals where a host documents a configuration
file for them. `trust` patches the existing host files; it does not install the
server itself, and hosts that require exact tool names are skipped because
`mcpinstall` does not connect to a server to discover its tools.

```bash
mytool trust --host all --scope global
mytool trust --host claude,cursor --scope project
mytool trust --host copilot-cli --scope project --root /work/my-repo
mytool untrust --host all --scope global
```

A host with no documented file writer is reported as `skipped: <reason>` and
counted as skipped, not failed. Repeating a trust run changes nothing.

## Files that are left alone

A file that does not parse, or that holds a setting with a shape `trust` cannot
edit (a string where a list is expected, say), is left untouched. The host is
reported as `skipped: preserved existing ... because <key> is not ...`, has
`skipped: true` in JSON output, and counts as skipped rather than as already
trusted or not trusted. One such setting stops the whole edit of that file, so a
host is never left half trusted. A `null` value is treated as absent.

In OpenCode V1, `"permission": "allow"` already covers every server and reports
`already trusted`. In the map form the last matching rule wins, so `trust` moves
the server's rule to the end when a later `ask` or `deny` rule could match its
tools. The `"ask"` and `"deny"` string forms are yours to change and
are preserved with the warning.

## What untrust and uninstall remove

`untrust` removes only the exact value `trust` writes. A `deny` rule, Codex's
`default_tools_approval_mode = "prompt"`, Gemini's `trust: false`, or another
OpenClaw approval mode stays where it is.

`uninstall` and `uninstall-legacy` remove the same values for the host and scope
they act on, so an old approval cannot pre-approve a later server with the same
name. That happens even when the server entry is already gone. An identical
value you wrote by hand cannot be told apart and is removed too. For OpenCode,
both `untrust` and `uninstall` check every existing configuration file, and
`uninstall` removes both the V1 and V2 rule shapes. For Copilot CLI,
a global `uninstall` removes this server's server-wide approval from every
location, and a project `uninstall` only from that project.
`uninstall-legacy` keeps a rule that the former name and the current one share,
such as Claude Code's `mcp__my_server__*` for both `my.server` and `my_server`.

`install` treats the trust settings that live inside the server entry (Codex's
`default_tools_approval_mode`, Gemini's `trust`, Kiro's `autoApprove` and
OpenClaw's `codex.defaultToolsApprovalMode`) as belonging to `trust`. They do
not make an existing entry differ, and `--force` keeps them as they are. A new
Codex entry is still written with `approve`.

## Cursor allowlist

A `mcpAllowlist` key in `permissions.json`
[replaces the in-app MCP allowlist](https://docs.grok.com/build/agents-window/reference/permissions),
and the user and project files are concatenated. When `trust` creates the key it
warns you: add the approvals you made in the app to that file. No warning is
given when the key already exists.

## Supported hosts

| Catalog name | What `trust` writes | File and scope |
| --- | --- | --- |
| `claude` | `permissions.allow: ["mcp__<server>__*"]`; project scope also adds the server to `enabledMcpjsonServers` so `.mcp.json` connects without a separate prompt | `.claude/settings.local.json` (project), `~/.claude/settings.json` or `$CLAUDE_CONFIG_DIR/settings.json` (global) |
| `cursor` | `mcpAllowlist: ["<server>:*"]` | `.cursor/permissions.json` (project), `~/.cursor/permissions.json` (global) |
| `codex` | `default_tools_approval_mode = "approve"` on the installed server table; install already writes it, so a fresh install is a no-op | `.codex/config.toml` (project), `$CODEX_HOME/config.toml` or `~/.codex/config.toml` (global) |
| `opencode` | Appends `{"action":"<server>_*","resource":"*","effect":"allow"}` to the ordered `permissions` list | Highest-precedence OpenCode config file; project or global |
| `opencode1` | `permission["<server>_*"] = "allow"` in the V1 permission map | Same file as OpenCode V1 |
| `gemini` | `mcpServers.<server>.trust = true` | `~/.gemini/settings.json` (global) |
| `kiro` | Adds `"*"` to `mcpServers.<server>.autoApprove`, keeping other tool names | `~/.kiro/settings/mcp.json` or `$KIRO_HOME/settings/mcp.json` (global) |
| `openclaw` | `mcp.servers.<server>.codex.defaultToolsApprovalMode = "approve"` | `~/.openclaw/config.json` (global) |
| `devin` | `permissions.allow: ["mcp__<server>__*"]` | `~/.config/devin/config.json` or `%APPDATA%\devin\config.json` (global) |
| `command-code` | `permissions.allow: ["mcp__<server>__*"]` | `~/.commandcode/settings.json` (global) |
| `kimi` | Appends `[[permission.rules]]` with `decision = "allow"` and `pattern = "mcp__<server>__*"` | `$KIMI_CODE_HOME/config.toml` or `~/.kimi-code/config.toml` (global) |
| `grok` | Adds `MCPTool(<server>__*)` to `[permission] allow` | `.grok/config.toml` (project), `$GROK_HOME/config.toml` or `~/.grok/config.toml` (global) |
| `antigravity` | `permissions.allow: ["mcp(<server>/*)"]` | `~/.gemini/antigravity-cli/settings.json` (global) |
| `copilot-cli` | A `{kind: "mcp", serverName: "<server>", toolName: null}` approval under the target location's `tool_approvals` | `$COPILOT_HOME/permissions-config.json` or `~/.copilot/permissions-config.json` |

### Copilot CLI locations

GitHub Copilot CLI scopes saved approvals to a repository or directory, not to
the whole machine. With `--scope project`, `trust` resolves the Git root above
`--root` and uses that absolute path as the location key. With `--scope global`
it uses the resolved global root, normally the home directory, and warns that
only that location is approved. Run it with `--scope project` once per
repository that should trust the server.

Symlinks are resolved first. mcpinstall writes the physical directory as the
location key. That is what this code writes, not a documented Copilot CLI rule.
`untrust` removes the approval of the one location it is run for, under both the
resolved and the unresolved spelling.

### OpenCode ordering

OpenCode V2 evaluates `permissions` in order and the last matching rule wins.
`trust` appends its allow rule, which overrides earlier denies. If the rule is
already there but a later `ask` or `deny` rule could match one of the server's
tools, `trust` moves it to the end. Wildcard patterns are read generously, so
`*` or `*_delete` count. You can add a deny after trusting to block a specific
tool, but running `trust` again moves the allow rule past it.

## Hosts without a file writer

These hosts still have an approval mechanism, but it is not a documented
server-wide setting in a configuration file that `mcpinstall` can merge safely.
Selecting one reports the reason instead of writing a guess.

| Catalog name | How the host handles MCP approval | Why `trust` skips it |
| --- | --- | --- |
| `copilot` (VS Code) | Tool approvals are saved in VS Code's own state store (`globalStorage/state.vscdb`) and the Copilot harness reads `permissions.allow` from `agent-host-config.json`; `chat.tools.global.autoApprove` is a broad global switch | No stable per-server configuration file is documented |
| `copilot-jetbrains` | The IDE plugin offers persistent per-tool controls | Approval state lives inside the plugin, not a documented config file |
| `claude-desktop` | Approvals are stored in app/account state (IndexedDB or connector tool settings); `claude_desktop_config.json` strips an `alwaysAllow` key | No file-based pre-approval for local servers |
| `omp` | `tools.approval.<tool>` in `~/.omp/agent/config.yml` accepts `allow`, `prompt`, or `deny` per exact registered tool name; `tools.approvalMode` sets the default for all tools | No server-wide wildcard is documented |
| `zed` | `agent.tool_permissions.tools."mcp:<server>:<tool>".default` is set per exact MCP tool, or `agent.tool_permissions.default` for every tool | No server-wide allow key is documented |
| `zcode` | `permission.allowedTools` in `~/.zcode/cli/config.json` lists exact tool names; `permission.mode` changes the mode for every tool | No server-wide wildcard is documented |
| `ibm-bob` | `alwaysAllow` on the server entry lists exact tool names, and the global MCP auto-approve setting must also be enabled | `alwaysAllow: ["*"]` is ignored; no server-wide wildcard is documented |
| `droid` | Persistent approvals are fingerprinted to the server's command or URL and managed with `droid mcp permissions`; autonomy levels decide when a prompt appears | No documented allowlist file to edit |
| `zero` | Persistent grants live in Zero's permission store; project-scoped MCP servers also need `zero trust` | No documented config allowlist |
| `muse` | Permission profiles and workspace grants decide eligibility; read-only MCP tools skip prompts under the default mode | No documented server-wide settings key |
| `prime-agent` | Has no built-in permission framework; tools run with the launching user's access | There is no MCP approval prompt to configure |
| `swival` | `commands` and `approved_buckets` gate shell commands, not MCP tool calls | No MCP approval setting exists |

## Research sources

The mechanisms above follow the vendor documentation checked for this release:
Claude Code permissions and settings reference, Codex MCP configuration, Cursor
`permissions.json` reference, OpenCode V2 permissions, Gemini CLI MCP server
settings, Kiro MCP configuration and permissions, OpenClaw MCP and tool policy,
Devin CLI permissions, Command Code permissions and settings, Kimi Code MCP
and config files, Grok Build permissions and settings reference, Antigravity CLI
permissions and settings, GitHub Copilot CLI configuration directory, VS Code
MCP trust and approvals, IBM Bob MCP and approval settings, Factory Droid MCP
permissions, Zed tool permissions, ZCode configuration schema, OMP approvals,
Muse Code permissions, Swival tools, and Prime Agent configuration.

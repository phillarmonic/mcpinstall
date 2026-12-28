---
title: CLI reference
description: Every command and flag mcpinstall exposes, plus its text and JSON output.
icon: lucide/terminal
---

# CLI reference

A host calls `cli.Run(spec, args, stdout, stderr)` and returns its exit code.
The command set is identical for every caller.

## Commands

| Command | Purpose |
| --- | --- |
| `install` | Register the server with a host. |
| `uninstall` | Remove the server from a host. |
| `trust` | Persist server-wide MCP tool approvals where a host supports them. |
| `untrust` | Remove the approvals `trust` wrote. |
| `uninstall-legacy` | Remove entries and guidance left by a former server name. |
| `install-guidance` | Install project agent guidance. |
| `uninstall-guidance` | Remove project agent guidance. |
| `global-guidance install` | Install user-level agent guidance. |
| `global-guidance uninstall` | Remove user-level agent guidance. |
| `install-skills` | Install the Spec's Agent Skills. |
| `uninstall-skills` | Remove the Spec's Agent Skills. |
| `install-hooks` | Install the Spec's lifecycle hooks. |
| `uninstall-hooks` | Remove the Spec's lifecycle hooks. |
| `hosts` | List the supported hosts and their capabilities. |
| `version` | Print the version. |

## install and uninstall

`install` and `uninstall` take the same flags and differ only in direction.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--host` | required | Comma-separated hosts, or `all`. |
| `--scope` | `project` | `project` or `global`. |
| `--root` | cwd, or home for global | Directory the scope resolves against. |
| `--command` | the Spec command | Executable hosts launch for a stdio entry. |
| `--transport` | inferred | `stdio` or `http`; a URL implies `http`. |
| `--url` | the Spec URL | Remote MCP endpoint for an HTTP entry. |
| `--header` | the Spec headers | HTTP header as `name=value`; repeatable. |
| `--token-env-var` | the Spec value | Environment variable holding the bearer for hosts that support indirection. |
| `--tool-mode` | the Spec value, else the host default | `code-mode` groups tools behind the host's execution tool; `native` puts each tool on the provider's tool list. |
| `--force` | `false` | Overwrite an existing managed entry. |
| `--dry-run` | `false` | Report pending changes without writing. |
| `--format` | `text` | `text` or `json`. |

```bash
mytool install --host claude
mytool install --host claude,cursor --scope global
mytool install --host all --command /opt/mytool/mytool-mcp
mytool install --host gemini --scope global --url https://mytool.example.com/mcp \
  --header 'Authorization=Bearer token'
mytool install --host opencode --scope global --tool-mode native
mytool uninstall --host codex --dry-run
```

`opencode` selects OpenCode V2, with `opencode2` and `opencode-v2` kept as
aliases. The legacy V1 writer is `opencode1` (alias `opencode-v1`) and is
excluded from `--host all` so the shared OpenCode file never receives both
shapes. Installing V2 over an equal managed V1 entry migrates it, and uninstall
removes the server from both shapes. The Grok Build rename aliases
`grok-build`, `grok-cli`, and `grok-tui` to `grok`, and `grok-desktop`
and `grok-build-desktop` to `cursor`; the same aliases work for skills and
hooks.

`--tool-mode native` asks hosts that distinguish the two surfaces to expose the server's tools directly. OpenCode V2 writes `"codemode": false`, and Copilot CLI writes `"deferTools": "never"` so tool search does not defer the server's tools. Other hosts ignore the flag. A Spec can set the same preference with `ToolMode`, and the flag overrides it. Changing the mode of an entry that is already installed needs `--force`, like any other change to a managed entry. Without `--force`, an existing entry that differs from the requested one is kept: the run exits 0, reports `kept a different existing entry ... pass --force to overwrite`, and never prints the existing entry's fields because headers can hold tokens. An equal entry still reports `already current`. [Trust settings](trust.md#what-untrust-and-uninstall-remove) inside an existing entry are not compared and survive `--force`.

`uninstall` also removes the tool approvals `trust` writes for that host and scope, so its paths can include a permissions file.

A host that has no configuration for the requested scope or cannot express
the requested transport is reported as `host: skipped: <reason>`, so
`--host all --scope project` still configures the project hosts without
counting the skipped ones as `already current`. ZCode is HTTP-only: a stdio run
skips it with a reason rather than failing the run.

Text output names the scope and root, one line per host, and the paths it wrote
or removed:

```text
project scope: /work/project

claude: wrote .mcp.json
cursor: already current
copilot-jetbrains: wrote .github/mcp.json

2 configured, 1 already current
```

A dry run prefixes `dry run: no files were written` and uses `would write` and `would remove`. An existing entry that differs reports a line such as `claude: kept a different existing entry for Claude MCP settings in /work/project/.mcp.json; pass --force to overwrite` instead of `already current`, and the closing summary counts it as `1 with a differing entry`. Paths inside the root print relative to it even when `--root` is relative, and a root that is the home directory keeps the `~` prefix.

`--format json` emits the same run as an envelope:

```json
{
  "action": "install",
  "scope": "project",
  "root": "/work/project",
  "dry_run": false,
  "summary": {
    "changed": 2,
    "differing": 0,
    "unchanged": 1,
    "skipped": 0,
    "failed": 0
  },
  "results": [
    {
      "host": "claude",
      "paths": [".mcp.json"]
    },
    {
      "host": "cursor"
    },
    {
      "host": "copilot-jetbrains",
      "paths": [".github/mcp.json"]
    }
  ]
}
```

Each result carries `host`, an `error` for a host that failed without stopping the others, the `paths` it changed, any `warnings`, `differing: true` when an existing entry was kept because it differs from the requested one, and `skipped: true` when the host has no configuration for the requested scope or transport, or when it left a config file untouched because the file is malformed or its server table has the wrong type. The reason is in `warnings`, and a `preserved existing ...` warning names the file. Install and uninstall both report such a host as skipped, never as `already current` or `not installed`, and a run that changes another file for the same host counts as changed. A differing result also carries the safe warning naming `--force`, without the existing entry's header values or tokens. Equal entries omit `differing` and report `already current` in text output. Skipped hosts omit `paths` and never report `already current`. The `summary` object counts changed, differing, unchanged, skipped and failed hosts once each; the hooks and skills JSON envelopes carry the same summary shape.

## trust and untrust

Persist or remove server-wide MCP tool approvals in each host's documented
permissions file. `trust` patches existing host files; it does not install the
server. A host that has no file writer, or that only supports per-tool
approvals by exact name, is reported as `skipped: <reason>`.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--host` | required | Comma-separated hosts, or `all`. |
| `--scope` | `project` | `project` or `global`. |
| `--root` | cwd, or home for global | Directory the scope resolves against. For `copilot-cli` project scope, the Git root above this directory is the saved location key. |
| `--dry-run` | `false` | Report pending changes without writing. |
| `--format` | `text` | `text` or `json`. |

```bash
mytool trust --host claude,codex,cursor --scope global
mytool trust --host all --scope global --dry-run
mytool trust --host copilot-cli --scope project
mytool untrust --host claude --scope project
```

Text output names the files changed, reports `already trusted` or `not
trusted` when a host had nothing to change, and lists skipped hosts with their
reason. A file that cannot be edited safely is one of those skips: its result
has `skipped: true` and a `preserved existing ...` warning, and it counts once,
as skipped. The JSON envelope uses `action: "trust"` or `"untrust"`, the same
`results` shape as install, and the same `summary` counts. See
[Trusting MCP tools](trust.md) for the per-host mechanism matrix and why some
hosts are skipped.

## uninstall-legacy

Removes a former server id and the guidance that still names it. The current
entry and guidance are left in place. The command is a usage error when the
Spec declares no `LegacyNames`.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--host` | `all` | Comma-separated hosts, or `all`. |
| `--scope` | `both` | `project`, `global`, or `both`. |
| `--root` | cwd or home | Project directory, or the home override for global scope. |
| `--format` | `text` | `text` or `json`. |
| `--dry-run` | `false` | Report pending changes without writing. |

```bash
mytool uninstall-legacy
mytool uninstall-legacy --scope project --dry-run
```

Each changed guidance path is reported once, even when harnesses share a
destination. A dry run lists the same paths as the real run and writes nothing.
See [Guidance](guidance.md#legacy-cleanup) for what the cleanup removes.

## install-guidance and uninstall-guidance

Write or remove project agent guidance without touching MCP configuration.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--root` | `.` | Project root directory. |
| `--harness` | `all` | Comma-separated harness file stems, such as `claude,codex`, or `all`. |
| `--force` | `false` | Overwrite existing guidance files. |
| `--dry-run` | `false` | Report pending changes without writing. |

```bash
mytool install-guidance
mytool install-guidance --harness cursor --force
mytool install-guidance --harness claude,codex
mytool uninstall-guidance
```

`--harness` accepts a comma-separated list of the harness stems the Spec embeds, or `all`. Entries are trimmed and duplicates are dropped. The whole list is validated before any file is written, so an empty entry or an unknown harness is a usage error that exits 2, lists the available harnesses, and writes nothing. Guidance help also lists the embedded harness stems. Each output line names one destination and every selected harness that shares it, such as `codex, opencode: wrote AGENTS.md`. A single-harness uninstall takes that harness's body out of a shared section and reports `opencode: updated AGENTS.md (still used by codex)` when another harness is installed there. It reports `kept` instead of `updated` when there was nothing to take out. Both exit 0. A Spec with no embedded guidance tree exits 1 and reports that the spec embeds no guidance. A valid run with nothing to change reports `guidance already current` on install, or `guidance not installed` on uninstall, and exits 0.

## global-guidance

Writes user-level guidance under the home directory so a working tree does not
need project guidance files. It takes the same flags as `install-guidance`,
where `--root` names the directory to treat as home.

```bash
mytool global-guidance install
mytool global-guidance uninstall --harness codex
```

## install-skills and uninstall-skills

Write or remove the `SKILL.md` files declared by `Spec.Skills`. Each skill lands
under the host's skills root, marked with `<!-- <marker>-managed: skill -->`.
An unmanaged same-named skill is refused unless `--force` is passed.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--agent` | required | `claude`, `agents`, `cursor`, `devin`, `grok`, `copilot-cli`, `hermes`, `both`, or `all`. |
| `--scope` | `project` | `project` or `global`. |
| `--root` | cwd, or home for global | Directory the scope resolves against. |
| `--force` | `false` | Replace a same-named skill that is not managed. |
| `--dry-run` | `false` | Report pending changes without writing. |
| `--format` | `text` | `text` or `json`. |

```bash
mytool install-skills --agent both
mytool install-skills --agent all --scope global
mytool uninstall-skills --agent claude
```

See [Skills and hooks](skills-hooks.md#agent-skills) for the per-host roots.

## install-hooks and uninstall-hooks

Write or remove lifecycle hooks in the host's native configuration. Portable
events are mapped onto each host's vocabulary; a re-apply replaces only this
tool's entries and preserves other tools' hooks.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--agent` | required | Comma-separated hooks hosts, or `all`. |
| `--scope` | `global` | `global`, or `project` for Claude Code. |
| `--root` | cwd, or home for global | Directory the scope resolves against. |
| `--dry-run` | `false` | Report pending changes without writing. |
| `--format` | `text` | `text` or `json`. |

```bash
mytool install-hooks --agent claude
mytool install-hooks --agent all --scope global
mytool uninstall-hooks --agent cursor
```

Only Claude Code has a project-level hook file. `--agent all --scope project`
configures Claude and reports the global-only hosts as skipped with a reason. See
[Skills and hooks](skills-hooks.md#lifecycle-hooks) for the host matrix and the
unsupported hosts.

## hosts

```bash
mytool hosts
```

Prints one line per MCP host with its format and server key, marks a host with
no writer as `guidance only`, and explains the `all` meta name. `all` expands
only to the supported hosts. Agent Skills and hooks use separate matrices; see
[Skills and hooks](skills-hooks.md).

## version

```bash
mytool version
```

Prints the `cli.Version` value, which a host sets from its own build.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | The run succeeded, including a run that had nothing to change. |
| `1` | A run failed, such as a host that could not write its configuration or a guidance command run against a Spec with no embedded guidance. |
| `2` | A usage error: unknown command, invalid flag, an unknown `--harness`, or a missing `--host` or `--agent`. |

---
title: Upgrading
description: Behaviour changes in mcpinstall 0.4.0 and 0.5.0, where files move, and the action each change needs.
icon: lucide/arrow-up-circle
---

# Upgrading

This page covers the behaviour changes in 0.5.0 first, then those between 0.3.0
and 0.4.0. The [changelog](changelog.md) lists every change. Most
upgrades need no manual file edits: running the installer again rewrites managed
entries and guidance in place. The sections below call out the cases where files
move or command output changes.

## From 0.4.0 to 0.5.0

- **Go 1.27 is the minimum.** The module now needs Go 1.27 or newer, because the
  JSON writer edits files through `github.com/concertalis/jsonetto` v0.3.0.
- **Devin CLI moved its MCP file.** `devin` writes `mcpServers` to
  `~/.config/devin/mcp_config.json`, the file Devin CLI v3000.3 and later read,
  not `~/.devin/config.json`. Re-run `install` for `devin` to move the entry.
  Uninstall removes it from both files.
- **JSON files keep their comments and layout.** A run changes only the entries
  it manages. Comments, trailing commas, indentation, key order and untouched
  values stay. A file with comments therefore stays JSONC after a write, where
  earlier releases turned it into strict JSON with sorted keys.
- **Uninstall can leave a commented file.** A file or server table that still
  holds comments is kept after its last managed entry is removed.
- **Uninstall removes tool approvals.** `uninstall` and `uninstall-legacy` also
  remove the [approvals](trust.md#what-untrust-and-uninstall-remove) that `trust`
  writes for the host and scope, including identical ones written by hand.

## Checklist

- Re-run `install` for `devin` so the entry moves to `mcp_config.json`.
- Re-run `install` for `opencode` so the OpenCode V2 entry is written to its
  new shape.
- Re-run `install-guidance` for `cursor` so the Cursor project rule file is
  written to its new path.
- Re-run `install` for `copilot-jetbrains` if you set an absolute
  `XDG_CONFIG_HOME`; the managed entry moves out of the `intellij` directory.
- Update scripts that parse JSON summaries, count skipped hosts, or expect a
  differing entry to be reported as current.
- Use `--harness claude,codex` instead of invoking the command once per
  harness. The CLI now accepts the comma-separated list directly.
- Remove any local workaround that split a comma-separated `--harness` value
  into separate invocations once the consumer upgrades to this release.

## OpenCode now means V2

`--host opencode` writes OpenCode V2's `mcp.servers` shape and no longer
duplicates the server under the V1 `mcp.<name>` key. The migration rules are:

- An existing V1 managed entry equal to the requested server migrates to V2.
- A differing V1 entry is kept with a warning unless `--force` is passed.
- Uninstall removes the server from both shapes, so a V1 entry left by an older
  release is cleaned up by a default `opencode` uninstall.
- Install and uninstall check every OpenCode config file in the scope, because
  0.3.0 could write to a file that is no longer the destination, including the
  global `config.json`. Install migrates an equal entry found there and keeps a
  differing one with a warning unless `--force` is passed.
- `opencode2` and `opencode-v2` remain aliases for `opencode`. OpenCode V1 is
  still selectable as `opencode1` or `opencode-v1`, and is excluded from
  `--host all` so the shared file cannot receive both shapes.
- V2 remote entries set `oauth: false` only when a header or token
  authenticates the server, because OAuth is enabled by default.
- The adapter picks the highest-precedence existing config file following
  OpenCode V2's merge order. The undocumented global `config.json` is no
  longer a candidate.

If a consumer still targets V1, select `opencode1` explicitly. Otherwise
re-run the install for `opencode` and inspect any warning about a differing V1
entry before passing `--force`. See [Hosts](hosts.md) for the file locations,
merge order, and entry shapes.

## Grok Build rename and aliases

Cursor is now labelled **Grok Build desktop (formerly Cursor)**, while host ids,
exported names, and `.cursor` paths stay unchanged. The `grok` host is
labelled **Grok Build terminal UI**. The aliases resolve across MCP hosts, Agent
Skills, and hooks:

| Alias | Resolves to |
| --- | --- |
| `grok-build`, `grok-cli`, `grok-tui` | `grok` |
| `grok-desktop`, `grok-build-desktop` | `cursor` |

`grok` supports project scope at `.grok/config.toml` and reads `GROK_HOME`
only at global scope. The terminal UI also reads `~/.cursor/hooks.json`, so
hooks installed for both `cursor` and `grok` may run twice. Install the hook
for one of them, or make the hook command idempotent.

## Cursor project guidance

Project guidance for `cursor` moves to
`.cursor/rules/<marker>.mdc` with `alwaysApply: true` frontmatter instead of
`.cursor/instructions.md`. Installing guidance removes the old
`.cursor/instructions.md` only when it is ours; a user-written file is left in
place. Agent Skills gain the `cursor` root at `.cursor/skills`. Re-run
`install-guidance` for the project to write the new rule file.

## Shared guidance destinations

Codex and OpenCode both read project `AGENTS.md`, and Copilot and Copilot for
JetBrains both read project `.github/copilot-instructions.md`. A run that
selects multiple harnesses sharing a destination now writes one managed section
with each distinct selected body once, in harness-name order.

- A second run reports `guidance already current` instead of rewriting the
  file.
- Each result line names every harness sharing the destination.
- Text outside the managed markers is preserved exactly.
- A single-harness uninstall removes that harness's body and keeps the shared
  section only while another harness is installed in it. Harnesses that embed
  identical bodies cannot be told apart, so uninstall them together.

## Copilot for JetBrains paths

Copilot for JetBrains now follows the paths plugin 1.21.1-261 reads:

- With an absolute `XDG_CONFIG_HOME`, global scope writes
  `$XDG_CONFIG_HOME/github-copilot/mcp.json` and
  `$XDG_CONFIG_HOME/github-copilot/global-copilot-instructions.md`, without an
  `intellij` segment. This applies on every operating system.
- A relative `XDG_CONFIG_HOME` is ignored.
- Without an absolute `XDG_CONFIG_HOME`, global scope falls back to
  `~/.config/github-copilot/intellij` on macOS and Linux, or
  `%LOCALAPPDATA%\github-copilot\intellij` (then
  `%USERPROFILE%\AppData\Local\github-copilot\intellij`) on Windows.
- Project scope is now supported. It writes `.github/mcp.json` under
  `servers` and warns when project `.mcp.json` defines the same server,
  because that entry takes precedence.

When an absolute `XDG_CONFIG_HOME` is set, install and uninstall also remove a
managed entry left in the old
`$XDG_CONFIG_HOME/github-copilot/intellij/mcp.json` location. Re-run the
install to relocate the entry. The MCP adapter and global guidance now resolve
the plugin directory through one function, so they cannot disagree about the
path.

## Guidance commands: comma lists and exit codes

Guidance commands accept a comma-separated `--harness` list, so
`--harness claude,codex` writes both destinations in one run. Entries are
trimmed, duplicates are dropped, and the whole list is validated before any
write. An empty entry or an unknown name exits 2 without writing files.
Guidance help lists every embedded harness stem.

Guidance commands also fail honestly when there is nothing to install or a
harness is unknown:

- A `Spec` with a nil `Guidance` tree exits 1 and reports that the spec
  embeds no guidance.
- `--harness` naming no embedded file exits 2 and lists the available
  harnesses.
- A valid run with nothing to change still reports `guidance already current`
  on install (or `guidance not installed` on uninstall) and exits 0.

The CLI exit codes are:

| Code | Meaning |
| --- | --- |
| `0` | The run succeeded, including a run that had nothing to change. |
| `1` | A run failed, such as a write error or a guidance command against a Spec with no embedded guidance tree. |
| `2` | A usage error: unknown command, invalid flag, an unknown `--harness`, an empty list entry, or a missing required host or agent. |

## Differing entries and atomic writes

Reinstalling over an MCP entry that differs from the requested one now exits 0
with a `differing` JSON outcome and a message naming `--force`, instead of
reporting `already current`. The message and JSON output name only the config
label and path, so existing header values and tokens never appear in them.

Equal entries still report `already current`. Key order and numeric types
compare by value across JSON and TOML. Atomic config writes now use the
`.mcpinstall-*.tmp` temporary prefix. Pass `--force` when you intend to
replace a differing entry; otherwise inspect the warning first.

## Skipped hosts, summaries, and relative paths

Skipped hosts in `install`, `install-hooks`, and `install-skills` now report
`skipped: <reason>` and a `skipped` result field instead of claiming
`already current`. Skipped results omit `paths`. The text and JSON summaries
count each host once under `changed`, `differing`, `unchanged`, `skipped`,
or `failed`. A consumer that reads the JSON envelope should use these fields
instead of inferring status from path presence.

Paths inside a relative `--root` now print relative for every host, including
swival and project hooks. Absolute roots keep absolute paths and the home
directory keeps the `~` prefix.

## Legacy cleanup

`uninstall-legacy` now strips legacy managed sections from every managed
guidance destination in both scopes, including the Claude Code, Copilot, and
Copilot for JetBrains files. Whole-file cleanup matches a legacy name as a
whole word, so a legacy name that is a substring of the current name leaves
current guidance in place, and a file carrying the current managed marker is
never deleted. Dry runs report the same unique paths as a real run without
writing. No new action is needed beyond running `uninstall-legacy` on
configurations that still carry a former server name.

## Other changes

The release also adds the Phillarmonic documentation site and pages under
`docs/`, including `docs/adding-a-host.md`, `docs/llms.txt`, and the
`examples/tiny-mcp` runnable example, plus `xdrun` automation for the local
quality gate, release preparation, and release notes. These do not change the
installed configuration or CLI behaviour.

## Consumer notes

These notes are for repositories that embed mcpinstall from a local checkout.

### Callers on v0.3.0

If a caller expands comma-separated `--harness` values into one invocation per harness, it can pass the list straight to `mcpinstallcli.Run` now. Callers that still pin v0.3.0 can keep that expansion loop until they upgrade.

The shared catalog also changed. `opencode` resolves to V2, `opencode1` (or `opencode-v1`) selects V1, and V1 is excluded from `--host all`. A host table or test that compares `catalog.All` with `catalog.Names()` should account for `opencode1` being available without being part of `--host all`.

### Callers on v0.1.0

`--host all` covers the newer host catalog as well. On a scratch home, the install and uninstall round-trip leaves no files behind.

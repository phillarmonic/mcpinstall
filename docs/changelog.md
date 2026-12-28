---
title: Changelog
description: Release history and unreleased changes for mcpinstall, mirrored from the repository changelog.
icon: lucide/scroll-text
---

# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Release sections are promoted from `Unreleased` by `xdrun prepare-release`.

## [Unreleased]

## [0.5.0] - 2026-12-28

### Added

- Added `trust` and `untrust` commands, plus `install.RunTrust`, to persist or remove server-wide MCP tool approvals per host. Supported writers cover Claude Code, Cursor / Grok Build desktop, Codex, OpenCode V1 and V2, Gemini CLI, Kiro, OpenClaw, Devin CLI, Command Code, Kimi Code, Grok Build terminal UI, Antigravity CLI and Copilot CLI; hosts without a documented server-wide file writer are skipped with the researched reason. Files with a setting that cannot be edited safely are preserved and reported as skipped, `untrust` removes only the values `trust` writes, and Cursor and Copilot CLI runs warn about how far their approval reaches. See [Trusting MCP tools](trust.md).

### Changed

- `uninstall` and `uninstall-legacy` also remove the tool approvals `trust` writes for the host and scope, including identical ones written by hand. A global Copilot CLI uninstall removes the server's approval from every location, and a project one only from that project.
- `install` no longer compares the trust settings of an existing Codex, Gemini CLI, Kiro or OpenClaw entry, and `--force` keeps them.
- The minimum Go version is now 1.27 (`go.mod` sets `go 1.27` and `toolchain go1.27.5`). The JSON writer now edits files in place, which uses the new direct dependency `github.com/concertalis/jsonetto` v0.3.0, and that module requires Go 1.27. Consumers on Go 1.26 must upgrade to build this release.

### Fixed

- JSON and JSONC config writes change only the parts a run touches. Comments, trailing commas, indentation, line endings, key order and untouched values stay as they were. Before, every rewrite dropped comments and sorted keys alphabetically, and key order can matter to a host that reads keys in order, such as OpenCode V1 `permission` patterns.
- Uninstall keeps a JSON file, server table or list that still holds comments after its last managed entry is gone. Comments inside the removed entry, or at the end of its last line, go with it.
- Uninstalling Zero or Kiro hooks no longer deletes a hooks file that also holds other settings.
- Devin CLI MCP servers are written to `~/.config/devin/mcp_config.json` (macOS and Linux) and `%APPDATA%\devin\mcp_config.json` (Windows), the path Devin CLI v3000.3 and later read, instead of `~/.devin/config.json`. An entry an earlier release wrote to the old file moves to the new one on install, and uninstall removes it from both files.
- An MCP config file that mcpinstall could not edit safely, because it is malformed or its server table has the wrong type, is now reported as `skipped` with its `preserved existing ...` warning on install and uninstall. Before, the host showed `already current` or `not installed` even though nothing was written or removed. A run that also changed another file still counts as changed, and the exit code is unchanged.

## [0.4.0] - 2026-12-22

### Added

- Added GitHub Actions workflows for CI on Ubuntu, macOS and Windows, GitHub Pages deployment from `master`, and tag-driven releases that write release notes from the promoted changelog section.
- Added the MIT `LICENSE`, `AGENTS.md` and `CLAUDE.md` repository guidance, and a `repertoire.yaml` skill manifest.
- Added `docs/upgrading.md`, covering every behaviour change in this release, including OpenCode V2 as `opencode`, the Grok Build rename and guidance paths, shared guidance destinations, Copilot for JetBrains XDG paths, guidance comma lists and exit codes, differing entries, skipped hosts, and legacy cleanup.
- Added `docs/adding-a-host.md`, a host contribution guide pinned in the site navigation, plus `CONTRIBUTING.md`, `SECURITY.md`, a pull request template, and GitHub issue forms for a host request and a wrong path report.
- Added `docs/llms.txt`, a hand-written setup guide for coding agents served byte-for-byte at `/llms.txt` and linked from the home page and FAQ, plus `docs/robots.txt` allowing the named crawlers and naming the sitemap and `overrides/main.html` with `SoftwareApplication` JSON-LD. `llms_test.go` checks the hosts, commands, and flags named in `docs/llms.txt` against the catalog, CLI help, and `examples/tiny-mcp/main.go`. The built-in `llmstxt` plugin stays off because it replaces the hand-written `llms.txt` with a generated index.
- Guidance commands accept a comma-separated `--harness` list, so `--harness claude,codex` writes both destinations in one run. Entries are trimmed, duplicates are dropped, and the whole list is validated before any write, so an empty entry or an unknown name exits 2 without writing files. Guidance help lists every embedded harness stem.
- `xdrun` automation for the local quality gate, release preparation, and release notes.
- `examples/tiny-mcp`, a runnable one-tool MCP stdio server built only on the standard library and the public packages. It embeds guidance for Claude Code and Codex, one Agent Skill, and one session-start hook; hands every CLI command to `cli.Run`; proves golden install files and an empty scratch tree after uninstall; and has a documentation page pinned in the site navigation.

### Changed

- Rebuilt `README.md` as a launch page with a captured `tiny-mcp` transcript, a before-and-after config comparison, a host table with scopes and formats, and a quick start checked against `examples/tiny-mcp/main.go` by `readme_test.go`. The README test also compares the host table and stated counts with `catalog.Names()` and `--host all`.
- Added Mermaid diagrams with the fullscreen pan and zoom viewer for the install flow, guidance destinations, Grok Build surfaces, and Copilot for JetBrains path branches, and added a Surface glossary term.
- Applied the Phillarmonic palette, mark, favicon, fonts, and repository card to the documentation site, and refreshed the Shiki highlighter for every fenced language with copy controls.
- Rewrote the documentation home around the phrase "install an MCP server into every agent host", turned `docs/installation.md` into `docs/get-started.md` built on `examples/tiny-mcp`, grouped the navigation into Start here, Guides, Reference, and Project, documented `Spec.ToolMode`, added a Tool mode glossary entry, and added FAQ, limitations, changelog, manual-config comparison, and add-mcp comparison pages.
- `--host opencode` now writes OpenCode V2's `mcp.servers` shape and no
  longer duplicates the server under the V1 `mcp.<name>` key. Existing V1
  entries equal to the requested server migrate to V2, differing V1 entries are
  kept with a warning unless `--force` is passed, and uninstall removes the
  server from both shapes. Both commands also clean managed entries that 0.3.0
  left in a lower-precedence file or the global `config.json`.
  `opencode2` and `opencode-v2` remain aliases for `opencode`; V1 is selectable as `opencode1` or `opencode-v1` and is excluded
  from `--host all`. OpenCode V2 remote entries now set `oauth: false` only when
  a header or token authenticates the server, the adapter picks the
  highest-precedence existing config following OpenCode's merge order, and the
  undocumented global `config.json` is no longer a candidate.
- Cursor is labeled Grok Build desktop (formerly Cursor) and `grok` is labeled Grok Build terminal UI after the 2026-11-30 rename, while host ids, exported names, and `.cursor` paths stay unchanged. `grok` supports project scope at `.grok/config.toml` and reads `GROK_HOME` only at global scope. `grok-build`, `grok-cli`, and `grok-tui` resolve to `grok`, and `grok-desktop` and `grok-build-desktop` resolve to `cursor`, across MCP hosts, Agent Skills, and hooks. Project guidance for `cursor` moves to `.cursor/rules/<marker>.mdc` with `alwaysApply` frontmatter, removing `.cursor/instructions.md` only when it is ours, and Agent Skills gain the `cursor` root at `.cursor/skills`. Documentation notes that the terminal UI also reads `~/.cursor/hooks.json`, so hooks installed for both `cursor` and `grok` may run twice.
- The Zensical documentation project lives at the repository root. Every published page URL is unchanged.

### Fixed

- Copilot for JetBrains now follows the paths plugin 1.21.1-261 reads: an absolute `XDG_CONFIG_HOME` writes `$XDG_CONFIG_HOME/github-copilot/mcp.json` and `global-copilot-instructions.md` without the `intellij` segment, a relative `XDG_CONFIG_HOME` is ignored, and the fallback stays under `github-copilot/intellij` (`%LOCALAPPDATA%` or `%USERPROFILE%\AppData\Local` on Windows). Install and uninstall clean a managed entry left in the old `intellij` path. `--host copilot-jetbrains` now also supports project scope, writing `.github/mcp.json` under `servers` and warning when project `.mcp.json` defines the same server, and the MCP adapter and global guidance resolve the plugin directory through one function.
- Guidance commands now work on Windows. They looked up embedded files with backslash paths, so every guidance install failed with `file does not exist` or `invalid argument`.
- Guidance commands now fail when `Spec.Guidance` is nil or `--harness` names no embedded file. A missing guidance tree exits 1 and reports that the spec embeds no guidance; an unknown harness exits 2 and lists the available harnesses. A valid run with nothing to change still reports `guidance already current` and exits 0.
- Guidance installs that share a destination, such as Codex and OpenCode on project `AGENTS.md`, now write one managed section with each distinct selected body once in harness-name order. A second run reports `guidance already current` instead of rewriting the file, each result line names every harness sharing the destination, and user text outside the markers is preserved exactly, including a file with no final newline. A single-harness uninstall removes that harness's body, keeps the section only while another harness is installed in it, and names that harness.
- `uninstall-legacy` now strips legacy managed sections from every managed guidance destination in both scopes, including Claude Code, Copilot, and Copilot for JetBrains files. Whole-file cleanup matches a legacy name as a whole word, so a legacy name that is a substring of the current name leaves current guidance in place, and a file carrying the current managed marker is never deleted. Dry runs report the same unique paths as a real run without writing.
- Reinstalling over an MCP entry that differs from the requested one now exits 0 with a `differing` JSON outcome and a message naming `--force` instead of reporting `already current`. The message names only the config label and path, so existing header values and tokens never appear in text or JSON output. Equal entries still report `already current`, key order and numeric types compare by value across JSON and TOML, and atomic config writes use the `.mcpinstall-*.tmp` temporary prefix.
- Skipped hosts in `install`, `install-hooks` and `install-skills` now report `skipped: <reason>` and a `skipped` result field instead of `already current`, and the text and JSON summaries count each host once as changed, differing, unchanged, skipped or failed. Paths inside a relative `--root` now print relative for every host, including swival and project hooks.

## [0.3.0] - 2026-11-14

### Changed

- Claude Code and Copilot guidance is written to the harness-native files each reads: `~/.claude/CLAUDE.md` and `.claude/CLAUDE.md` for Claude Code, and `~/.copilot/copilot-instructions.md` and `.github/copilot-instructions.md` for Copilot. The generic `.instructions.md` fallback stays for harnesses with no native path.
- Added Copilot for JetBrains global guidance in its plugin configuration directory, honoring `LOCALAPPDATA` on Windows and `XDG_CONFIG_HOME` elsewhere. Guidance destinations may be absolute so redirected config roots are written where the plugin reads them.

### Fixed

- Plain README formatting for the development replace directive.

## [0.2.0] - 2026-10-19

### Added

- Expanded the host catalog to the full matrix ported from ai-memory, with project, global, and guidance-only coverage.
- Agent Skills installation across the Claude Code, shared `.agents`, Devin, Grok, Copilot CLI, and Hermes roots.
- Lifecycle hooks for hosts with native hook configuration, mapped from a portable event vocabulary while preserving other tools' entries.
- Spec extensions for skills and hooks, plus `install-skills`, `install-hooks`, and `uninstall-hooks` CLI commands.
- `ToolMode: "native"` and `--tool-mode native` for hosts that distinguish deferred tool grouping, including OpenCode V2 and Copilot CLI.
- A Zensical documentation site covering architecture, hosts, CLI, embedding, guidance, skills and hooks, installation, development, and a glossary.

### Changed

- Adapters share nested JSON merging, transport handling, tool-mode fields, and entries helpers in `platform/common`.

## [0.1.0] - 2026-10-03

### Added

- Initial `mcpinstall` module with the `Spec` type and per-host configuration adapters for Claude Code, Codex, Copilot, Cursor, and OpenCode.
- Safe JSON, JSONC, and TOML merging that preserves unrelated entries.
- Managed guidance sections and legacy cleanup of files from earlier layouts.
- The parameterized `cli` command surface and `install.Run` orchestration.

[Unreleased]: https://github.com/phillarmonic/mcpinstall/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/phillarmonic/mcpinstall/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/phillarmonic/mcpinstall/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/phillarmonic/mcpinstall/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/phillarmonic/mcpinstall/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/phillarmonic/mcpinstall/releases/tag/v0.1.0

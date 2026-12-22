---
title: Guidance
description: How mcpinstall writes agent guidance, maps harness files to destinations, and manages shared files.
icon: lucide/notebook-pen
---

# Guidance

MCP registration tells a host how to launch a server. Guidance tells the model
when to prefer that server's tools. `mcpinstall` writes both from one
[Spec](embedding.md): the configuration adapters handle registration, and the
guidance tree handles the instructions.

## Harness files

The guidance tree holds one file per [harness](glossary.md#harness), named by
its stem. `guidance/cursor.md` targets Grok Build desktop (formerly Cursor),
`guidance/codex.md` targets Codex, and so on. The extension decides how the
body is written, so a project can embed Markdown, a `.mdc` Grok Build desktop
rule, or JSON.

## Destinations

| Harness file | Project scope | Global scope | Written as |
| --- | --- | --- | --- |
| `claude.md` | `.claude/CLAUDE.md` | `~/.claude/CLAUDE.md` | managed section |
| `cursor.md` | `.cursor/rules/<marker>.mdc` | `~/.cursor/rules/<marker>.mdc` | whole file |
| `copilot.md` | `.github/copilot-instructions.md` | `~/.copilot/copilot-instructions.md` | managed section |
| `copilot-jetbrains.md` | `.github/copilot-instructions.md` | `$XDG_CONFIG_HOME/github-copilot/global-copilot-instructions.md` when `XDG_CONFIG_HOME` is absolute, otherwise `~/.config/github-copilot/intellij/global-copilot-instructions.md` (macOS/Linux) or `%LOCALAPPDATA%\github-copilot\intellij\global-copilot-instructions.md` (Windows) | managed section |
| `codex.md` | `AGENTS.md` | `~/.codex/AGENTS.md` | managed section |
| `opencode.md` | `AGENTS.md` | `~/.config/opencode/AGENTS.md` | managed section |

At project scope, Codex and OpenCode share `AGENTS.md`, and Copilot and Copilot for JetBrains share `.github/copilot-instructions.md`. At global scope each managed harness writes its own file. The diagram maps the managed harnesses to their destinations.

```mermaid
flowchart TB
  subgraph Global["Global scope"]
    direction LR
    GClaude["claude.md"] --> GClaudeFile["~/.claude/CLAUDE.md"]
    GCursor["cursor.md"] --> GCursorFile["~/.cursor/rules/&lt;marker&gt;.mdc"]
    GCopilot["copilot.md"] --> GCopilotFile["~/.copilot/copilot-instructions.md"]
    GCodex["codex.md"] --> GCodexFile["~/.codex/AGENTS.md"]
    GOpenCode["opencode.md"] --> GOpenCodeFile["~/.config/opencode/AGENTS.md"]
    GJetBrains["copilot-jetbrains.md"] --> GJetBrainsFile["$XDG_CONFIG_HOME/github-copilot/<br/>global-copilot-instructions.md<br/>(fallback under github-copilot/intellij)"]
  end
  subgraph Project["Project scope"]
    direction LR
    PClaude["claude.md"] --> PClaudeFile[".claude/CLAUDE.md"]
    PCursor["cursor.md"] --> PCursorFile[".cursor/rules/&lt;marker&gt;.mdc"]
    PCopilot["copilot.md"] --> PCopilotFile[".github/copilot-instructions.md"]
    PJetBrains["copilot-jetbrains.md"] --> PCopilotFile
    PCodex["codex.md"] --> PAgents["AGENTS.md"]
    POpenCode["opencode.md"] --> PAgents
  end
```

A harness the module does not special-case falls back to
`.<harness>/instructions.md`. Both Grok Build desktop (formerly Cursor) rule
destinations keep the historical `.cursor` directory and get `alwaysApply`
frontmatter whose description comes from `Spec.CursorRuleDescription`, or a
generic default built from `Spec.Program`. The project rule moved from
`.cursor/instructions.md` to `.cursor/rules/<marker>.mdc`; install and uninstall
remove the old file when it belongs to this tool (its bytes match the embedded
cursor guidance or it carries the current marker) and leave any other
`.cursor/instructions.md` alone.

## Whole-file and managed guidance

A whole-file destination is owned by the tool. The file is written verbatim on
install and removed on uninstall (a `.mdc` destination carries the
`alwaysApply` frontmatter). An existing file is not overwritten unless
`--force` is passed, so a user's own rule file or `instructions.md` is left
alone.

Codex and OpenCode both read project `AGENTS.md`, and Copilot and Copilot for JetBrains both read project `.github/copilot-instructions.md`. Claude Code reads `.claude/CLAUDE.md`. At user scope each managed harness writes its own file: `~/.codex/AGENTS.md` for Codex, `~/.config/opencode/AGENTS.md` for OpenCode, `~/.claude/CLAUDE.md` for Claude Code, `~/.copilot/copilot-instructions.md` for Copilot, and `global-copilot-instructions.md` under `github-copilot` (absolute `XDG_CONFIG_HOME`) or `github-copilot/intellij` (fallback) for Copilot for JetBrains. The JetBrains path uses the same plugin-directory function as the MCP adapter, so an absolute `XDG_CONFIG_HOME` drops the `intellij` segment on every OS, Windows uses `LOCALAPPDATA` or `USERPROFILE`, and a relative `XDG_CONFIG_HOME` is ignored. Each managed destination writes only a delimited [managed section](glossary.md#managed-section) and leaves the rest of the file to the user:

```markdown
<!-- mytool-guidance:begin -->
...guidance body...
<!-- mytool-guidance:end -->
```

An install upserts the section in place and reports no change when the body already matches. `install.ApplyGuidance` groups the selected harnesses by resolved destination before it writes. When two harnesses share a destination and embed identical bodies, the section holds that body once. When their bodies differ, the section holds each distinct body once, in harness-name order, separated by a blank line, so installing Codex and OpenCode with different bodies leaves both in `AGENTS.md`. Installing one harness at a time keeps a body already in the shared section, so separate runs reach the same result. A second run writes nothing and reports `guidance already current`.

Each destination produces one result line naming every harness that shares it, such as `codex, opencode: wrote AGENTS.md`. Bytes outside the managed markers are left untouched on install and restored exactly when the section is removed. An uninstall deletes the file only when nothing else remains. A single-harness uninstall removes that harness's body and keeps the shared section only while another harness is installed in it, naming that harness. When harnesses embed identical bodies, the section cannot show which of them was installed, so removing one keeps it for the others. Passing every harness that shares the destination removes the section.

## Installing and removing

Project guidance comes from `install-guidance` and `uninstall-guidance`.
User-level guidance comes from `global-guidance install` and
`global-guidance uninstall`. Both accept `--root`, `--harness`, `--force`, and
`--dry-run`. `--harness` takes a comma-separated list of file stems from the
guidance tree, or `all`; entries are trimmed and duplicates are dropped. The
whole list is validated before any file is touched, so an unknown stem or an
empty entry is a usage error that lists the available stems, exits 2, and writes
nothing. Guidance help lists every embedded harness stem. A Spec with no
embedded guidance tree exits 1 and reports that the spec embeds no guidance. A
valid selection with nothing left to change exits 0 and reports `guidance
already current` on install, or `guidance not installed` on uninstall. See the
[CLI reference](cli.md#install-guidance-and-uninstall-guidance) and the
[exit codes](cli.md#exit-codes).

Registration and guidance are separate commands. `install` writes MCP
configuration only; the guidance commands read the embedded tree named by
`Spec.Guidance`, so a host can register the server and apply the instructions
in whichever order suits it.

## Legacy cleanup

`uninstall-legacy` removes what a former server name left behind, without
touching the current server. For every name in `Spec.LegacyNames` it removes
the server entry from each host configuration, deletes the Grok Build desktop
rule `<name>.mdc`, and strips `<name>-guidance` managed sections from every
managed guidance destination in both scopes. That covers `AGENTS.md`,
`.claude/CLAUDE.md`, `.github/copilot-instructions.md`,
`~/.copilot/copilot-instructions.md`, the JetBrains global file, and the
Codex and OpenCode user-level files, using the same destination map that writes
current guidance. Shared files keep the current `<marker>-guidance` section
and user text outside the legacy markers untouched.

Other whole-file destinations, such as the old project Grok Build desktop
instructions file, are deleted only when the body names the legacy server as a
whole word, so a legacy name that is a substring of the current name does not
remove current guidance.
A file that carries the current managed marker is never deleted. Each changed
path is reported once, and a dry run lists the same paths as a real run without
writing anything. The scope defaults to `both`, so a single run cleans project
and user-level files.

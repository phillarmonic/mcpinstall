---
title: mcpinstall vs manual configuration
description: Compare editing every agent host's MCP config by hand with one Spec and mcpinstall for registration, guidance, skills, and hooks.
icon: lucide/scale
---

# mcpinstall vs manual configuration

Manual MCP setup means opening each host's file, finding its server table, and writing the entry yourself. mcpinstall moves that work into one Go Spec and one `cli.Run` command, and extends the same path to guidance, Agent Skills, and lifecycle hooks. Here is what changes when you use the library.

| Job | Manual configuration | mcpinstall |
| --- | --- | --- |
| Host files | You look up and edit `.mcp.json`, `.cursor/mcp.json`, `.codex/config.toml`, `opencode.json`, and the other host paths and keys from each host's docs. | The catalog resolves 25 MCP host targets for `--host all` plus per-host aliases, paths, keys, and scope rules. |
| Existing file contents | You merge the entry by hand and risk disturbing adjacent settings or invalidating JSON, JSONC, or TOML. | Adapters merge the entry, keep unrelated settings, write atomically, and preserve a file they cannot parse. |
| Differing entries | A second edit can silently overwrite the old value. | A differing entry reports `differing` and needs `--force`; an equal entry reports `already current`. |
| Guidance | You copy agent instructions into each harness file and remove them later by hand. | `install-guidance` writes the matching harness file or a marker-delimited managed section and `uninstall-guidance` removes it. |
| Agent Skills | You create `<skill>/SKILL.md` in each root and track ownership yourself. | `install-skills --agent all` covers 7 skill roots with an ownership marker and refuses an unmanaged same-named directory. |
| Hooks | Each host's hook shape and event vocabulary is a separate edit. | `install-hooks --agent all` maps portable events onto 17 host configurations and removes only this tool's entries. |
| Undo and legacy cleanup | You reverse each edit and remember old server names. | `uninstall` removes the entry, `uninstall-legacy` removes former names and their guidance, and both accept `--dry-run`. |
| Automation output | Manual edits have no built-in preview or machine output. | `--dry-run` previews changes and `--format json` emits one result per host with summary counts. |

## What manual configuration still owns

mcpinstall does not replace the server itself, your release process, or your decision about which generated project files to commit. If you target one host, one file, and no guidance, skills, or hooks, a manual edit is still a reasonable choice and adds no dependency. The trade shows up when the host list grows, when a team needs repeatable installs, or when guidance and hooks have to stay in sync with the server entry.

## When mcpinstall is the better fit

- You ship a Go MCP server and want one binary to expose `install`, `uninstall`, and the other commands.
- You support more than one host, or you change the server's command, URL, or arguments often.
- You want guidance, Agent Skills, and hooks installed, updated, and removed with the same Spec and markers.
- You want previews and machine-readable results in CI or a setup script.

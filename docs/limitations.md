---
title: Limitations
description: What mcpinstall does not do, the host-specific limits, and where another tool or a manual edit is the better fit.
icon: lucide/triangle-alert
---

# Limitations

mcpinstall handles installation and removal of the configuration, guidance, skills, and hooks that a Spec describes. It does not try to be your MCP server runtime or a package manager. This page names the limits so you can check them against your project.

## Limits by area

| Area | Limit | What to do |
| --- | --- | --- |
| Server runtime | `mcpinstall` does not implement, start, or host an MCP server. Your binary still speaks MCP over stdio or HTTP. | Use an MCP SDK or the fixture in [`examples/tiny-mcp`](example-server.md) as a reference. |
| Registry | There is no registry, search, or package download. The Spec names the server your project already ships. | Use a registry or installer such as [add-mcp](vs-add-mcp.md) if you want to discover and install third-party servers. |
| Comments | JSON and JSONC files keep their comments, except those inside an entry the run replaces or removes, and those at the end of a removed entry's last line. A JSON file with duplicate keys is rewritten as strict JSON without comments. TOML files, such as those for Codex and Grok Build terminal UI, are re-encoded and lose their comments. | Keep a copy of a commented TOML file before you run a command. |
| Unknown files | A config file the parser cannot read is preserved rather than overwritten, and the run reports the failure. | Fix the file and rerun. |
| Differing entries | A server entry that differs from the Spec is not replaced until you pass `--force`. | Inspect the file, then use `--force` if the new entry is intended. |
| Guidance ownership | When harnesses that share a file embed identical guidance, uninstalling one keeps the section, because it cannot show which of them was installed. | Uninstall the harnesses that share the file together. |
| Unmanaged skills | A same-named skill directory without the ownership marker is refused unless `--force` is passed. | Remove or rename the directory, or pass `--force` deliberately. |
| Empty directories | Uninstall removes managed files and entries, but some empty parent directories can remain. | Remove them by hand if you need an empty tree. |
| Hook execution | `mcpinstall` writes hook configuration; it does not run the hook command or validate it at runtime. Unsupported portable events are skipped with a warning. | Test the hook command in your host. |
| Skill content | `install-skills` writes the `SKILL.md` you supply and adds the ownership marker; it does not validate or compile the content. | Keep skill content in your tests and review. |
| Git | Nothing is added to `.gitignore`, staged, or committed. | Decide per project whether to commit generated config files. |

## Host-specific limits

| Host or surface | Limit |
| --- | --- |
| ZCode | HTTP-only; a stdio Spec skips ZCode with a reason. |
| Swival | Project-only; global scope skips it. |
| Claude Desktop | Its config is stdio-only, so an HTTP server is bridged through `mcp-remote`. |
| OpenCode V1 | Selectable as `opencode1` or `opencode-v1`; excluded from `--host all` because V2 is the default. |
| DeepSeek Harness and Pi | Guidance-only: they have no fixed MCP configuration file. |
| Hooks, project scope | Only Claude Code has a project-level hook file. Other hook hosts are global-only and report a skipped reason. |
| Tool mode | Only OpenCode V2 and Copilot CLI honor `ToolMode: "native"`; other hosts ignore it. |
| Lifecycle hooks | A host with no equivalent for a portable event skips that hook with a warning. |
| Uninstall | Managed entries and files are removed; empty directories can remain. |

---
title: mcpinstall vs add-mcp
description: Compare add-mcp, an npm and TypeScript installer for adding MCP servers to agents, with mcpinstall, a Go library that also installs guidance, skills, and hooks.
icon: lucide/scale
---

# mcpinstall vs add-mcp

[add-mcp](https://github.com/neondatabase/add-mcp) is an npm command, TypeScript library, and registry that adds MCP servers to many coding agents. mcpinstall is a Go library and parameterized CLI that a server author embeds so the same binary registers the server and writes its guidance, Agent Skills, and lifecycle hooks. Both end up editing host configuration files; they aim at different users.

| Job | add-mcp | mcpinstall |
| --- | --- | --- |
| Primary user | People installing an MCP server into their agents, or a TypeScript CLI calling `upsertServer`. | Go authors shipping an MCP server that needs its own install and uninstall commands. |
| Runtime | Node.js and npx; ships as an npm package and TypeScript API. | Go; one Go module and two direct dependencies (`github.com/pelletier/go-toml/v2` and `github.com/concertalis/jsonetto`). |
| Entry point | `npx add-mcp <url-or-package>` or the programmatic `upsertServer`. | `cli.Run(spec, args, stdout, stderr)` in your binary, with `install`, `uninstall`, and the rest of the command set. |
| Server source | Takes a remote URL or package name, and can search the add-mcp registry. | Installs the server your Spec describes; there is no registry or package download. |
| Host coverage | Its README lists many agent targets, including Claude Code, Codex, Cursor, OpenCode, VS Code, and Grok Build. | 25 MCP host targets under `--host all`, 17 hook host configurations, and 7 Agent Skills roots. |
| Beyond MCP entries | Focuses on adding and managing MCP server entries. | Also installs managed guidance sections, Agent Skills, and lifecycle hooks, and removes them with ownership markers. |
| Preview and cleanup | Its CLI and library handle server upserts. | `--dry-run`, `--format json`, `uninstall`, and `uninstall-legacy` are part of the command surface. |

## When add-mcp is the better fit

Choose add-mcp when an end user wants to install an arbitrary server from a URL or package into agents, when the team is already on Node.js and TypeScript, or when registry search matters more than guidance, skills, and hooks.

## When mcpinstall is the better fit

Choose mcpinstall when you are writing the MCP server in Go and want your binary to own the install path, when one Spec should cover host config plus guidance, Agent Skills, and hooks, or when a team needs previews, JSON output, and clean removal of what it wrote.

## Can I use both?

Yes. add-mcp is a reasonable fit for servers a developer consumes from the npm or remote ecosystem; mcpinstall fits inside a server that developer's team builds and ships. Keep server keys distinct if both tools manage the same host file so each tool's entry stays unambiguous.

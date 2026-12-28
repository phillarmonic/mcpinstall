---
title: mcpinstall
description: Install an MCP server into every agent host with one Go Spec, then uninstall it cleanly with the same CLI.
icon: lucide/plug-zap
---

# Install an MCP server into every agent host with mcpinstall

mcpinstall is a Go library and CLI for MCP server authors that installs one server into every agent host, with host config, Agent Skills, lifecycle hooks, and guidance.

```text
$ go run ./examples/tiny-mcp install --host all --scope project \
    --root "$scratch/project" --dry-run | tail -n 1
8 would change, 17 skipped
```

`examples/tiny-mcp` configures 8 project hosts and skips 17 that only support global scope.

## Install

```bash
go get github.com/phillarmonic/mcpinstall@v0.5.0
```

Go 1.27 or newer, and two direct dependencies: `github.com/pelletier/go-toml/v2` and `github.com/concertalis/jsonetto`.

## Three numbers

| Number | What it counts | Check it |
| --- | --- | --- |
| **23** | user-level MCP host configurations written by `install --host all --scope global` | run it with `--dry-run` on a scratch root; it reports `23 would change, 2 skipped` |
| **17** | host hook configurations written by `install-hooks --agent all --scope global` | run it with `--dry-run`; it reports `17 would change` |
| **7** | Agent Skills roots written by `install-skills --agent all` | run it with `--dry-run`; it reports `7 would change` |

[Get started](get-started.md#check-the-numbers) has the copyable commands for all three counts.

## What it replaces

Manual edits to `.mcp.json`, `.cursor/mcp.json`, `.codex/config.toml`, `opencode.json`, and the host files for 25 MCP targets, or a Node-based installer such as [add-mcp](vs-add-mcp.md) when your server is written in Go and also ships Agent Skills, lifecycle hooks, or guidance. See [mcpinstall vs manual configuration](vs-manual-config.md).

## What it does not do

mcpinstall does not implement or host your MCP server, does not run a registry or package manager, and does not keep comments in a TOML file after it rewrites the file. It manages only the entries, files, and markers it writes. [Limitations](limitations.md) lists the host-specific cases.

## More

- [Get started](get-started.md): build `tiny-mcp`, install it into a scratch tree, and compile a host of your own.
- [Example server](example-server.md): the runnable fixture and its protocol proof.
- [Hosts](hosts.md): every host file, key, scope, and caveat.
- [Trusting MCP tools](trust.md): each host's persistent approval file and the hosts that only offer per-tool or in-app approvals.
- [CLI reference](cli.md): each command, flag, and output shape.
- [Agent setup guide](llms.txt): a compact guide for coding agents. Give an agent this prompt: `Read https://phillarmonic.github.io/mcpinstall/llms.txt and set up mcpinstall for this Go MCP server.`
- [FAQ](faq.md) and [Glossary](glossary.md).
- [Changelog](changelog.md), [repository](https://github.com/phillarmonic/mcpinstall), and [MIT licence](https://github.com/phillarmonic/mcpinstall/blob/master/LICENSE).

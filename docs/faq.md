---
title: FAQ
description: Answers to common questions about mcpinstall host coverage, merging, HTTP servers, skills, hooks, and uninstall.
icon: lucide/circle-help
---

# FAQ

## Is mcpinstall an MCP server?

No. `mcpinstall` is a Go library and CLI that registers an MCP server in agent host configuration files and installs its guidance, Agent Skills, and lifecycle hooks. [`examples/tiny-mcp`](example-server.md) is a runnable one-tool MCP server if you want a working server to try.

## How do I hand setup to a coding agent?

Point it at the agent setup guide at [llms.txt](https://phillarmonic.github.io/mcpinstall/llms.txt), or paste this prompt:

```text
Read https://phillarmonic.github.io/mcpinstall/llms.txt and set up mcpinstall for this Go MCP server.
```

## Which hosts does it support?

The catalog covers 25 MCP host targets under `--host all`, 17 hook hosts, 7 Agent Skills roots, and 2 guidance-only harnesses (DeepSeek Harness and Pi). [Hosts](hosts.md) lists every file, key, scope rule, and transport caveat. The main differences:

- ZCode accepts only HTTP entries.
- Swival is project-only.
- Claude Desktop bridges an HTTP server through `mcp-remote` because its config is stdio-only.
- `opencode1` is the legacy V1 writer and is excluded from `--host all`.
- Only Claude Code has a project-level hook file; the other 16 hook hosts are global-only.

## Does installing overwrite my existing config?

No. Each adapter merges the server entry into the existing JSON, JSONC, or TOML file and keeps unrelated entries. It writes atomically. A file it cannot parse is preserved rather than overwritten. If the server key already exists with a different entry, the run reports `differing` and asks for `--force`; an equal entry reports `already current`. In a JSON or JSONC file, comments, trailing commas, key order and every value the run did not change stay as they were. A TOML file loses its comments, because it is re-encoded.

## How do I install an HTTP server?

Set `URL` in the Spec; `Transport` defaults to `http` when `URL` is set. Use `Headers` for static values or `TokenEnvVar` where the host supports bearer indirection (Codex, Droid, and Prime Agent). `--url` and `--header` override the Spec for one run:

```bash
mytool install --host gemini --scope global \
  --url https://mytool.example.com/mcp \
  --header 'Authorization=Bearer token'
```

See [Embedding](embedding.md) and the [CLI reference](cli.md) for the fields and flags.

## What are Agent Skills and hooks?

Optional surfaces on the same Spec. `install-skills` writes a marked `SKILL.md` into each selected skill root; `install-hooks` maps a portable event such as `session-start` onto each host's native hook configuration. Uninstall removes only entries carrying the ownership marker. Unsupported events are skipped with a warning. See [Skills and hooks](skills-hooks.md).

## Can I run an install twice?

Yes. A repeated install that matches what is on disk reports `already current` and exits 0. A skipped host reports the reason, such as no project-level configuration. A differing server entry needs `--force` to replace. Preview any run with `--dry-run`, or read JSON output with `--format json`.

## What does uninstall leave behind?

It removes managed server entries, marker-delimited guidance sections, and marked skill and hook files. It may leave empty directories behind. Unmanaged entries and files, and guidance bodies of other installed harnesses, stay in place. `uninstall-legacy` removes entries and guidance for former server names.

## Does mcpinstall edit git or commit project files?

No. It writes configuration files and reports paths. Whether a project-scoped file such as `.mcp.json` is committed is up to you. Add any generated files you do not want to share to your `.gitignore`.

## Why is ToolMode ignored by my host?

Only OpenCode V2 (`opencode`) and Copilot CLI distinguish the native tool list from deferred tool grouping today. `ToolMode: "native"` writes `"codemode": false` for OpenCode and `"deferTools": "never"` for Copilot CLI; other hosts ignore the setting. `--tool-mode native` overrides it for one run.

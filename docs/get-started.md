---
title: Get started
description: Build tiny-mcp, install it into a scratch tree, uninstall it, and compile a host that embeds mcpinstall.
icon: lucide/rocket
---

# Get started

This walkthrough builds the runnable `examples/tiny-mcp` server, installs it into a scratch directory, inspects the files, and undoes the install. The last step uses the same `Spec` and `cli.Run` shape in a small host of your own.

## Build tiny-mcp

Run everything from the repository root. Build the binary before changing `HOME` so the Go build cache stays out of the scratch tree.

```bash
scratch="$(mktemp -d)"
tools="$(mktemp -d)"
mkdir -p "$scratch/project" "$scratch/home"
go build -o "$tools/tiny-mcp" ./examples/tiny-mcp
```

Clear the host relocation variables so nothing resolves a developer's real configuration:

```bash
unset XDG_CONFIG_HOME APPDATA LOCALAPPDATA CLAUDE_CONFIG_DIR CODEX_HOME \
  GROK_HOME KIMI_CODE_HOME KIRO_HOME COPILOT_HOME \
  PRIME_AGENT_CODING_AGENT_DIR PI_CODING_AGENT_DIR OMP_PROFILE PI_PROFILE \
  PI_CONFIG_DIR
```

`tiny-mcp` serves one `echo` tool over stdio when called with no arguments. Any argument hands control to `cli.Run`, so the same binary has the `install`, `hosts`, `version`, and other commands.

## Install into a scratch project

```bash
HOME="$scratch/home" "$tools/tiny-mcp" install --host all --scope project --root "$scratch/project"
```

The command reports `8 configured, 17 skipped`. It writes project files such as `.mcp.json`, `.cursor/mcp.json`, `.codex/config.toml`, and `opencode.json`; the 17 skipped hosts have no project-level configuration and take `--scope global`.

Inspect what was written:

```bash
cat "$scratch/project/.mcp.json"
cat "$scratch/project/.codex/config.toml"
```

The guidance, skill, and hook surfaces work the same way:

```bash
HOME="$scratch/home" "$tools/tiny-mcp" install-guidance --root "$scratch/project"
HOME="$scratch/home" "$tools/tiny-mcp" install-skills --agent all --scope project --root "$scratch/project"
HOME="$scratch/home" "$tools/tiny-mcp" install-hooks --agent claude --scope project --root "$scratch/project"
```

`--agent all` writes the `tiny-mcp-guide` skill to 7 roots. `install-hooks --agent claude` writes `.claude/settings.local.json`; only Claude Code has a project-level hook file, so this example keeps hooks project-scoped.

## Define a host in Go

Here is a complete `main.go` for a host called `mytool`. It embeds a guidance directory and passes a Spec to `cli.Run`:

```go
package main

import (
	"embed"
	"io/fs"
	"os"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/cli"
)

//go:embed guidance/*
var guidanceFS embed.FS

func main() {
	spec := mcpinstall.Spec{
		Name:     "mytool",
		Command:  "mytool-mcp",
		Program:  "mytool",
		Marker:   "mytool",
		Guidance: fs.FS(guidanceFS),
	}
	os.Exit(cli.Run(spec, os.Args[1:], os.Stdout, os.Stderr))
}
```

Build it in a scratch module:

```bash
module_dir="$(mktemp -d)"
cd "$module_dir"
mkdir -p guidance
printf '# mytool\n' > guidance/claude.md
go mod init mytool
go get github.com/phillarmonic/mcpinstall@v0.4.0
go build -o mytool .
./mytool hosts
```

The build compiles `main.go` and the embedded guidance file, and `./mytool hosts` prints the host matrix, including the MCP adapters and the guidance-only harnesses.

Against a local checkout, replace the `go get` line with a replace directive:

```bash
go mod edit -replace github.com/phillarmonic/mcpinstall=../phillarmonic/mcpinstall
go mod tidy
```

## Uninstall and check the tree

```bash
HOME="$scratch/home" "$tools/tiny-mcp" uninstall-hooks --agent claude --scope project --root "$scratch/project"
HOME="$scratch/home" "$tools/tiny-mcp" uninstall-skills --agent all --scope project --root "$scratch/project"
HOME="$scratch/home" "$tools/tiny-mcp" uninstall-guidance --root "$scratch/project"
HOME="$scratch/home" "$tools/tiny-mcp" uninstall --host all --scope project --root "$scratch/project"
find "$scratch" -type f
```

`find` prints nothing. Empty directories can remain because adapters do not prune every parent directory.

## Check the numbers

Run these against the scratch roots from above. Each command is a `--dry-run`, so it writes nothing.

```bash
HOME="$scratch/home" "$tools/tiny-mcp" install --host all --scope global --root "$scratch/home" --dry-run | tail -n 1
HOME="$scratch/home" "$tools/tiny-mcp" install-hooks --agent all --scope global --root "$scratch/home" --dry-run | tail -n 1
HOME="$scratch/home" "$tools/tiny-mcp" install-skills --agent all --scope global --root "$scratch/home" --dry-run | tail -n 1
```

Expected output:

```text
23 would change, 2 skipped
17 would change
7 would change
```

The first count is the user-level host total (23 configured plus 2 skipped: Swival is project-only and ZCode accepts only HTTP entries). Add the project count from above (8 configured plus 17 skipped) to get the same 25 MCP host targets.

## Clean up

```bash
rm -rf "$scratch" "$tools"
```

## Next steps

- [Embedding](embedding.md) covers every Spec field, including `ToolMode`.
- [Hosts](hosts.md) lists the exact file and key for each host.
- [Skills and hooks](skills-hooks.md) covers the skill roots and hook matrix.
- [CLI reference](cli.md) lists every command and flag.
- [Example server](example-server.md) documents `tiny-mcp` and its `mcpdev` proof.

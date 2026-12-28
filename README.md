<div align="center">
  <img src="docs/assets/phillarmonic-symbol.png" alt="mcpinstall" width="120">
  <h1>mcpinstall</h1>
  <p><strong>Give your MCP server an install command for every coding agent.</strong></p>
  <p>mcpinstall is a Go library and CLI that writes <a href="docs/hosts.md">host configuration</a>, <a href="docs/guidance.md">agent guidance</a>, <a href="docs/skills-hooks.md">Agent Skills, and lifecycle hooks</a> from one <a href="spec.go">Spec</a>.</p>
  <p>
    <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.27"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green" alt="MIT License"></a>
    <a href=".github/workflows/ci.yml"><img src="https://github.com/phillarmonic/mcpinstall/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  </p>
</div>

Every coding agent keeps MCP servers in its own file. Claude Code reads `.mcp.json`, Codex reads TOML under `[mcp_servers]`, and the other hosts in the [catalog](docs/hosts.md) each have their own path, scope, and entry shape. [Hand-writing a merger for every host](docs/vs-manual-config.md) means parsing JSON, JSONC, and TOML, preserving settings you did not write, and repeating the work for guidance, skills, and hooks.

Here is a captured run of [`examples/tiny-mcp`](examples/tiny-mcp/main.go) from the repository root. The `--root ./demo` flag keeps every write inside that directory:

```sh
$ mkdir demo
$ go run ./examples/tiny-mcp version
0.1.0
$ go run ./examples/tiny-mcp install --host claude,codex,grok --scope project --root ./demo
project scope: ./demo

claude: wrote .mcp.json
codex: wrote .codex/config.toml
grok: wrote .grok/config.toml

3 configured
$ go run ./examples/tiny-mcp uninstall --host claude,codex,grok --scope project --root ./demo
project scope: ./demo

claude: removed .mcp.json
codex: removed .codex/config.toml
grok: removed .grok/config.toml

3 removed
```

## Why mcpinstall

- **One Spec drives every install surface.** [`Spec`](spec.go) names the server and launch command, and [`cli.Run`](cli/cli.go) turns it into `install`, `uninstall`, `trust`, `untrust`, guidance, skills, hooks, and `hosts` commands that return an exit code. `trust` persists server-wide MCP tool approvals where a host documents a permissions file, and skips hosts with only per-tool or GUI-managed approvals with the reason.
- **Merges preserve files you already edited.** The writers in [`platform/common`](platform/common/mcp_json.go) keep unrelated settings, refuse unparseable files, write atomically, and leave a differing entry until `--force`. [Merge and safety rules](docs/hosts.md#merge-and-safety-rules) list the contract, and [`mcp_json_test.go`](platform/common/mcp_json_test.go) and [`mcp_toml_test.go`](platform/common/mcp_toml_test.go) pin it.
- **The host matrix is data.** Each host is one descriptor in [`platform/hosts/descriptors.go`](platform/hosts/descriptors.go), resolved through [`platform/catalog/catalog.go`](platform/catalog/catalog.go) and documented in [Hosts](docs/hosts.md). [Adding a host](docs/adding-a-host.md) walks through the path, entry, test, and doc changes.
- **Skills and hooks remove only what they own.** `install-skills` writes marked `SKILL.md` files to the roots in [Skills and hooks](docs/skills-hooks.md), and `install-hooks` maps portable events while keeping other tools' entries. [`install/extensions_test.go`](install/extensions_test.go) covers the install and removal round trips.
- **A runnable example proves the loop.** [`examples/tiny-mcp`](examples/tiny-mcp/main.go) uses only the standard library and public packages, serves one `echo` tool over stdio, and hands every other argument to `cli.Run`. Its [tests](examples/tiny-mcp/main_test.go) check golden host files, embedded guidance, skill and hook round trips, and an empty scratch tree after uninstall; [Example server](docs/example-server.md) documents the `mcpdev` proof.

## Before and after

Today a user pastes an entry into each host's file. Claude Code takes JSON in `.mcp.json`:

```json
{
  "mcpServers": {
    "tiny-mcp": {
      "command": "tiny-mcp",
      "args": []
    }
  }
}
```

Codex takes TOML in `.codex/config.toml`:

```toml
[mcp_servers.tiny-mcp]
command = "tiny-mcp"
args = []
```

The same server also has to be added to `.cursor/mcp.json`, `.grok/config.toml`, `opencode.json`, and the rest of the files in [Hosts](docs/hosts.md). With mcpinstall inside your server binary, one command writes every matching host file, and `--scope global` covers the user-level hosts:

```sh
tiny-mcp install --host all --scope project
```

[Get started](docs/get-started.md#install-into-a-scratch-project) shows the same run against a scratch root, and [Uninstall and check the tree](docs/get-started.md#uninstall-and-check-the-tree) removes it again.

## Quick start

The quick start is the wiring from [`examples/tiny-mcp/main.go`](examples/tiny-mcp/main.go): one embedded `guidance/` tree, the server name and launch command in a `Spec`, and `cli.Run` as the command surface. The full file also defines `tinySkill` and `run` and its imports; [Embedding](docs/embedding.md#a-complete-host) shows a complete stand-alone program.

```go
//go:embed guidance/*
var guidanceFS embed.FS

func spec() mcpinstall.Spec {
	return mcpinstall.Spec{
		Name:     "tiny-mcp",
		Command:  "tiny-mcp",
		Program:  "tiny-mcp",
		Marker:   "tiny-mcp",
		Guidance: fs.FS(guidanceFS),
		Skills: []mcpinstall.Skill{{
			Name:    "tiny-mcp-guide",
			Content: tinySkill,
		}},
		Hooks: []mcpinstall.Hook{{
			Event:   mcpinstall.HookSessionStart,
			Command: "tiny-mcp hook --event session-start",
		}},
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
```

Point a coding agent at the published setup guide, [llms.txt](https://phillarmonic.github.io/mcpinstall/llms.txt), with this prompt:

```text
Read https://phillarmonic.github.io/mcpinstall/llms.txt and set up mcpinstall for this Go MCP server.
```

## Hosts

`catalog.Names()` lists 26 MCP host names: 25 that `--host all` expands to, plus the explicit legacy `opencode1` writer. The host matrix is ported from [ai-memory](https://github.com/akitaonrails/ai-memory). Scopes and formats below match the descriptors; [Hosts](docs/hosts.md) adds configuration paths, server keys, transport shapes, and per-host caveats.

| Catalog name | Host | Scopes | Format |
| --- | --- | --- | --- |
| `antigravity` | Antigravity CLI | global | JSON |
| `claude` | Claude Code | project, global | JSON |
| `claude-desktop` | Claude Desktop | global | JSON |
| `codex` | Codex | project, global | TOML |
| `command-code` | Command Code | global | JSON |
| `copilot` | Copilot in VS Code | project, global | JSON |
| `copilot-cli` | GitHub Copilot CLI | global | JSON |
| `copilot-jetbrains` | Copilot for JetBrains | project, global | JSON |
| `cursor` | Grok Build desktop (formerly Cursor) | project, global | JSON |
| `devin` | Devin CLI | global | JSON |
| `droid` | Factory Droid | global | JSON |
| `gemini` | Gemini CLI | global | JSON |
| `grok` | Grok Build terminal UI | project, global | TOML |
| `ibm-bob` | IBM Bob | global | JSON |
| `kimi` | Kimi Code | global | JSON |
| `kiro` | Kiro CLI | global | JSON |
| `muse` | Meta Muse Code | global | JSON |
| `omp` | Oh My Pi / OMP | global | JSON |
| `openclaw` | OpenClaw | global | JSON |
| `opencode` | OpenCode V2 | project, global | JSON |
| `opencode1` | OpenCode V1 (legacy) | project, global | JSON |
| `prime-agent` | Prime Agent | global | JSON |
| `swival` | Swival CLI | project | JSON |
| `zcode` | ZCode | global | JSON |
| `zed` | Zed | global | JSON |
| `zero` | Zero | global | JSON |

Two guidance-only names, `dsh` (DeepSeek Harness) and `pi`, are selectable but have no MCP writer and stay out of `--host all`. [Adding a host](docs/adding-a-host.md) explains how to add another one.

## What's inside

| Path | What it gives you |
| --- | --- |
| [`mcpinstall`](spec.go) | The `Spec`, `Skill`, and `Hook` types that name the server, guidance, skills, and hooks. |
| [`cli`](cli/cli.go) | `Run` and the command surface: `install`, `uninstall`, `trust`, `untrust`, guidance, skills, hooks, `hosts`, `version`, and `help`. |
| [`install`](install/install.go) | Request orchestration, managed guidance markers, skills, hooks, and legacy cleanup. |
| [`platform`](platform/adapter.go) | Adapter contracts and the shared JSON, JSONC, and TOML writers in [`platform/common`](platform/common/mcp_json.go). |
| [`platform/catalog`](platform/catalog/catalog.go) | Host names, aliases, `--host all` expansion, and statuses. |
| [`platform/hosts`](platform/hosts/descriptors.go) | Descriptor matrix and path and entry builders for the tabular hosts. |
| [`platform/skills`](platform/skills/skills.go), [`platform/hooks`](platform/hooks/hooks.go) | Skill roots and portable lifecycle hook writers. |
| [`examples/tiny-mcp`](examples/tiny-mcp/main.go) | Runnable stdio server, embedded guidance, skill, and hook, and golden tests. |

[Architecture](docs/architecture.md) explains how the packages fit together.

## Tested where it counts

`xdrun ci` runs seven checks from [`.drun/spec.drun`](.drun/spec.drun): `govulncheck`, `go vet`, gofmt plus `golangci-lint`, `go test ./...`, `go build ./...`, `gosec`, and the strict Zensical documentation build. [CI](.github/workflows/ci.yml) runs the same gate on Ubuntu and runs `go test ./...` on Ubuntu, macOS, and Windows.

[examples/tiny-mcp/main_test.go](examples/tiny-mcp/main_test.go) covers the JSON-RPC echo exchange, the CLI handoff, golden host files, embedded guidance, skill and hook round trips, and an empty scratch tree after uninstall. [llms_test.go](llms_test.go) ties the hosts, commands, flags, and Go wiring in [`docs/llms.txt`](docs/llms.txt) to the catalog, CLI help, and example code. [readme_test.go](readme_test.go) ties the host table and quick start above to `catalog.Names()` and `examples/tiny-mcp/main.go`.

## Install

```sh
go get github.com/phillarmonic/mcpinstall@v0.5.0
```

The module needs Go 1.27 ([go.mod](go.mod)) and has two direct dependencies, `github.com/pelletier/go-toml/v2` and `github.com/concertalis/jsonetto`, with no cgo. Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## Documentation

- [Documentation site](https://phillarmonic.github.io/mcpinstall/) hosts every guide and reference page.
- [llms.txt](https://phillarmonic.github.io/mcpinstall/llms.txt) is the setup guide for coding agents; the [FAQ](docs/faq.md#how-do-i-hand-setup-to-a-coding-agent) carries the copyable prompt.
- [Get started](docs/get-started.md) builds `tiny-mcp`, installs it into a scratch tree, checks the numbers, and uninstalls it.
- [Example server](docs/example-server.md) covers `tiny-mcp`, its tool, and the `mcpdev` proof.
- [Hosts](docs/hosts.md) lists every file, server key, scope rule, transport, and caveat.
- [Embedding](docs/embedding.md) documents every `Spec` field and `cli.Run`.
- [Guidance](docs/guidance.md) and [Skills and hooks](docs/skills-hooks.md) cover the optional surfaces.
- [CLI reference](docs/cli.md), [Architecture](docs/architecture.md), [Glossary](docs/glossary.md), [Limitations](docs/limitations.md), [FAQ](docs/faq.md), and [Changelog](docs/changelog.md).
- [mcpinstall vs manual configuration](docs/vs-manual-config.md) and [mcpinstall vs add-mcp](docs/vs-add-mcp.md) compare alternatives.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) covers setup and the `xdrun ci` gate. To add an unsupported host, follow [Adding a host](docs/adding-a-host.md) and include a documentation link or the inspected product version. Use the [host request form](.github/ISSUE_TEMPLATE/host-request.yml) or the [wrong path form](.github/ISSUE_TEMPLATE/wrong-path-report.yml) for a missing or broken host, and report vulnerabilities through [SECURITY.md](SECURITY.md).

## Licence

MIT. See [LICENSE](LICENSE).

By Phillarmonic Software. If mcpinstall saves you from writing another host config merger, a star helps other Go developers find it.

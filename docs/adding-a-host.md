---
title: Adding a host
description: How to add an agent host to the mcpinstall catalog with evidence, tests, and a documentation row.
icon: lucide/server
---

# Adding a host

mcpinstall knows an agent host only when the catalog carries one descriptor that names its configuration path, server table, and entry shape. This guide walks through adding that descriptor from evidence to tests and docs. It covers MCP registration. Agent Skills and lifecycle hooks have their own tables under `platform/skills` and `platform/hooks`.

If no writer can represent the host because it has no fixed MCP configuration file, add a guidance-only descriptor instead, as `dsh` and `pi` do. Set `Capabilities.MCP` to `false` and explain the limitation in `Unsupported`.

## Evidence rule

A new host enters the catalog with evidence that the host reads or writes the configuration the descriptor claims. One of these is enough:

- a vendor documentation link that names the configuration file, scope, server key, format, and entry shape
- the exact product version you inspected and how you found the configuration, for example the output of `--version`, the About window, or the file the running app creates

Record the link or version in the pull request and in `docs/hosts.md`, under the per-host details when there is a caveat. Tests prove that the writer matches the descriptor; they cannot prove that the product reads the file. When the documentation and the installed product disagree, record both and follow the product you inspected.

If you have neither a link nor an installed product to inspect, open a host request with the issue form instead of adding a guess.

## Start from one descriptor

The `devin` descriptor in `platform/hosts/descriptors.go` is a compact global JSON host with a trust writer and a former location:

```go
{
    Host:        "devin",
    Label:       "Devin CLI MCP settings",
    TrustAction: trustDevin,
    Capabilities: platform.Capabilities{
        MCP: true, Format: "json", ServersKey: "mcpServers", Trust: true,
    },
    Scopes:     []platform.Scope{platform.ScopeGlobal},
    Path:       devinPath,
    FormerPath: devinFormerPath,
    Kind:       JSONTop,
    Key:        "mcpServers",
    Entry:      devinEntry,
},
```

- `Host` is the catalog id and must match the key `Adapters` uses.
- `Label` names the file in warnings and keeps secret values out of reports.
- `Capabilities` describes the format, server table key, MCP support, and optional `NativeTools`.
- `Scopes` lists the supported scopes. An empty list means both `project` and `global`.
- `Path` resolves the target file for a scope.
- `Kind` selects the shared writer: `JSONTop`, `JSONNested` (with a dotted `Key` such as `mcp.servers`), or `TOMLTop`. `Muse` and `OpenCodeV2` are existing special cases and a new host should use one of the three general writers unless a reviewer agrees it needs its own.
- `Key` is the map or table that holds servers.
- `Entry` builds the host-specific server entry from the shared `Options`.
- `FormerPath` is optional. It names a file an earlier release wrote this host's server into. Install moves a server found there into `Path`, and uninstall removes it from both files. Devin uses it for `~/.devin/config.json`. Only `JSONTop` descriptors without `LegacyKey` use it.

`Validate` is optional and rejects a name the host cannot load. `LegacyKey` migrates an old server key onto `Key` when present.

## Add the path

Add the path function in `platform/hosts/paths.go`. Most global hosts start with `globalPath`, which refuses project scope. Devin shares its directory logic with its trust file through a helper, so its path function reads:

```go
func devinConfigDir(target platform.Target) (string, error) {
	if target.Scope != platform.ScopeGlobal {
		return "", errGlobalOnly
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(appDataDir(target.Root), "devin"), nil
	}
	return filepath.Join(configHome(target.Root), "devin"), nil
}

func devinPath(target platform.Target) (string, error) {
	dir, err := devinConfigDir(target)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "mcp_config.json"), nil
}
```

Use `envPath` when the host has a relocation variable such as `HOST_HOME`, `configHome` when it follows `XDG_CONFIG_HOME`, and `target.Rel` for a project-scope file. A project-only host returns `errProjectOnly` for global scope. Follow the host's own precedence when `--root` and an environment variable both apply, and document which one wins in `docs/hosts.md`.

## Add the entry

When a host accepts the plain JSON shapes, reuse the shared helpers from `platform/hosts/entries.go` in the descriptor. `chooseStdioHTTP(plainStdio, plainHTTP)` handles a server with `command` and `args` for stdio and `url` and `headers` for HTTP, as Kimi Code and Kiro CLI do. Use `typedStdio` and `typedHTTP` when the host requires a `type` or `transport` field. Add a function to `entries.go` when the host needs fields such as a timeout, `enabled`, or a bearer variable, and pin those fields in a test.

## Register the host

Add the descriptor to the `descriptors` slice in `platform/hosts/descriptors.go`. Add a matching constant to `platform/catalog/catalog.go` beside the other catalog names so alias handling and tests can name it. `catalog.Adapters` already copies `hosts.All()`, and `catalog.Names` lists every supported descriptor in sorted order, so there is no second registration list to edit.

If the host is commonly known by another name, add a case to `normalize` in `platform/catalog/catalog.go` and a matching row in `TestResolveListNormalisesInput`.

## Tests to add

Tests live beside the matrix in `platform/hosts/hosts_test.go`. Add the new host to the relevant cases and keep every test on a scratch root.

- Add the expected path to `globalPathFor` or a project-scope test, then add the host to `TestGlobalHostsWriteTheirDocumentedFile` or the matching scope test so a real install writes the documented file.
- Add the stdio and HTTP server entries to `TestStdioEntriesMatchEachHostShape` and `TestHTTPEntriesMatchEachHostShape`, or add a focused test when the host has one transport or a special shape.
- Add a test for any special behavior such as a relocation variable in `TestEnvOverridesRelocateTheConfig`, a rejected entry, or a skipped transport.
- Add the catalog name to the `want` list in `TestNamesAreSorted` in `platform/catalog/catalog_test.go`. Add the alias case there when you added one.
- If the host changes a fixed fixture or count in `cli` tests or the docs, update that fixture too. `docs/llms.txt` is checked by `llms_test.go`, so every name you add to its host list must resolve in the catalog.

Run the focused packages while you work, then the full gate:

```bash
go test ./platform/hosts ./platform/catalog ./cli
xdrun ci
```

## Update the documentation

Add one row to the Catalog table in `docs/hosts.md` with the catalog name, product name, scopes, configuration file, server key, and format. Add a Transport table row when the entry shape is new. Use the per-host details section for a caveat and for the evidence link or inspected product version. Mention any new alias in the paragraph below the table.

Add the catalog name to the `Hosts for --host:` list in `docs/llms.txt` so agents reading that file see the host. Add a bullet to both `CHANGELOG.md` and `docs/changelog.md` when behavior or supported hosts change.

## Try it in a scratch tree

Build the example binary, install the new host into a scratch home, inspect the file, and remove it. Clear the relocation variables so nothing resolves a real user configuration.

```bash
scratch="$(mktemp -d)"
tools="$(mktemp -d)"
mkdir -p "$scratch/agent-home"
go build -o "$tools/tiny-mcp" ./examples/tiny-mcp
unset XDG_CONFIG_HOME APPDATA LOCALAPPDATA CLAUDE_CONFIG_DIR CODEX_HOME \
  GROK_HOME KIMI_CODE_HOME KIRO_HOME COPILOT_HOME \
  PRIME_AGENT_CODING_AGENT_DIR PI_CODING_AGENT_DIR OMP_PROFILE PI_PROFILE \
  PI_CONFIG_DIR
HOME="$scratch/agent-home" "$tools/tiny-mcp" install --host devin --scope global --root "$scratch/agent-home"
cat "$scratch/agent-home/.config/devin/mcp_config.json"
HOME="$scratch/agent-home" "$tools/tiny-mcp" uninstall --host devin --scope global --root "$scratch/agent-home"
find "$scratch" -type f
```

Replace `devin` and `.config/devin/mcp_config.json` with the host you added. The final `find` prints nothing when uninstall removed the managed file. For a project-scope host, pass a scratch project directory to `--root` and `--scope project` as well.

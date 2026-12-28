---
title: Development
description: Building, testing, and documenting mcpinstall, and consuming a local checkout.
icon: lucide/hammer
---

# Development

The module is plain Go with two runtime dependencies. The documentation site
is a small uv project at the repository root with its content under `docs/`.

## Layout

```text
mcpinstall/
  spec.go            the Spec type
  cli/               the command surface
  install/           request orchestration, guidance, legacy cleanup
  platform/          the adapter contract and shared writers
  platform/<host>/   one adapter per host
  .drun/spec.drun    local tasks and release automation
  .github/workflows/ CI, Pages, and release workflows
  scripts/           helpers invoked by local tasks
  zensical.toml      the site configuration
  pyproject.toml     the documentation tool dependencies
  docs/              the documentation pages and assets
```

## Build and test

The same checks are available through direct Go commands or `xdrun`:

```bash
go build ./...
go test ./...
go vet ./...
xdrun ci
```

The module targets Go 1.27. Its two runtime dependencies are
`github.com/pelletier/go-toml/v2`, used by the Codex TOML writer, and
`github.com/concertalis/jsonetto`, used to keep key order when a JSON host
configuration is rewritten.

## Tasks

`.drun/spec.drun` is the source of truth for local automation. Install tools
with [`phillarmonic/setup-drun`](https://github.com/phillarmonic/setup-drun) in
CI, or run `xdrun --list` to see the task catalog.

| Task | What it does |
| --- | --- |
| `xdrun default` | Prints the available task names. |
| `xdrun format` | Formats Go source files with `gofmt -w .`. |
| `xdrun vet` | Runs `go vet ./...`. |
| `xdrun test` | Runs the Go test suite with `go test ./...`. |
| `xdrun lint` | Fails when `gofmt -l .` reports unformatted files, then runs `golangci-lint run ./...`. |
| `xdrun sec` | Runs `gosec -severity high -confidence medium ./...` over the source. |
| `xdrun vuln` | Runs `govulncheck ./...` against known dependency vulnerabilities. |
| `xdrun build` | Builds every package in the module with `go build ./...`. |
| `xdrun docs` | Serves the documentation site with live reload. It stays attached to the terminal. |
| `xdrun docs:build` | Builds the documentation site strictly into `site/` with `uv run zensical build --clean --strict`. |
| `xdrun graph` | Refreshes the project knowledge graph with `graphify update .`; requires `graphify`. |
| `xdrun ci` | Runs the full local gate in CI mode: `vuln`, `vet`, `lint`, `test`, `build`, `sec`, and `docs:build`. |
| `xdrun prepare-release version=X.Y.Z` | Refuses a version that is not newer than the latest `mcpinstall` release, confirms the choice, runs `ci`, promotes the `Unreleased` changelog section to the new version, and updates the project version in `.drun/spec.drun`, `pyproject.toml`, and `uv.lock`. It never commits, tags, or pushes; review and publish by hand. |
| `xdrun release-notes version=X.Y.Z` | Writes `build/release-notes.md` from the promoted `CHANGELOG.md` section, with a compare link to the previous release. |

`xdrun prepare-release` reads the latest release through the `mcpinstall`
SCM alias, which points at `phillarmonic/mcpinstall` on GitHub, and runs the
whole `ci` gate before changing files. A release still needs a human commit,
tag, and push.

## CI, Pages and releases

Three GitHub Actions workflows live under `.github/workflows/`:

- `ci.yml` runs on pull requests and pushes to `master`. The `verify` job
  installs pinned `golangci-lint`, `gosec`, and `govulncheck`, then runs
  `xdrun ci`. The `tests` job runs `go test ./...` on Ubuntu, macOS, and
  Windows because host configuration paths differ per platform. The `pick-macos`
  job sends the macOS tests to the organization's self-hosted Mac when it is
  online and idle, and to `macos-latest` otherwise. It reads the runner status
  with the `RUNNER_STATUS_TOKEN` organization secret; without that secret, as in
  a pull request from a fork, it picks `macos-latest`.
- `docs.yml` syncs the locked documentation project, builds the site with
  `uv run zensical build --clean --strict`, and deploys `site/` to GitHub
  Pages. It runs on pushes to `master` that touch documentation inputs, and on
  manual dispatch from `master`. Its permissions are limited to
  `contents: read`, `pages: write`, and `id-token: write`.
- `release.yml` runs only for `v*.*.*` version tags. It runs `xdrun ci`,
  writes the release body with `scripts/release_notes.py`, the script behind
  `xdrun release-notes`, and creates the GitHub release from
  `build/release-notes.md`.

Enable GitHub Pages for the repository with **Settings > Pages > Build and
deployment > Source** set to **GitHub Actions** before the first docs workflow
run. Do not use a publishing branch; the workflow uploads the built `site/`
artifact and deploys it with the Pages actions.

To publish a release, run `xdrun prepare-release version=X.Y.Z`, review and
commit the promoted changelog and version files, then tag that commit with
`vX.Y.Z` and push the tag. The tag runs the release workflow.

## Documentation

The site is a Zensical project rooted at the repository root, with content in
`docs/`. Serve it with live reload or build it strictly from the repository
root:

```bash
uv sync
uv run zensical serve
uv run zensical build --clean --strict
```

Code blocks are highlighted by a bundled Shiki module in
`docs/javascripts` with the matching stylesheet in `docs/stylesheets`. The
glossary is `docs/glossary.md`, enabled by the `zensical_glossary` extension in
`zensical.toml`.

Mermaid fences use Zensical's `mermaid` custom fence. `docs/assets/components/mermaid-panzoom` supplies the fullscreen pan and zoom viewer, with its stylesheet and module script wired in `zensical.toml`. Zensical 0.0.68 renders Mermaid inside a closed shadow root, so `index.js` wraps each diagram in a positioning frame and places the Fullscreen button beside the host. The viewer imports `mermaid@11` from jsDelivr for the enlarged copy and falls back to the live diagram host when the import or source fetch is unavailable.

The machine surface is a hand-written `docs/llms.txt` copied byte-for-byte to `site/llms.txt`, `docs/robots.txt` allowing the named crawlers and pointing at the sitemap, and `overrides/main.html` adding `SoftwareApplication` JSON-LD to every page. The built-in `llmstxt` plugin is deliberately off: a scratch build with it enabled generated page Markdown twins and `llms-full.txt`, but it also generated `site/llms.txt` from its sections and replaced the hand-written file. `llms_test.go` checks every host, command, and flag named in `docs/llms.txt` against the catalog, CLI help, and `examples/tiny-mcp`, and checks the Go wiring snippet against `examples/tiny-mcp/main.go`. `readme_test.go` checks the README host table and stated counts against `catalog.Names()` and `--host all`, and matches its quick start declarations to `examples/tiny-mcp/main.go`.

## Consuming a local checkout

A consumer can point at a local checkout with a `replace` directive:

```text
replace github.com/phillarmonic/mcpinstall => ../phillarmonic/mcpinstall
```

Keep that directive in the consuming project, not in this module.

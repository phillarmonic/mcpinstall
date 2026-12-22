# Contributing

mcpinstall welcomes fixes to the host matrix, the shared writers, the CLI, and the documentation.

## Setup

The module needs Go 1.26 or newer. The documentation site and the local gate use `uv` and `xdrun`, and `xdrun ci` expects `golangci-lint`, `gosec`, and `govulncheck` on `PATH`. CI pins golangci-lint v2.15.0, gosec v2.30.0, and govulncheck v1.9.0.

Clone the repository and sync the documentation environment:

```bash
git clone https://github.com/phillarmonic/mcpinstall.git
cd mcpinstall
uv sync
go mod download
```

## Run the checks

Run the same gate CI runs before opening a pull request:

```bash
xdrun ci
```

It runs dependency vulnerability checks, `go vet`, formatting and lint, unit tests, `go build ./...`, source security checks, and the strict Zensical documentation build. `go test ./...` is enough for a quick pass while you work, and `uv run zensical build --clean --strict` checks the docs alone. See [Development](docs/development.md) for the task list and the documentation layout.

Tests and manual checks must never read or write a real host configuration. Use a scratch root and clear the host relocation variables named in [Get started](docs/get-started.md) before resolving any user-level path.

## Change guidance

- Keep host knowledge in its adapter or descriptor, and keep orchestration in `install`. `AGENTS.md` lists package ownership.
- Update the documentation and both changelogs when behavior, CLI flags, supported hosts, or the development workflow change.
- Adding an unsupported agent host starts with [Adding a host](docs/adding-a-host.md). If you cannot add it yourself, open the host request form and include a documentation link or the product version you inspected.
- Report a wrong host path with the issue form. Include the product version, operating system, and a documentation link when one exists.
- Never paste API keys, bearer tokens, cookies, or other credentials into an issue, pull request, or test fixture.

Do not report vulnerabilities in a public issue. Follow [SECURITY.md](SECURITY.md) instead.

package cli

import (
	"io"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
)

// runHelp handles the help command and top-level help flags.
func runHelp(spec mcpinstall.Spec, w io.Writer) int {
	printUsage(spec, w)
	return 0
}

// printUsage writes the top-level help.
func printUsage(spec mcpinstall.Spec, w io.Writer) {
	printf(w, `%[1]s: install the %[2]s MCP server, skills and hooks.

usage:
  %[1]s install              [flags]      register %[3]s with a host
  %[1]s uninstall            [flags]      remove %[3]s from a host
  %[1]s trust                [flags]      persist server-wide MCP tool approvals
  %[1]s untrust              [flags]      remove persisted MCP tool approvals
  %[1]s uninstall-legacy     [flags]      remove a previous server id and guidance
  %[1]s install-guidance     [flags]      install project agent guidance
  %[1]s uninstall-guidance   [flags]      remove project agent guidance
  %[1]s global-guidance install [flags]   install user-level agent guidance
  %[1]s global-guidance uninstall [flags] remove user-level agent guidance
  %[1]s install-skills       [flags]      install the Spec's Agent Skills
  %[1]s uninstall-skills     [flags]      remove the Spec's Agent Skills
  %[1]s install-hooks        [flags]      install the Spec's lifecycle hooks
  %[1]s uninstall-hooks      [flags]      remove the Spec's lifecycle hooks
  %[1]s hosts                             list supported MCP hosts
  %[1]s version                           print the version

flags for install and uninstall:
  --host     comma-separated hosts, or all (supported: %[4]s)
  --scope    project (default) or global
  --root     directory the scope resolves against
  --command      executable hosts should launch (default "%[3]s")
  --transport    stdio or http (default: http when --url is set)
  --url          remote MCP endpoint for http transport
  --header       http header as name=value (repeatable)
  --token-env-var environment variable holding the bearer token
  --tool-mode    code-mode (default) or native; native exposes each tool on
                 the provider's tool list where the host supports it
  --force    overwrite an existing managed entry
  --dry-run  report pending changes without writing
  --format   text (default) or json

flags for trust and untrust:
  --host     comma-separated hosts, or all
  --scope    project (default) or global
  --root     directory the scope resolves against
  --dry-run  report pending changes without writing
  --format   text (default) or json

flags for install-guidance, uninstall-guidance, and global-guidance:
  --root     project root, or home directory for global-guidance
  --harness  %[5]s
  --force    overwrite existing guidance files
  --dry-run  report pending changes without writing

flags for install-skills and uninstall-skills:
  --agent    comma-separated skills hosts: claude, agents, cursor, devin,
             grok, copilot-cli, hermes, both, all (required)
  --scope    project (default) or global
  --root     directory the scope resolves against
  --force    replace a same-named skill that is not managed
  --dry-run  report pending changes without writing
  --format   text (default) or json

flags for install-hooks and uninstall-hooks:
  --agent    comma-separated hooks hosts, or all (required)
  --scope    global (default) or project (Claude Code only)
  --root     directory the scope resolves against
  --dry-run  report pending changes without writing
  --format   text (default) or json
`,
		program(spec), spec.Name, spec.Command, strings.Join(catalog.Selectors(), ", "), guidanceHarnessHelp(spec))
}

// guidanceHarnessHelp lists the harness stems embedded by the spec followed by
// the all meta name, so usage text follows the guidance tree automatically.
func guidanceHarnessHelp(spec mcpinstall.Spec) string {
	harnesses := append(install.GuidanceHarnesses(spec), "all")
	return "comma-separated agent harnesses: " + strings.Join(harnesses, ", ") + " (default: all)"
}

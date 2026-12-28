// Package cli implements the command-line surface for distributing MCP
// configuration. A host calls Run with its Spec; the command set is identical
// for every caller, so each project does not reimplement installation.
package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
)

// Run executes a CLI invocation for spec and returns the process exit code.
// Unknown subcommands and invalid flags are usage errors rather than failures.
func Run(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(spec, stderr)
		return 2
	}

	switch args[0] {
	case CommandInstall:
		return runInstall(spec, args[1:], stdout, stderr)
	case CommandUninstall:
		return runUninstall(spec, args[1:], stdout, stderr)
	case CommandTrust:
		return runTrust(spec, args[1:], stdout, stderr, false)
	case CommandUntrust:
		return runTrust(spec, args[1:], stdout, stderr, true)
	case CommandUninstallLegacy:
		return runUninstallLegacy(spec, args[1:], stdout, stderr)
	case CommandInstallGuidance:
		return runInstallGuidance(spec, args[1:], stdout, stderr)
	case CommandUninstallGuidance:
		return runUninstallGuidance(spec, args[1:], stdout, stderr)
	case CommandGlobalGuidance:
		return runGlobalGuidance(spec, args[1:], stdout, stderr)
	case CommandInstallSkills:
		return runInstallSkills(spec, args[1:], stdout, stderr)
	case CommandUninstallSkills:
		return runUninstallSkills(spec, args[1:], stdout, stderr)
	case CommandInstallHooks:
		return runInstallHooks(spec, args[1:], stdout, stderr)
	case CommandUninstallHooks:
		return runUninstallHooks(spec, args[1:], stdout, stderr)
	case CommandHosts:
		return runHosts(stdout)
	case CommandVersion:
		return runVersion(stdout)
	case CommandHelp, "-h", "--help":
		return runHelp(spec, stdout)
	default:
		printf(stderr, "unknown command %q\n\n", args[0])
		printUsage(spec, stderr)
		return 2
	}
}

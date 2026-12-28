package cli

import (
	"fmt"
	"io"

	"github.com/phillarmonic/mcpinstall"
)

// Subcommand names.
const (
	CommandInstall           = "install"
	CommandUninstall         = "uninstall"
	CommandTrust             = "trust"
	CommandUntrust           = "untrust"
	CommandUninstallLegacy   = "uninstall-legacy"
	CommandInstallGuidance   = "install-guidance"
	CommandUninstallGuidance = "uninstall-guidance"
	CommandGlobalGuidance    = "global-guidance"
	CommandInstallSkills     = "install-skills"
	CommandUninstallSkills   = "uninstall-skills"
	CommandInstallHooks      = "install-hooks"
	CommandUninstallHooks    = "uninstall-hooks"
	CommandHosts             = "hosts"
	CommandVersion           = "version"
	CommandHelp              = "help"
)

// Version is the CLI version reported by the version subcommand. A caller sets
// it from its own build so the binary has one place to declare it.
var Version = "dev"

// program returns the CLI name used in usage text.
func program(spec mcpinstall.Spec) string {
	if spec.Program != "" {
		return spec.Program
	}
	return "mcpinstall"
}

// printf writes formatted output and discards the error. A CLI cannot recover
// from a broken stdout or stderr, and the exit code already reports the
// outcome, so threading these errors through every call site would add noise
// without changing behaviour.
func printf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}

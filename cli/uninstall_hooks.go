package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
)

// runUninstallHooks handles the uninstall-hooks command.
func runUninstallHooks(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	return runApplyHooks(spec, args, stdout, stderr, true)
}

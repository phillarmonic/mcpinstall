package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
)

// runInstallHooks handles the install-hooks command.
func runInstallHooks(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	return runApplyHooks(spec, args, stdout, stderr, false)
}

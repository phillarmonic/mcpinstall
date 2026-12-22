package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
)

// runUninstall handles the uninstall command.
func runUninstall(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	return runApply(spec, args, stdout, stderr, true)
}

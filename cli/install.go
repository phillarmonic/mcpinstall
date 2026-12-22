package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
)

// runInstall handles the install command.
func runInstall(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	return runApply(spec, args, stdout, stderr, false)
}

package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
)

// runUninstallGuidance handles the uninstall-guidance command.
func runUninstallGuidance(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	return runApplyGuidance(spec, args, stdout, stderr, install.GuidanceRequest{Removing: true})
}

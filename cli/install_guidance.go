package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
)

// runInstallGuidance handles the install-guidance command.
func runInstallGuidance(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	return runApplyGuidance(spec, args, stdout, stderr, install.GuidanceRequest{})
}

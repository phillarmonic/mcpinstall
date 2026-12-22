package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
)

// runUninstallSkills handles the uninstall-skills command.
func runUninstallSkills(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	return runApplySkills(spec, args, stdout, stderr, true)
}

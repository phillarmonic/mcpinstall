package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
)

// runInstallSkills handles the install-skills command.
func runInstallSkills(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	return runApplySkills(spec, args, stdout, stderr, false)
}

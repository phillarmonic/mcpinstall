package cli

import (
	"io"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
)

// runGlobalGuidance handles the global-guidance command.
func runGlobalGuidance(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printGlobalGuidanceUsage(spec, stderr)
		return 2
	}
	req := install.GuidanceRequest{Global: true}
	switch args[0] {
	case CommandInstall:
		return runApplyGuidance(spec, args[1:], stdout, stderr, req)
	case CommandUninstall:
		req.Removing = true
		return runApplyGuidance(spec, args[1:], stdout, stderr, req)
	case CommandHelp, "-h", "--help":
		printGlobalGuidanceUsage(spec, stdout)
		return 0
	default:
		printf(stderr, "unknown command %q\n\n", args[0])
		printGlobalGuidanceUsage(spec, stderr)
		return 2
	}
}

func printGlobalGuidanceUsage(spec mcpinstall.Spec, w io.Writer) {
	printf(w, `usage: %[1]s global-guidance <install|uninstall> [flags]

Write user-level agent instructions under the home directory so a working
tree does not need project guidance files.

flags:
  --root     directory to treat as home (default: the user home directory)
  --harness  %[2]s
  --force    overwrite existing guidance files
  --dry-run  report pending changes without writing
`, program(spec), guidanceHarnessHelp(spec))
}

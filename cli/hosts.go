package cli

import (
	"io"
	"slices"

	"github.com/phillarmonic/mcpinstall/platform/catalog"
)

// runHosts lists the supported hosts and how each stores its configuration.
func runHosts(w io.Writer) int {
	statuses := catalog.Statuses()
	names := make([]string, 0, len(statuses))
	for name := range statuses {
		names = append(names, name)
	}
	slices.Sort(names)

	// Size the column to the longest name so the listing stays aligned as hosts
	// are added, rather than drifting into a hand-maintained width.
	width := len(catalog.All)
	for _, name := range names {
		width = max(width, len(name))
	}

	for _, name := range names {
		status := statuses[name]
		if !status.Supported {
			printf(w, "%-*s guidance only\n", width, name)
			continue
		}
		nativeTools := ""
		if status.Capabilities.NativeTools {
			nativeTools = "  native-tools"
		}
		printf(w, "%-*s %s  key=%s%s\n", width, name, status.Capabilities.Format, status.Capabilities.ServersKey, nativeTools)
	}
	printf(w, "%-*s %s\n", width, catalog.All, "every supported MCP host listed above, except "+catalog.OpenCode1)
	return 0
}

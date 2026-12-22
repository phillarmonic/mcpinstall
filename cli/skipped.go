package cli

import (
	"io"
	"strings"
)

// writeSkipped prints one line per skip reason, without the "already current"
// line a host with nothing written would otherwise get.
func writeSkipped(w io.Writer, label string, warnings []string) {
	if len(warnings) == 0 {
		printf(w, "%s: skipped\n", label)
		return
	}
	for _, warning := range warnings {
		printf(w, "%s: skipped: %s\n", label, strings.TrimPrefix(warning, "skipped: "))
	}
}

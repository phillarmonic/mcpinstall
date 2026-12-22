package cli

import "io"

// runVersion handles the version command.
func runVersion(w io.Writer) int {
	printf(w, "%s\n", Version)
	return 0
}

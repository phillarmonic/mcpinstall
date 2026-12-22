package cli

import (
	"strings"
	"testing"
)

func TestVersionReportsVersion(t *testing.T) {
	if code, stdout, _ := run(t, "version"); code != 0 || !strings.Contains(stdout, Version) {
		t.Fatalf("version: code=%d stdout=%q", code, stdout)
	}
}

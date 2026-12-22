package cli

import (
	"strings"
	"testing"
)

func TestHelpPrintsUsage(t *testing.T) {
	if code, stdout, _ := run(t, "help"); code != 0 || !strings.Contains(stdout, "usage:") {
		t.Fatalf("help: code=%d stdout=%q", code, stdout)
	}
	if code, stdout, _ := run(t, "help"); code != 0 || !strings.Contains(stdout, "global-guidance") {
		t.Fatalf("help missing global-guidance: code=%d stdout=%q", code, stdout)
	}
}

func TestHelpListsEveryEmbeddedGuidanceHarness(t *testing.T) {
	want := []string{"claude", "codex", "copilot", "copilot-jetbrains", "cursor", "opencode", "all"}
	for _, args := range [][]string{{"help"}, {"global-guidance", "--help"}} {
		code, stdout, stderr := run(t, args...)
		if code != 0 {
			t.Fatalf("%v: exit code = %d, stderr = %q", args, code, stderr)
		}
		for _, harness := range want {
			if !strings.Contains(stdout, harness) {
				t.Fatalf("%v help does not mention %q: %q", args, harness, stdout)
			}
		}
	}
}

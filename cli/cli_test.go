package cli

import (
	"strings"
	"testing"
)

func TestNoArgumentsIsAUsageError(t *testing.T) {
	// Bare invocation is handled by main as the stdio server, so the CLI must
	// never treat an empty argument list as "serve".
	code, _, stderr := run(t)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "usage:") {
		t.Fatalf("stderr has no usage text: %q", stderr)
	}
}

func TestUnknownCommandIsAUsageError(t *testing.T) {
	code, _, stderr := run(t, "frobnicate")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Fatalf("stderr = %q", stderr)
	}
}

package cli

import (
	"strings"
	"testing"
)

func TestHostsListsEveryAdapter(t *testing.T) {
	code, stdout, stderr := run(t, "hosts")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	for _, name := range []string{
		"claude", "codex", "copilot", "copilot-jetbrains", "cursor", "opencode",
		"opencode1", "gemini", "openclaw", "grok", "muse", "prime-agent",
	} {
		if !strings.Contains(stdout, name) {
			t.Fatalf("stdout is missing %q: %q", name, stdout)
		}
	}
	for _, name := range []string{"dsh", "pi"} {
		found := false
		for line := range strings.SplitSeq(stdout, "\n") {
			if strings.HasPrefix(line, name) && strings.Contains(line, "guidance only") {
				found = true
			}
		}
		if !found {
			t.Fatalf("stdout does not mark %s as guidance only: %q", name, stdout)
		}
	}
	// The opencode row must report the V2 nested server key, and the explicit
	// V1 row must report its own direct key.
	var opencodeRow, opencode1Row string
	for line := range strings.SplitSeq(stdout, "\n") {
		if strings.HasPrefix(line, "opencode ") {
			opencodeRow = line
		}
		if strings.HasPrefix(line, "opencode1 ") {
			opencode1Row = line
		}
	}
	if !strings.Contains(opencodeRow, "key=mcp.servers") {
		t.Fatalf("opencode row does not report its V2 server key: %q", stdout)
	}
	if !strings.Contains(opencode1Row, "key=mcp") {
		t.Fatalf("opencode1 row does not report its V1 server key: %q", stdout)
	}
	if !strings.Contains(stdout, "mcp_servers") {
		t.Fatalf("stdout does not report the codex server key: %q", stdout)
	}
	// The longest name must still be followed by its own columns, which is what
	// a fixed-width column would stop doing.
	if !strings.Contains(stdout, "copilot-jetbrains json") {
		t.Fatalf("the host column is misaligned: %q", stdout)
	}
	if !strings.Contains(stdout, "every supported MCP host listed above, except opencode1") {
		t.Fatalf("stdout does not explain the all selector: %q", stdout)
	}
}

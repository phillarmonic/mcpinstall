package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrustRequiresHost(t *testing.T) {
	code, _, stderr := run(t, "trust")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "--host") {
		t.Fatalf("stderr does not mention --host: %q", stderr)
	}
}

func TestTrustAndUntrustRoundTrip(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "claude", "--root", root)
	if code != 0 {
		t.Fatalf("install: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = run(t, "trust", "--host", "claude", "--root", root)
	if code != 0 {
		t.Fatalf("trust: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "trusted "+filepath.Join(".claude", "settings.local.json")) {
		t.Fatalf("trust stdout = %q", stdout)
	}

	code, stdout, stderr = run(t, "trust", "--host", "claude", "--root", root)
	if code != 0 {
		t.Fatalf("second trust: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "claude: already trusted") {
		t.Fatalf("second trust stdout = %q", stdout)
	}

	code, stdout, stderr = run(t, "trust", "--host", "claude", "--root", root, "--format", "json")
	if code != 0 {
		t.Fatalf("json trust: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	var payload struct {
		Action  string `json:"action"`
		Results []struct {
			Host string `json:"host"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("parse JSON: %v\n%s", err, stdout)
	}
	if payload.Action != "trust" || len(payload.Results) != 1 || payload.Results[0].Host != "claude" {
		t.Fatalf("payload = %+v", payload)
	}

	code, stdout, stderr = run(t, "untrust", "--host", "claude", "--root", root)
	if code != 0 {
		t.Fatalf("untrust: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "untrusted "+filepath.Join(".claude", "settings.local.json")) {
		t.Fatalf("untrust stdout = %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude", "settings.local.json")); !os.IsNotExist(err) {
		t.Fatalf("settings file should be removed after untrust: %v", err)
	}
}

func TestTrustDoesNotClaimAPreservedFileIsAlreadyTrusted(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "opencode.json"), []byte(`{"permission":"ask"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for command, claim := range map[string]string{"trust": "already trusted", "untrust": "not trusted"} {
		code, stdout, stderr := run(t, command, "--host", "opencode1", "--root", root)
		if code != 0 {
			t.Fatalf("%s: code=%d stderr=%q", command, code, stderr)
		}
		if strings.Contains(stdout, claim) || !strings.Contains(stdout, "opencode1: skipped: preserved existing") || !strings.Contains(stdout, "1 skipped") {
			t.Fatalf("%s stdout = %q", command, stdout)
		}
	}
}

func TestTrustHelpListsCommands(t *testing.T) {
	code, stdout, stderr := run(t, "help")
	if code != 0 {
		t.Fatalf("help: code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"trust", "untrust"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("help does not mention %q: %q", want, stdout)
		}
	}
}

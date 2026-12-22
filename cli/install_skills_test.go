package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallSkillsRequiresAgent(t *testing.T) {
	code, _, stderr := runSpec(t, extensionCLISpec(), "install-skills")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "--agent") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestInstallSkillsWritesAndRemoves(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	spec := extensionCLISpec()

	code, stdout, stderr := runSpec(t, spec, "install-skills", "--agent", "claude,agents", "--scope", "project", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	for _, want := range []string{filepath.Join(".claude", "skills", "demo", "SKILL.md"), filepath.Join(".agents", "skills", "demo", "SKILL.md")} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout does not mention %s:\n%s", want, stdout)
		}
	}

	code, stdout, stderr = runSpec(t, spec, "uninstall-skills", "--agent", "claude,agents", "--scope", "project", "--root", root)
	if code != 0 {
		t.Fatalf("uninstall exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "removed") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestInstallSkillsJSON(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := runSpec(t, extensionCLISpec(), "install-skills", "--agent", "claude", "--root", root, "--format", "json")
	if code != 0 {
		t.Fatalf("exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	var payload struct {
		Action  string `json:"action"`
		Results []struct {
			Agent string   `json:"agent"`
			Paths []string `json:"paths"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("parse JSON: %v\n%s", err, stdout)
	}
	if payload.Action != "install-skills" || len(payload.Results) != 1 {
		t.Fatalf("payload = %+v", payload)
	}
	if payload.Results[0].Agent != "claude" || len(payload.Results[0].Paths) != 1 {
		t.Fatalf("result = %+v", payload.Results[0])
	}
}

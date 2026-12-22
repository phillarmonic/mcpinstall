package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallHooksRequiresAgent(t *testing.T) {
	code, _, stderr := runSpec(t, extensionCLISpec(), "install-hooks")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "--agent") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestInstallHooksJSONReportsScopedSkip(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := runSpec(t, extensionCLISpec(), "install-hooks", "--agent", "claude,codex", "--scope", "project", "--root", root, "--format", "json")
	if code != 0 {
		t.Fatalf("exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	var payload struct {
		Results []struct {
			Host     string   `json:"host"`
			Paths    []string `json:"paths"`
			Warnings []string `json:"warnings"`
			Skipped  bool     `json:"skipped"`
		} `json:"results"`
		Summary struct {
			Skipped int `json:"skipped"`
		} `json:"summary"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("parse JSON: %v\n%s", err, stdout)
	}
	if len(payload.Results) != 2 {
		t.Fatalf("results = %+v", payload.Results)
	}
	if payload.Results[0].Host != "claude" || len(payload.Results[0].Paths) != 1 {
		t.Fatalf("claude result = %+v", payload.Results[0])
	}
	if payload.Results[1].Host != "codex" || !payload.Results[1].Skipped || len(payload.Results[1].Warnings) != 1 {
		t.Fatalf("codex result = %+v", payload.Results[1])
	}
	if payload.Summary.Skipped != 1 {
		t.Fatalf("summary = %+v, want one skipped host", payload.Summary)
	}
}

func TestInstallHooksWithRelativeRootPrintsRelativePaths(t *testing.T) {
	clearCLIEnv(t)
	// Windows cannot make a path relative across drives, and the checkout and the
	// temporary directory can be on different ones.
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if mkdirErr := os.Mkdir(filepath.Join(root, ".git"), 0o750); mkdirErr != nil {
		t.Fatal(mkdirErr)
	}
	relRoot, err := filepath.Rel(cwd, root)
	if err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runSpec(t, extensionCLISpec(), "install-hooks", "--agent", "claude", "--scope", "project", "--root", relRoot)
	if code != 0 {
		t.Fatalf("exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	want := "claude: wrote " + filepath.Join(".claude", "settings.local.json")
	if !strings.Contains(stdout, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if strings.Contains(stdout, filepath.Join(root, ".claude", "settings.local.json")) {
		t.Fatalf("stdout printed an absolute path inside the root: %q", stdout)
	}
}

func TestInstallHooksGlobalWrites(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := runSpec(t, extensionCLISpec(), "install-hooks", "--agent", "claude,cursor", "--scope", "global", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	for _, want := range []string{filepath.Join(".claude", "settings.json"), filepath.Join(".cursor", "hooks.json")} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout does not mention %s:\n%s", want, stdout)
		}
	}
}

func TestInstallHooksRejectsUnsupportedHost(t *testing.T) {
	code, _, stderr := runSpec(t, extensionCLISpec(), "install-hooks", "--agent", "opencode", "--root", t.TempDir())
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "TypeScript") {
		t.Fatalf("stderr = %q", stderr)
	}
}

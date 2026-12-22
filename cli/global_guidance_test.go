package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGlobalGuidanceRequiresSubcommand(t *testing.T) {
	code, _, stderr := run(t, "global-guidance")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "install|uninstall") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestGlobalGuidanceRejectsUnknownSubcommand(t *testing.T) {
	code, _, stderr := run(t, "global-guidance", "frobnicate")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestGlobalGuidanceInstallsCursorRuleUnderRoot(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "global-guidance", "install", "--harness", "cursor", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	rel := filepath.Join(".cursor", "rules", "test.mdc")
	if !strings.Contains(stdout, "cursor: wrote "+rel) {
		t.Fatalf("stdout = %q", stdout)
	}
	body, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "alwaysApply: true") {
		t.Fatalf("missing alwaysApply: %s", body)
	}

	code, stdout, stderr = run(t, "global-guidance", "uninstall", "--harness", "cursor", "--root", root)
	if code != 0 {
		t.Fatalf("uninstall exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "cursor: removed "+rel) {
		t.Fatalf("stdout = %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(root, rel)); !os.IsNotExist(err) {
		t.Fatal("global cursor rule survived uninstall")
	}
}

func TestGlobalGuidanceDryRunReportsWithoutWriting(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "global-guidance", "install", "--harness", "copilot", "--dry-run", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "would write") {
		t.Fatalf("stdout = %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".copilot", "copilot-instructions.md")); !os.IsNotExist(err) {
		t.Fatal("dry run wrote a guidance file")
	}
}

func TestGlobalGuidanceInstallsCodexAgentsFile(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "global-guidance", "install", "--harness", "openai", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	rel := filepath.Join(".codex", "AGENTS.md")
	if !strings.Contains(stdout, "codex: wrote "+rel) {
		t.Fatalf("stdout = %q", stdout)
	}
}

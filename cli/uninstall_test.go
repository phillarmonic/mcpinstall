package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUninstallWithNothingInstalledReportsNotInstalled(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "uninstall", "--host", "claude", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "claude: not installed") {
		t.Fatalf("stdout = %q", stdout)
	}
	if !strings.Contains(stdout, "0 removed, 1 not installed") {
		t.Fatalf("summary = %q", stdout)
	}
	// "already current" asserts the managed entry is present and up to date,
	// which is the opposite of what an uninstall found here.
	if strings.Contains(stdout, "already current") {
		t.Fatalf("uninstall reused install wording: %q", stdout)
	}
}

func TestUninstallRemovesConfiguration(t *testing.T) {
	root := t.TempDir()

	if code, _, stderr := run(t, "install", "--host", "claude", "--root", root); code != 0 {
		t.Fatalf("install exit code = %d, stderr = %q", code, stderr)
	}
	code, stdout, stderr := run(t, "uninstall", "--host", "claude", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "claude: removed .mcp.json") {
		t.Fatalf("stdout = %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatal("configuration file survived uninstall")
	}
}

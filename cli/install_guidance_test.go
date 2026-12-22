package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/phillarmonic/mcpinstall"
)

func guidanceSpecWith(bodies map[string]string) mcpinstall.Spec {
	spec := testSpec
	files := fstest.MapFS{}
	for harnessName, body := range bodies {
		files["guidance/"+harnessName+".md"] = &fstest.MapFile{Data: []byte(body)}
	}
	spec.Guidance = files
	return spec
}

func TestInstallGuidanceWritesCodexAgentsFile(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "install-guidance", "--harness", "codex", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "codex: wrote AGENTS.md") {
		t.Fatalf("stdout = %q", stdout)
	}
	body, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "test-guidance:begin") {
		t.Fatalf("missing managed markers: %s", body)
	}
}

func TestInstallGuidanceWithoutEmbeddedGuidanceFails(t *testing.T) {
	root := t.TempDir()
	spec := testSpec
	spec.Guidance = nil

	code, _, stderr := runSpec(t, spec, "install-guidance", "--root", root)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "spec embeds no guidance") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestInstallGuidanceRejectsUnknownHarness(t *testing.T) {
	root := t.TempDir()

	code, _, stderr := run(t, "install-guidance", "--harness", "bogus", "--root", root)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	for _, want := range []string{"bogus", "codex", "copilot", "cursor", "opencode"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr does not mention %q: %q", want, stderr)
		}
	}
}

func TestInstallGuidanceWritesCommaSeparatedHarnesses(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "install-guidance", "--harness", "claude,codex", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{"claude: wrote " + filepath.Join(".claude", "CLAUDE.md"), "codex: wrote AGENTS.md"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout does not contain %q: %q", want, stdout)
		}
	}
	for _, rel := range []string{filepath.Join(".claude", "CLAUDE.md"), "AGENTS.md"} {
		body, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), "test-guidance:begin") {
			t.Fatalf("%s missing managed markers: %s", rel, body)
		}
	}
}

func TestInstallGuidanceDeduplicatesHarnessList(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "install-guidance", "--harness", "claude, claude", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "1 harness guidance file(s) written") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestInstallGuidanceRejectsEmptyHarnessEntryWithoutWriting(t *testing.T) {
	root := t.TempDir()

	code, _, stderr := run(t, "install-guidance", "--harness", "claude,,codex", "--root", root)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "empty") {
		t.Fatalf("stderr = %q", stderr)
	}
	for _, rel := range []string{filepath.Join(".claude", "CLAUDE.md"), "AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(root, rel)); !os.IsNotExist(err) {
			t.Fatalf("%s written despite invalid harness list", rel)
		}
	}
}

func TestInstallGuidanceRejectsUnknownHarnessInListWithoutWriting(t *testing.T) {
	root := t.TempDir()

	code, _, stderr := run(t, "install-guidance", "--harness", "claude,bogus", "--root", root)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "bogus") {
		t.Fatalf("stderr = %q", stderr)
	}
	for _, rel := range []string{filepath.Join(".claude", "CLAUDE.md"), "AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(root, rel)); !os.IsNotExist(err) {
			t.Fatalf("%s written despite unknown harness in list", rel)
		}
	}
}

func TestInstallGuidanceSharedDestinationReportsKeptAndRestoresUserText(t *testing.T) {
	spec := guidanceSpecWith(map[string]string{
		"codex":    "Codex guidance\n",
		"opencode": "OpenCode guidance\n",
	})
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")
	user := []byte("# Project notes\nDo not drop this.\n")
	if err := os.WriteFile(path, user, 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runSpec(t, spec, "install-guidance", "--harness", "codex,opencode", "--root", root)
	if code != 0 {
		t.Fatalf("install exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "codex, opencode: wrote AGENTS.md") {
		t.Fatalf("stdout = %q", stdout)
	}
	installed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(installed)
	if !strings.HasPrefix(text, string(user)) {
		t.Fatalf("install altered user text:\n%s", installed)
	}
	codexAt := strings.Index(text, "Codex guidance")
	opencodeAt := strings.Index(text, "OpenCode guidance")
	if codexAt < 0 || opencodeAt < 0 || codexAt >= opencodeAt {
		t.Fatalf("shared bodies missing or out of order:\n%s", installed)
	}
	if strings.Count(text, "Codex guidance") != 1 || strings.Count(text, "OpenCode guidance") != 1 {
		t.Fatalf("shared bodies repeated:\n%s", installed)
	}

	code, stdout, stderr = runSpec(t, spec, "install-guidance", "--harness", "codex,opencode", "--root", root)
	if code != 0 {
		t.Fatalf("second install exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "guidance already current") {
		t.Fatalf("second install stdout = %q", stdout)
	}
	again, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, installed) {
		t.Fatalf("second install rewrote AGENTS.md:\nfirst:\n%s\nsecond:\n%s", installed, again)
	}

	code, stdout, stderr = runSpec(t, spec, "uninstall-guidance", "--harness", "opencode", "--root", root)
	if code != 0 {
		t.Fatalf("single uninstall exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "opencode: updated AGENTS.md (still used by codex)") {
		t.Fatalf("single uninstall stdout = %q", stdout)
	}
	if !strings.Contains(stdout, "shared guidance file(s) kept") {
		t.Fatalf("single uninstall summary = %q", stdout)
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("AGENTS.md disappeared while codex still uses it: %v", statErr)
	}

	code, stdout, stderr = runSpec(t, spec, "uninstall-guidance", "--harness", "codex,opencode", "--root", root)
	if code != 0 {
		t.Fatalf("combined uninstall exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "codex, opencode: removed AGENTS.md") {
		t.Fatalf("combined uninstall stdout = %q", stdout)
	}
	restored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(restored, user) {
		t.Fatalf("user text after uninstall = %q, want %q", restored, user)
	}
}

func TestInstallGuidanceSecondRunReportsAlreadyCurrent(t *testing.T) {
	root := t.TempDir()

	args := []string{"install-guidance", "--harness", "cursor", "--root", root}
	if code, _, stderr := run(t, args...); code != 0 {
		t.Fatalf("first install exit code = %d, stderr = %q", code, stderr)
	}
	code, stdout, stderr := run(t, args...)
	if code != 0 {
		t.Fatalf("second install exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "guidance already current") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestUninstallGuidanceWithoutEmbeddedGuidanceFails(t *testing.T) {
	root := t.TempDir()
	spec := testSpec
	spec.Guidance = nil

	code, _, stderr := runSpec(t, spec, "uninstall-guidance", "--root", root)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "spec embeds no guidance") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestUninstallGuidanceRejectsUnknownHarness(t *testing.T) {
	root := t.TempDir()

	code, _, stderr := run(t, "uninstall-guidance", "--harness", "bogus", "--root", root)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	for _, want := range []string{"bogus", "codex", "copilot", "cursor", "opencode"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr does not mention %q: %q", want, stderr)
		}
	}
}

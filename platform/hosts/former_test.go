package hosts

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// devinDir is where Devin CLI keeps its settings below the home directory.
func devinDir() string {
	if runtime.GOOS == "windows" {
		return filepath.Join("AppData", "Roaming", "devin")
	}
	return filepath.Join(".config", "devin")
}

// devinFormerSetup isolates the environment and returns a global target rooted
// at a scratch home, plus the new and former Devin MCP file paths.
func devinFormerSetup(t *testing.T) (platform.Target, string, string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	for _, name := range []string{
		"XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA", "CLAUDE_CONFIG_DIR",
		"CODEX_HOME", "GROK_HOME", "KIMI_CODE_HOME", "KIRO_HOME", "COPILOT_HOME",
		"PRIME_AGENT_CODING_AGENT_DIR", "PI_CODING_AGENT_DIR", "OMP_PROFILE",
		"PI_PROFILE", "PI_CONFIG_DIR",
	} {
		t.Setenv(name, "")
	}
	target := platform.Target{Scope: platform.ScopeGlobal, Root: root}
	newPath := filepath.Join(root, devinDir(), "mcp_config.json")
	formerPath := filepath.Join(root, ".devin", "config.json")
	return target, newPath, formerPath
}

func devinDescriptor(t *testing.T) Descriptor {
	t.Helper()
	for _, d := range descriptors {
		if d.Host == "devin" {
			return d
		}
	}
	t.Fatal("no devin descriptor")
	return Descriptor{}
}

func devinOpts(name string) common.Options {
	return common.Options{ServerName: name, Command: "demo", Args: []string{"--stdio"}}
}

func writeDevinFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readDevinFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func readDevinObject(t *testing.T, path string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(readDevinFile(t, path)), &out); err != nil {
		t.Fatalf("%s is not valid JSON: %v", path, err)
	}
	return out
}

func devinServers(t *testing.T, path string) map[string]any {
	t.Helper()
	servers, _ := readDevinObject(t, path)["mcpServers"].(map[string]any)
	return servers
}

func hasWarning(warnings []string, check func(string) bool) bool {
	return slices.ContainsFunc(warnings, check)
}

func containsPath(paths []string, want string) bool {
	return slices.Contains(paths, want)
}

const devinCustomFormer = `{"theme":"dark","mcpServers":{"srv":{"command":"demo","args":["--stdio"],"env":{"TOKEN_FILE":"/x"}}}}`

func TestDevinInstallMovesFormerEntryAsIs(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, devinCustomFormer)

	paths, warnings, err := devinDescriptor(t).Install(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	entry := devinServers(t, newPath)["srv"].(map[string]any)
	if _, ok := entry["env"]; !ok {
		t.Fatalf("customised env was not carried over: %v", entry)
	}
	former := readDevinObject(t, formerPath)
	if _, ok := former["mcpServers"]; ok {
		t.Fatalf("former entry was not deleted: %v", former)
	}
	if former["theme"] != "dark" {
		t.Fatalf("former file lost an unrelated key: %v", former)
	}
	if !containsPath(paths, newPath) || !containsPath(paths, formerPath) {
		t.Fatalf("both paths should be reported, got %v", paths)
	}
	if !hasWarning(warnings, common.IsKeptDifferentWarning) {
		t.Fatalf("a moved entry that differs from the request should warn, got %v", warnings)
	}
}

func TestDevinInstallMatchingFormerEntryHasNoDifferenceWarning(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, `{"mcpServers":{"srv":{"command":"demo","args":["--stdio"]}}}`)

	_, warnings, err := devinDescriptor(t).Install(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if hasWarning(warnings, common.IsKeptDifferentWarning) {
		t.Fatalf("an identical former entry should not warn, got %v", warnings)
	}
	if _, ok := devinServers(t, newPath)["srv"]; !ok {
		t.Fatal("entry was not installed")
	}
}

func TestDevinForceWritesRequestedEntry(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, devinCustomFormer)

	opts := devinOpts("srv")
	opts.Force = true
	paths, warnings, err := devinDescriptor(t).Install(target, opts)
	if err != nil {
		t.Fatal(err)
	}
	entry := devinServers(t, newPath)["srv"].(map[string]any)
	if _, ok := entry["env"]; ok {
		t.Fatalf("--force should write the requested entry, got %v", entry)
	}
	if !containsPath(paths, formerPath) {
		t.Fatalf("former file should be reported as changed, got %v", paths)
	}
	if hasWarning(warnings, common.IsKeptDifferentWarning) {
		t.Fatalf("--force should not warn about a kept entry, got %v", warnings)
	}
}

func TestDevinNewFileWinsWhenItAlreadyHasTheServer(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, newPath, `{"mcpServers":{"srv":{"command":"other"}}}`)
	writeDevinFile(t, formerPath, devinCustomFormer)

	paths, warnings, err := devinDescriptor(t).Install(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if got := devinServers(t, newPath)["srv"].(map[string]any)["command"]; got != "other" {
		t.Fatalf("existing new-file entry was overwritten without --force: %v", got)
	}
	if !hasWarning(warnings, common.IsKeptDifferentWarning) {
		t.Fatalf("expected a kept-different warning, got %v", warnings)
	}
	if _, ok := devinServers(t, formerPath)["srv"]; ok {
		t.Fatal("former copy of srv should be deleted")
	}
	if readDevinObject(t, formerPath)["theme"] != "dark" {
		t.Fatal("former file lost its unrelated key")
	}
	if !containsPath(paths, formerPath) {
		t.Fatalf("former deletion should be reported, got %v", paths)
	}
}

func TestDevinWritesNewFileBeforeTouchingFormer(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, newPath, "{not json")
	writeDevinFile(t, formerPath, devinCustomFormer)

	paths, warnings, err := devinDescriptor(t).Install(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if got := readDevinFile(t, formerPath); got != devinCustomFormer {
		t.Fatalf("former file changed although the new file was preserved:\n%s", got)
	}
	if got := readDevinFile(t, newPath); got != "{not json" {
		t.Fatalf("malformed new file was rewritten: %s", got)
	}
	if !hasWarning(warnings, common.IsPreservedWarning) {
		t.Fatalf("expected a preserved warning, got %v", warnings)
	}
	if containsPath(paths, formerPath) {
		t.Fatalf("former file should not be reported as changed, got %v", paths)
	}
}

func TestDevinMalformedFormerIsPreservedAndInstallProceeds(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, "{broken")

	_, warnings, err := devinDescriptor(t).Install(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if got := readDevinFile(t, formerPath); got != "{broken" {
		t.Fatalf("malformed former file was touched: %s", got)
	}
	if !hasWarning(warnings, func(w string) bool { return strings.Contains(w, "not valid JSON") }) {
		t.Fatalf("expected a warning about the malformed former file, got %v", warnings)
	}
	if _, ok := devinServers(t, newPath)["srv"]; !ok {
		t.Fatal("install should still write the new file")
	}
}

func TestDevinNonObjectFormerEntryIsIgnored(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	const former = `{"mcpServers":{"srv":"oops"}}`
	writeDevinFile(t, formerPath, former)

	paths, _, err := devinDescriptor(t).Install(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if got := readDevinFile(t, formerPath); got != former {
		t.Fatalf("non-object former entry was changed: %s", got)
	}
	if containsPath(paths, formerPath) {
		t.Fatalf("former file should not be reported, got %v", paths)
	}
	if entry := devinServers(t, newPath)["srv"].(map[string]any); entry["command"] != "demo" {
		t.Fatalf("requested entry was not installed normally: %v", entry)
	}
}

func TestDevinFormerRemovalKeepsOtherServersAndKeys(t *testing.T) {
	target, _, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, `{"theme":"dark","mcpServers":{"srv":{"command":"demo","args":["--stdio"]},"keep":{"command":"k"}}}`)

	if _, _, err := devinDescriptor(t).Install(target, devinOpts("srv")); err != nil {
		t.Fatal(err)
	}
	former := readDevinObject(t, formerPath)
	servers, _ := former["mcpServers"].(map[string]any)
	if _, ok := servers["srv"]; ok {
		t.Fatalf("srv survived in the former file: %v", former)
	}
	if _, ok := servers["keep"]; !ok || former["theme"] != "dark" {
		t.Fatalf("unrelated content was lost: %v", former)
	}
}

func TestDevinSecondInstallIsNoOp(t *testing.T) {
	target, _, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, `{"mcpServers":{"srv":{"command":"demo","args":["--stdio"]}}}`)
	d := devinDescriptor(t)

	if _, _, err := d.Install(target, devinOpts("srv")); err != nil {
		t.Fatal(err)
	}
	paths, warnings, err := d.Install(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 0 || len(warnings) != 0 {
		t.Fatalf("second install should change nothing, got paths=%v warnings=%v", paths, warnings)
	}
}

// TestDevinSecondInstallOfMigratedCustomEntryChangesNothing covers a migrated
// entry the user customised. The requested entry differs from it, so the second
// install reports it kept rather than overwriting it, and writes nothing.
func TestDevinSecondInstallOfMigratedCustomEntryChangesNothing(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, devinCustomFormer)
	d := devinDescriptor(t)

	if _, _, err := d.Install(target, devinOpts("srv")); err != nil {
		t.Fatal(err)
	}
	before := readDevinFile(t, newPath)
	paths, warnings, err := d.Install(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 0 || !hasWarning(warnings, common.IsKeptDifferentWarning) {
		t.Fatalf("want no changes and a kept-different warning, got paths=%v warnings=%v", paths, warnings)
	}
	if readDevinFile(t, newPath) != before {
		t.Fatal("second install rewrote the new file")
	}
}

func TestDevinDryRunReportsBothAndWritesNothing(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, devinCustomFormer)

	opts := devinOpts("srv")
	opts.DryRun = true
	paths, _, err := devinDescriptor(t).Install(target, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !containsPath(paths, newPath) || !containsPath(paths, formerPath) {
		t.Fatalf("dry run should report both files, got %v", paths)
	}
	if _, err := os.Stat(newPath); !os.IsNotExist(err) {
		t.Fatalf("dry run wrote the new file: %v", err)
	}
	if got := readDevinFile(t, formerPath); got != devinCustomFormer {
		t.Fatalf("dry run changed the former file: %s", got)
	}
}

func TestDevinRemoveDeletesFromBothFiles(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	writeDevinFile(t, newPath, `{"mcpServers":{"srv":{"command":"demo"}}}`)
	writeDevinFile(t, formerPath, `{"theme":"dark","mcpServers":{"srv":{"command":"demo"}}}`)

	paths, _, err := devinDescriptor(t).Remove(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(newPath); !os.IsNotExist(err) {
		t.Fatalf("empty new file should be removed, stat err=%v", err)
	}
	if got := readDevinObject(t, formerPath); len(got) != 1 || got["theme"] != "dark" {
		t.Fatalf("former file should keep only theme, got %v", got)
	}
	if !containsPath(paths, newPath) || !containsPath(paths, formerPath) {
		t.Fatalf("both removals should be reported, got %v", paths)
	}
}

func TestDevinRemoveWhenOnlyFormerHasTheEntry(t *testing.T) {
	target, _, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, `{"mcpServers":{"srv":{"command":"demo"}}}`)

	paths, _, err := devinDescriptor(t).Remove(target, devinOpts("srv"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(formerPath); !os.IsNotExist(err) {
		t.Fatalf("former file should be removed once empty, stat err=%v", err)
	}
	if !containsPath(paths, formerPath) {
		t.Fatalf("former removal should be reported, got %v", paths)
	}
}

func TestDevinUninstallLegacyUsesEntryName(t *testing.T) {
	target, _, formerPath := devinFormerSetup(t)
	writeDevinFile(t, formerPath, `{"mcpServers":{"old-name":{"command":"demo"},"srv":{"command":"x"}}}`)

	opts := devinOpts("srv")
	opts.EntryName = "old-name"
	if _, _, err := devinDescriptor(t).Remove(target, opts); err != nil {
		t.Fatal(err)
	}
	servers := readDevinObject(t, formerPath)["mcpServers"].(map[string]any)
	if _, ok := servers["old-name"]; ok {
		t.Fatalf("legacy entry survived: %v", servers)
	}
	if _, ok := servers["srv"]; !ok {
		t.Fatalf("current-name entry should be left alone: %v", servers)
	}
}

// TestDevinTrustInstallUninstallLeavesNoFiles runs the full cycle and then
// checks that no file is left under the Devin configuration roots.
func TestDevinTrustInstallUninstallLeavesNoFiles(t *testing.T) {
	target, _, _ := devinFormerSetup(t)
	d := devinDescriptor(t)
	opts := devinOpts("srv")

	if _, _, err := d.Trust(target, opts); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.Install(target, opts); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.Remove(target, opts); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.Untrust(target, opts); err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, dir := range []string{filepath.Join(target.Root, devinDir()), filepath.Join(target.Root, ".devin")} {
		_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				files = append(files, path)
			}
			return nil
		})
	}
	if len(files) != 0 {
		t.Fatalf("files left behind: %v", files)
	}
}

func TestDevinPathsFollowTheDocumentedLocation(t *testing.T) {
	target, newPath, formerPath := devinFormerSetup(t)
	got, err := devinPath(target)
	if err != nil || got != newPath {
		t.Fatalf("devinPath = %q, %v; want %q", got, err, newPath)
	}
	former, err := devinFormerPath(target)
	if err != nil || former != formerPath {
		t.Fatalf("devinFormerPath = %q, %v; want %q", former, err, formerPath)
	}
	perms, err := devinPermissionsPath(target)
	if err != nil || filepath.Dir(perms) != filepath.Dir(newPath) {
		t.Fatalf("permissions path %q should sit beside %q", perms, newPath)
	}
	if _, err := devinPath(platform.Target{Scope: platform.ScopeProject, Root: target.Root}); err == nil {
		t.Fatal("devin must stay global-only")
	}
	if filepath.Base(newPath) != "mcp_config.json" {
		t.Fatalf("unexpected file name %q", newPath)
	}
}

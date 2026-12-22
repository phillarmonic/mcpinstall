package opencode

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

const (
	staleTestLabel = "OpenCode V2 MCP settings"
	managedV1      = `{"theme":"x","mcp":{"test-server":{"type":"local","command":["test-command"],"enabled":true}}}`
	differingV1    = `{"theme":"x","mcp":{"test-server":{"type":"local","command":["custom"],"enabled":true}}}`
)

func writeConfig(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// assertNoServer fails when the file still names the server in either shape,
// or lost its unrelated setting.
func assertNoServer(t *testing.T, path string) {
	t.Helper()
	document := readJSONDocument(t, path)
	if _, ok := document["mcp"]; ok {
		t.Fatalf("%s still holds an mcp object: %#v", path, document)
	}
	if document["theme"] != "x" {
		t.Fatalf("%s lost an unrelated setting: %#v", path, document)
	}
}

// staleLayouts are files where 0.3.0 wrote its entry and 0.4.0 no longer does.
func staleLayouts(t *testing.T) map[string]struct {
	target      platform.Target
	stale, main string
} {
	t.Helper()
	project, home := t.TempDir(), t.TempDir()
	global := filepath.Join(home, ".config", "opencode")
	writeConfig(t, filepath.Join(project, "opencode.jsonc"), `{"model":"y"}`)
	return map[string]struct {
		target      platform.Target
		stale, main string
	}{
		"lower-precedence project file": {projectTarget(project), filepath.Join(project, "opencode.json"), filepath.Join(project, "opencode.jsonc")},
		"retired global config.json":    {globalTarget(home), filepath.Join(global, "config.json"), filepath.Join(global, "opencode.jsonc")},
	}
}

func TestInstallV2MigratesEntriesFromOtherFiles(t *testing.T) {
	isolateEnv(t)
	for name, layout := range staleLayouts(t) {
		t.Run(name, func(t *testing.T) {
			writeConfig(t, layout.stale, managedV1)

			dry := testOptions
			dry.DryRun = true
			paths, _, err := InstallV2(layout.target, staleTestLabel, dry, v2TestEntry(dry))
			if err != nil {
				t.Fatal(err)
			}
			want := []string{layout.main, layout.stale}
			if !slices.Equal(paths, want) {
				t.Fatalf("dry-run paths = %v, want %v", paths, want)
			}
			if data, readErr := os.ReadFile(layout.stale); readErr != nil || string(data) != managedV1 {
				t.Fatalf("dry run changed %s: %s (%v)", layout.stale, data, readErr)
			}

			paths, warnings, err := InstallV2(layout.target, staleTestLabel, testOptions, v2TestEntry(testOptions))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(paths, want) || len(warnings) != 0 {
				t.Fatalf("paths = %v, warnings = %v, want %v", paths, warnings, want)
			}
			assertNoServer(t, layout.stale)
			servers := readJSONDocument(t, layout.main)["mcp"].(map[string]any)["servers"].(map[string]any)
			if _, ok := servers[testOptions.ServerName]; !ok {
				t.Fatalf("%s has no V2 entry", layout.main)
			}
		})
	}
}

func TestInstallV2KeepsDifferingEntryInOtherFileUnlessForced(t *testing.T) {
	isolateEnv(t)
	for name, layout := range staleLayouts(t) {
		t.Run(name, func(t *testing.T) {
			writeConfig(t, layout.stale, differingV1)
			_, warnings, err := InstallV2(layout.target, staleTestLabel, testOptions, v2TestEntry(testOptions))
			if err != nil {
				t.Fatal(err)
			}
			if len(warnings) != 1 || !common.IsKeptDifferentWarning(warnings[0]) || !strings.Contains(warnings[0], layout.stale) {
				t.Fatalf("warnings = %v, want a kept-different warning for %s", warnings, layout.stale)
			}
			if data, readErr := os.ReadFile(layout.stale); readErr != nil || string(data) != differingV1 {
				t.Fatalf("differing entry changed without force: %s (%v)", data, readErr)
			}

			force := testOptions
			force.Force = true
			if _, warnings, err = InstallV2(layout.target, staleTestLabel, force, v2TestEntry(force)); err != nil || len(warnings) != 0 {
				t.Fatalf("forced install warnings = %v, err = %v", warnings, err)
			}
			assertNoServer(t, layout.stale)
		})
	}
}

func TestRemoveCleansEveryConfigurationFile(t *testing.T) {
	isolateEnv(t)
	for name, layout := range staleLayouts(t) {
		t.Run(name, func(t *testing.T) {
			writeConfig(t, layout.stale, managedV1)
			paths, warnings, err := Adapter{}.Remove(layout.target, testOptions)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(paths, []string{layout.stale}) || len(warnings) != 0 {
				t.Fatalf("paths = %v, warnings = %v, want only %s", paths, warnings, layout.stale)
			}
			assertNoServer(t, layout.stale)
		})
	}
}

func TestSameFileFollowsSymlinks(t *testing.T) {
	root := t.TempDir()
	actual, link := filepath.Join(root, "opencode.jsonc"), filepath.Join(root, "opencode.json")
	writeConfig(t, actual, `{}`)
	if err := os.Symlink(actual, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if !sameFile(actual, link) {
		t.Fatal("a symlink to the same file was treated as another file")
	}
}

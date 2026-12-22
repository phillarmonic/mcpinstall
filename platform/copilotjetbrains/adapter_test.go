package copilotjetbrains

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall/platform"
)

// isolateEnv clears the variables the plugin's directory resolution consults, so
// a developer's XDG_CONFIG_HOME or LOCALAPPDATA can never point a test at their
// real Copilot configuration.
func isolateEnv(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("LOCALAPPDATA", "")
}

// pluginPath is where a run rooted at root is expected to write when XDG is
// unset.
func pluginPath(root string) string {
	return filepath.Join(ConfigDir(root), "mcp.json")
}

// globalTarget builds a global target rooted at root.
func globalTarget(root string) platform.Target {
	return platform.Target{Scope: platform.ScopeGlobal, Root: root}
}

// projectTarget builds a project target rooted at root.
func projectTarget(root string) platform.Target {
	return platform.Target{Scope: platform.ScopeProject, Root: root}
}

// readServers loads the host's server table from a configuration file.
func readServers(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	cfg := map[string]any{}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	servers, ok := cfg["servers"].(map[string]any)
	if !ok {
		t.Fatalf("%s has no servers object", path)
	}
	return servers
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConfigDirPerPlatform(t *testing.T) {
	const home = "/opt/tester"
	env := func(values map[string]string) func(string) string {
		return func(key string) string { return values[key] }
	}
	xdg := filepath.Join("C:/", "xdg")
	local := filepath.Join("C:/", "Users", "tester", "AppData", "Local")
	profile := filepath.Join("C:/", "Users", "tester")

	cases := []struct {
		name string
		goos string
		home string
		env  map[string]string
		want string
	}{
		{
			name: "windows absolute XDG omits intellij",
			goos: "windows",
			home: home,
			env:  map[string]string{"XDG_CONFIG_HOME": xdg, "LOCALAPPDATA": local},
			want: filepath.Join(xdg, "github-copilot"),
		},
		{
			name: "windows prefers LOCALAPPDATA",
			goos: "windows",
			home: home,
			env:  map[string]string{"LOCALAPPDATA": local},
			want: filepath.Join(local, "github-copilot", "intellij"),
		},
		{
			name: "windows uses USERPROFILE when home is empty",
			goos: "windows",
			env:  map[string]string{"USERPROFILE": profile},
			want: filepath.Join(profile, "AppData", "Local", "github-copilot", "intellij"),
		},
		{
			name: "windows falls back to the home directory",
			goos: "windows",
			home: home,
			want: filepath.Join(home, "AppData", "Local", "github-copilot", "intellij"),
		},
		{
			name: "darwin absolute XDG omits intellij",
			goos: "darwin",
			home: home,
			env:  map[string]string{"XDG_CONFIG_HOME": "/xdg/config"},
			want: filepath.Join("/xdg/config", "github-copilot"),
		},
		{
			name: "darwin ignores relative XDG",
			goos: "darwin",
			home: home,
			env:  map[string]string{"XDG_CONFIG_HOME": "relative/config"},
			want: filepath.Join(home, ".config", "github-copilot", "intellij"),
		},
		{
			name: "darwin falls back to .config",
			goos: "darwin",
			home: home,
			want: filepath.Join(home, ".config", "github-copilot", "intellij"),
		},
		{
			name: "linux ignores relative XDG",
			goos: "linux",
			home: home,
			env:  map[string]string{"XDG_CONFIG_HOME": "relative/config"},
			want: filepath.Join(home, ".config", "github-copilot", "intellij"),
		},
		{
			name: "linux falls back to .config",
			goos: "linux",
			home: home,
			want: filepath.Join(home, ".config", "github-copilot", "intellij"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ConfigDirFor(tc.goos, tc.home, env(tc.env)); got != tc.want {
				t.Fatalf("ConfigDirFor(%s) = %q, want %q", tc.goos, got, tc.want)
			}
		})
	}
}

func TestProjectScopeWritesGitHubMCPJSONAndRoundTrips(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	target := projectTarget(root)
	path := filepath.Join(root, ".github", "mcp.json")

	created, warnings, err := Adapter{}.Install(target, testOptions)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Install: created=%v warnings=%v err=%v", created, warnings, err)
	}
	if len(created) != 1 || created[0] != path {
		t.Fatalf("created = %v, want [%s]", created, path)
	}
	if _, ok := readServers(t, path)[testOptions.ServerName]; !ok {
		t.Fatal("managed project server was not written under servers")
	}
	if _, statErr := os.Stat(pluginPath(root)); !os.IsNotExist(statErr) {
		t.Fatalf("project install touched the global configuration: %v", statErr)
	}

	removed, warnings, err := Adapter{}.Remove(target, testOptions)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Remove: removed=%v warnings=%v err=%v", removed, warnings, err)
	}
	if len(removed) != 1 || removed[0] != path {
		t.Fatalf("removed = %v, want [%s]", removed, path)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("empty project configuration survived removal: %v", statErr)
	}
}

func TestAbsoluteXDGWritesPluginFileWithoutIntellij(t *testing.T) {
	isolateEnv(t)
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	root := t.TempDir()

	created, warnings, err := Adapter{}.Install(globalTarget(root), testOptions)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Install: created=%v warnings=%v err=%v", created, warnings, err)
	}
	path := filepath.Join(xdg, "github-copilot", "mcp.json")
	if len(created) != 1 || created[0] != path {
		t.Fatalf("created = %v, want [%s]", created, path)
	}
	if _, ok := readServers(t, path)[testOptions.ServerName]; !ok {
		t.Fatal("managed server was not written under the XDG plugin file")
	}
	if _, statErr := os.Stat(filepath.Join(xdg, "github-copilot", "intellij", "mcp.json")); !os.IsNotExist(statErr) {
		t.Fatalf("install created an intellij path under XDG: %v", statErr)
	}
}

func TestRelativeXDGIsIgnored(t *testing.T) {
	isolateEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", filepath.Join("relative", "config"))
	root := t.TempDir()

	created, warnings, err := Adapter{}.Install(globalTarget(root), testOptions)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Install: created=%v warnings=%v err=%v", created, warnings, err)
	}
	path := pluginPath(root)
	if len(created) != 1 || created[0] != path {
		t.Fatalf("created = %v, want [%s]", created, path)
	}
	if _, ok := readServers(t, path)[testOptions.ServerName]; !ok {
		t.Fatal("managed server was not written to the home fallback")
	}
}

func TestInstallAndUninstallCleanStaleXDGIntellijEntry(t *testing.T) {
	isolateEnv(t)
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	root := t.TempDir()
	target := globalTarget(root)
	newPath := filepath.Join(xdg, "github-copilot", "mcp.json")
	oldPath := filepath.Join(xdg, "github-copilot", "intellij", "mcp.json")
	writeFile(t, oldPath, `{"servers":{"test-server":{"command":"old"},"other":{"command":"keep"}}}`)

	created, warnings, err := Adapter{}.Install(target, testOptions)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Install: created=%v warnings=%v err=%v", created, warnings, err)
	}
	if len(created) != 2 || created[0] != newPath || created[1] != oldPath {
		t.Fatalf("created = %v, want [%s %s]", created, newPath, oldPath)
	}
	if _, ok := readServers(t, newPath)[testOptions.ServerName]; !ok {
		t.Fatal("Install did not write the new plugin file")
	}
	oldServers := readServers(t, oldPath)
	if _, ok := oldServers[testOptions.ServerName]; ok {
		t.Fatal("Install left the stale managed entry in the old intellij file")
	}
	if _, ok := oldServers["other"]; !ok {
		t.Fatal("Install dropped an unrelated server from the old intellij file")
	}

	// Put the managed entry back to prove uninstall also cleans the stale path.
	writeFile(t, oldPath, `{"servers":{"test-server":{"command":"old"},"other":{"command":"keep"}}}`)
	removed, warnings, err := Adapter{}.Remove(target, testOptions)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Remove: removed=%v warnings=%v err=%v", removed, warnings, err)
	}
	if len(removed) != 2 || removed[0] != newPath || removed[1] != oldPath {
		t.Fatalf("removed = %v, want [%s %s]", removed, newPath, oldPath)
	}
	if _, statErr := os.Stat(newPath); !os.IsNotExist(statErr) {
		t.Fatalf("new plugin file survived removal: %v", statErr)
	}
	oldServers = readServers(t, oldPath)
	if _, ok := oldServers[testOptions.ServerName]; ok {
		t.Fatal("Remove left the stale managed entry in the old intellij file")
	}
	if _, ok := oldServers["other"]; !ok {
		t.Fatal("Remove dropped an unrelated server from the old intellij file")
	}
}

func TestProjectInstallWarnsWhenMCPJSONDefinesSameServer(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	target := projectTarget(root)
	writeFile(t, filepath.Join(root, ".mcp.json"), `{"mcpServers":{"test-server":{"command":"other"}}}`)

	created, warnings, err := Adapter{}.Install(target, testOptions)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if len(created) != 1 || created[0] != filepath.Join(root, ".github", "mcp.json") {
		t.Fatalf("created = %v", created)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], ".mcp.json") || !strings.Contains(warnings[0], testOptions.ServerName) {
		t.Fatalf("warnings = %v, want one warning naming .mcp.json and the server", warnings)
	}
	if _, ok := readServers(t, created[0])[testOptions.ServerName]; !ok {
		t.Fatal("managed server was not written alongside the warning")
	}

	_, warnings, err = Adapter{}.Remove(target, testOptions)
	if err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], ".mcp.json") {
		t.Fatalf("Remove warnings = %v, want the override warning", warnings)
	}
}

func TestProjectInstallIgnoresUnrelatedMCPJSONServer(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".mcp.json"), `{"mcpServers":{"other":{"command":"other"}}}`)

	_, warnings, err := Adapter{}.Install(projectTarget(root), testOptions)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none for an unrelated server", warnings)
	}
}

func TestInstallWritesThePluginFile(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()

	created, warnings, err := Adapter{}.Install(globalTarget(root), testOptions)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("Install: created=%v warnings=%v err=%v", created, warnings, err)
	}

	path := pluginPath(root)
	if len(created) != 1 || created[0] != path {
		t.Fatalf("created = %v, want [%s]", created, path)
	}
	if _, ok := readServers(t, path)[testOptions.ServerName]; !ok {
		t.Fatal("managed server was not written")
	}
}

func TestInstallIsIdempotent(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	target := globalTarget(root)

	if _, _, err := (Adapter{}).Install(target, testOptions); err != nil {
		t.Fatalf("first install: %v", err)
	}
	created, _, err := (Adapter{}).Install(target, testOptions)
	if err != nil {
		t.Fatalf("second install: %v", err)
	}
	if len(created) != 0 {
		t.Fatalf("a repeat install reported changes: %v", created)
	}
}

func TestRemoveDeletesEmptiedFile(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	target := globalTarget(root)

	if _, _, err := (Adapter{}).Install(target, testOptions); err != nil {
		t.Fatalf("Install: %v", err)
	}
	removed, _, err := (Adapter{}).Remove(target, testOptions)
	if err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if len(removed) != 1 {
		t.Fatalf("removed = %v, want the configuration file", removed)
	}
	if _, statErr := os.Stat(pluginPath(root)); !os.IsNotExist(statErr) {
		t.Fatal("configuration file survived removal")
	}
}

func TestRemoveKeepsOtherServers(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := pluginPath(root)
	writeFile(t, path, `{"servers":{"other":{"command":"x"}}}`)

	if _, _, err := (Adapter{}).Install(globalTarget(root), testOptions); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if _, _, err := (Adapter{}).Remove(globalTarget(root), testOptions); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	servers := readServers(t, path)
	if _, ok := servers["other"]; !ok {
		t.Fatal("an unrelated MCP server was dropped")
	}
	if _, ok := servers[testOptions.ServerName]; ok {
		t.Fatal("the managed server survived removal")
	}
}

func TestInstallLeavesLegacyKeyAlone(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := pluginPath(root)
	// The plugin has only ever read "servers", so a "mcpServers" object is
	// something else's. Renaming it would bring those servers to life.
	original := `{"mcpServers":{"stray":{"command":"other"}}}`
	writeFile(t, path, original)

	if _, _, err := (Adapter{}).Install(globalTarget(root), testOptions); err != nil {
		t.Fatalf("Install: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	stray, ok := cfg["mcpServers"].(map[string]any)
	if !ok {
		t.Fatal("the legacy key was renamed away")
	}
	if _, ok := stray["stray"]; !ok {
		t.Fatal("a server under the legacy key was dropped")
	}
	if _, ok := readServers(t, path)[testOptions.ServerName]; !ok {
		t.Fatal("managed server was not written")
	}
}

func TestRemoveLeavesLegacyKeyAlone(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := pluginPath(root)
	original := `{"mcpServers":{"demo":{"command":"other"}}}`
	writeFile(t, path, original)

	removed, _, err := (Adapter{}).Remove(globalTarget(root), testOptions)
	if err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if len(removed) != 0 {
		t.Fatalf("removed = %v, want nothing: the host never wrote that key", removed)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != original {
		t.Fatalf("the file changed: %s", data)
	}
}

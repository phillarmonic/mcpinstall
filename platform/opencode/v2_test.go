package opencode

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

func v2TestEntry(opts common.Options) map[string]any {
	command := make([]any, 0, len(opts.Args)+1)
	command = append(command, opts.Command)
	for _, arg := range opts.Args {
		command = append(command, arg)
	}
	return map[string]any{"type": "local", "command": command}
}

func readJSONDocument(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	document, malformed, err := common.ReadJSONObject(path)
	if err != nil || malformed {
		t.Fatalf("%s is not valid JSONC: %v\n%s", path, err, data)
	}
	return document
}

func assertFileContains(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), want) {
		t.Fatalf("%s lost %q:\n%s", path, want, data)
	}
}

func TestUpsertV2MigratesEqualManagedV1EntryFromJSONC(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, "opencode.json")
	initial := `{
  // user comment
  "model": "kimi-code/k3",
  "mcp": {
    "test-server": {
      "type": "local",
      "command": ["test-command"],
      "enabled": true,
    },
    "other": {
      "type": "local",
      "command": ["other"],
      "enabled": true,
    },
  },
}`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	changed, warning, err := UpsertV2(path, "OpenCode V2 MCP settings", testOptions, v2TestEntry(testOptions))
	if err != nil {
		t.Fatal(err)
	}
	if !changed || warning != "" {
		t.Fatalf("changed=%v warning=%q, want one clean migration", changed, warning)
	}
	assertFileContains(t, path, "// user comment")
	document := readJSONDocument(t, path)
	if document["model"] != "kimi-code/k3" {
		t.Fatalf("unrelated setting was lost: %#v", document)
	}
	mcp, ok := document["mcp"].(map[string]any)
	if !ok {
		t.Fatalf("mcp = %#v", document["mcp"])
	}
	if _, legacy := mcp["test-server"]; legacy {
		t.Fatalf("V1 entry survived migration: %#v", mcp)
	}
	if _, other := mcp["other"]; !other {
		t.Fatalf("unrelated V1 entry was lost: %#v", mcp)
	}
	servers, ok := mcp["servers"].(map[string]any)
	if !ok {
		t.Fatalf("mcp.servers = %#v", mcp["servers"])
	}
	if _, ok := servers["test-server"].(map[string]any); !ok {
		t.Fatalf("V2 entry missing: %#v", servers)
	}
}

func TestUpsertV2KeepsDifferentV1EntryUnlessForced(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, "opencode.json")
	initial := `{"mcp":{"test-server":{"type":"local","command":["custom-secret"],"enabled":true}}}`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	changed, warning, err := UpsertV2(path, "OpenCode V2 MCP settings", testOptions, v2TestEntry(testOptions))
	if err != nil {
		t.Fatal(err)
	}
	if changed || !common.IsKeptDifferentWarning(warning) || !strings.Contains(warning, "--force") {
		t.Fatalf("changed=%v warning=%q, want a kept-different warning", changed, warning)
	}
	if strings.Contains(warning, "custom-secret") {
		t.Fatalf("warning leaked the existing entry: %q", warning)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != initial {
		t.Fatalf("differing V1 entry changed without force: %s", data)
	}

	force := testOptions
	force.Force = true
	changed, warning, err = UpsertV2(path, "OpenCode V2 MCP settings", force, v2TestEntry(force))
	if err != nil {
		t.Fatal(err)
	}
	if !changed || warning != "" {
		t.Fatalf("forced migration changed=%v warning=%q", changed, warning)
	}
	document := readJSONDocument(t, path)
	mcp := document["mcp"].(map[string]any)
	if _, legacy := mcp["test-server"]; legacy {
		t.Fatalf("forced migration left V1 entry: %#v", mcp)
	}
	servers := mcp["servers"].(map[string]any)
	if _, ok := servers["test-server"]; !ok {
		t.Fatalf("forced migration missed V2 entry: %#v", mcp)
	}
}

func TestUpsertV2KeepsDifferentExistingV2EntryUnlessForced(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, "opencode.json")
	if err := os.WriteFile(path, []byte(`{"mcp":{"servers":{"test-server":{"type":"local","command":["old"]}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	changed, warning, err := UpsertV2(path, "OpenCode V2 MCP settings", testOptions, v2TestEntry(testOptions))
	if err != nil {
		t.Fatal(err)
	}
	if changed || !common.IsKeptDifferentWarning(warning) {
		t.Fatalf("changed=%v warning=%q, want kept different", changed, warning)
	}
	force := testOptions
	force.Force = true
	changed, warning, err = UpsertV2(path, "OpenCode V2 MCP settings", force, v2TestEntry(force))
	if err != nil {
		t.Fatal(err)
	}
	if !changed || warning != "" {
		t.Fatalf("forced overwrite changed=%v warning=%q", changed, warning)
	}
	servers := readJSONDocument(t, path)["mcp"].(map[string]any)["servers"].(map[string]any)
	entry := servers["test-server"].(map[string]any)
	command := entry["command"].([]any)
	if len(command) != 1 || command[0] != testOptions.Command {
		t.Fatalf("entry = %#v", entry)
	}
}

func TestUpsertV2IsIdempotentAfterMigration(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, "opencode.json")
	if err := os.WriteFile(path, []byte(`{"mcp":{"test-server":{"type":"local","command":["test-command"],"enabled":true}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := UpsertV2(path, "OpenCode V2 MCP settings", testOptions, v2TestEntry(testOptions)); err != nil {
		t.Fatal(err)
	}
	changed, warning, err := UpsertV2(path, "OpenCode V2 MCP settings", testOptions, v2TestEntry(testOptions))
	if err != nil {
		t.Fatal(err)
	}
	if changed || warning != "" {
		t.Fatalf("second install changed=%v warning=%q", changed, warning)
	}
}

func TestRemoveBothDeletesV1AndV2ShapesAndKeepsMCPTimeout(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, "opencode.json")
	initial := `{
  // keep the unrelated timeout and sibling server
  "mcp": {
    "timeout": {"startup": 45000},
    "servers": {
      "test-server": {"type": "local", "command": ["test-command"]},
      "other": {"type": "local", "command": ["other"]},
    },
    "test-server": {"type": "local", "command": ["test-command"], "enabled": true},
  },
}`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	changed, warning, err := RemoveBoth(path, "OpenCode V2 MCP settings", testOptions.ServerName, testOptions)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || warning != "" {
		t.Fatalf("changed=%v warning=%q", changed, warning)
	}
	assertFileContains(t, path, "// keep the unrelated timeout and sibling server")
	document := readJSONDocument(t, path)
	mcp := document["mcp"].(map[string]any)
	if _, legacy := mcp["test-server"]; legacy {
		t.Fatalf("V1 shape survived: %#v", mcp)
	}
	if _, ok := mcp["timeout"]; !ok {
		t.Fatalf("mcp timeout was dropped: %#v", mcp)
	}
	servers := mcp["servers"].(map[string]any)
	if _, ok := servers["test-server"]; ok {
		t.Fatalf("V2 shape survived: %#v", servers)
	}
	if _, other := servers["other"]; !other {
		t.Fatalf("sibling server was dropped: %#v", servers)
	}

	changed, _, err = RemoveBoth(path, "OpenCode V2 MCP settings", "other", testOptions)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("removing the last sibling reported no change")
	}
	document = readJSONDocument(t, path)
	mcp = document["mcp"].(map[string]any)
	if _, ok := mcp["servers"]; ok {
		t.Fatalf("emptied mcp.servers was not pruned: %#v", mcp)
	}
	if _, ok := mcp["timeout"]; !ok {
		t.Fatalf("mcp timeout was dropped: %#v", mcp)
	}
}

func TestRemoveBothDeletesEmptiedFile(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, "opencode.json")
	if err := os.WriteFile(path, []byte(`{"mcp":{"servers":{"test-server":{"type":"local","command":["test-command"]}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	changed, warning, err := RemoveBoth(path, "OpenCode V2 MCP settings", testOptions.ServerName, testOptions)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || warning != "" {
		t.Fatalf("changed=%v warning=%q", changed, warning)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("emptied configuration survived removal: %v", err)
	}
}

func TestConfigPathPicksHighestPrecedenceExistingFile(t *testing.T) {
	isolateEnv(t)
	root := t.TempDir()
	target := platform.Target{Scope: platform.ScopeProject, Root: root}
	write := func(rel string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	assertPath := func(rel string) {
		t.Helper()
		got, err := ConfigPath(target)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(root, rel)
		if got != want {
			t.Fatalf("ConfigPath = %s, want %s", got, want)
		}
	}

	assertPath("opencode.json")
	write("opencode.jsonc")
	assertPath("opencode.jsonc")
	write(filepath.Join(".opencode", "opencode.json"))
	assertPath(filepath.Join(".opencode", "opencode.json"))
	write(filepath.Join(".opencode", "opencode.jsonc"))
	assertPath(filepath.Join(".opencode", "opencode.jsonc"))

	home := t.TempDir()
	global := platform.Target{Scope: platform.ScopeGlobal, Root: home}
	configDir := filepath.Join(home, ".config", "opencode")
	if err := os.MkdirAll(configDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ConfigPath(global)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(configDir, "opencode.jsonc") {
		t.Fatalf("global ConfigPath = %s, want default opencode.jsonc and not config.json", got)
	}
	if writeErr := os.WriteFile(filepath.Join(configDir, "opencode.json"), []byte("{}"), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	got, err = ConfigPath(global)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(configDir, "opencode.json") {
		t.Fatalf("global ConfigPath = %s, want existing opencode.json", got)
	}
	if writeErr := os.WriteFile(filepath.Join(configDir, "opencode.jsonc"), []byte("{}"), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	got, err = ConfigPath(global)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(configDir, "opencode.jsonc") {
		t.Fatalf("global ConfigPath = %s, want opencode.jsonc", got)
	}
}

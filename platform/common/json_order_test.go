package common_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// isolateHostEnv points HOME at a scratch directory and clears every host
// relocation variable, so no test can resolve a developer's real configuration.
func isolateHostEnv(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{
		"XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA", "CLAUDE_CONFIG_DIR",
		"CODEX_HOME", "GROK_HOME", "KIMI_CODE_HOME", "KIRO_HOME", "COPILOT_HOME",
		"PRIME_AGENT_CODING_AGENT_DIR", "PI_CODING_AGENT_DIR", "OMP_PROFILE",
		"PI_PROFILE", "PI_CONFIG_DIR",
	} {
		t.Setenv(name, "")
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// assertBefore fails unless first appears in text before second.
func assertBefore(t *testing.T, text, first, second string) {
	t.Helper()
	a := strings.Index(text, first)
	b := strings.Index(text, second)
	if a < 0 || b < 0 {
		t.Fatalf("want %q and %q in output, got:\n%s", first, second, text)
	}
	if a > b {
		t.Fatalf("%q should come before %q, got:\n%s", first, second, text)
	}
}

func decodeTestObject(t *testing.T, text string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, text)
	}
	return out
}

func TestWriteJSONKeepsKeyOrderWhenKeysChange(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, "{\n  \"zeta\": 1,\n  \"alpha\": {\"second\": 2, \"first\": 1},\n  \"mid\": true\n}\n")

	cfg, _, err := common.ReadJSONObject(path)
	if err != nil {
		t.Fatal(err)
	}
	alpha := cfg["alpha"].(map[string]any)
	alpha["first"] = 9    // changed nested value
	alpha["third"] = 3    // added nested key
	delete(cfg, "mid")    // removed top-level key
	cfg["beta"] = "added" // added top-level key

	changed, _, err := common.WriteJSON(path, cfg, common.Options{})
	if err != nil || !changed {
		t.Fatalf("WriteJSON changed=%v err=%v", changed, err)
	}
	got := readTestFile(t, path)
	assertBefore(t, got, `"zeta"`, `"alpha"`)
	assertBefore(t, got, `"second"`, `"first"`)
	assertBefore(t, got, `"first"`, `"third"`)
	assertBefore(t, got, `"alpha"`, `"beta"`)
	if strings.Contains(got, "mid") {
		t.Fatalf("removed key survived:\n%s", got)
	}
}

func TestWriteJSONAppendsNewKeysSorted(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, `{"b":1,"a":2}`)

	changed, _, err := common.WriteJSON(path, map[string]any{"a": 2, "b": 1, "y": 3, "c": 4}, common.Options{})
	if err != nil || !changed {
		t.Fatalf("WriteJSON changed=%v err=%v", changed, err)
	}
	got := readTestFile(t, path)
	assertBefore(t, got, `"b"`, `"a"`)
	assertBefore(t, got, `"a"`, `"c"`)
	assertBefore(t, got, `"c"`, `"y"`)
}

// TestOpenCodeV1PermissionOrderSurvivesInstallTrustAndUninstall covers a case
// where key order may matter to the host: OpenCode V1 keeps its `permission`
// patterns in an object, and the key order is kept so a host that reads it in
// order sees the same sequence after install, trust, and uninstall.
func TestOpenCodeV1PermissionOrderSurvivesInstallTrustAndUninstall(t *testing.T) {
	isolateHostEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, "opencode.json")
	const original = `{"permission":{"bash":{"rm *":"allow","*":"deny"}}}`
	writeTestFile(t, path, original)

	spec := mcpinstall.Spec{Name: "test-server", Command: "demo-mcp", Args: []string{"--stdio"}}
	req := install.Request{Spec: spec, Hosts: []string{"opencode1"}, Scope: platform.ScopeProject, Root: root}
	trustReq := install.TrustRequest{Spec: spec, Hosts: []string{"opencode1"}, Scope: platform.ScopeProject, Root: root}

	results, err := install.Run(req, false)
	if err != nil || results[0].Error != "" {
		t.Fatalf("install: err=%v result=%+v", err, results)
	}
	assertBefore(t, readTestFile(t, path), `"rm *"`, `"*"`)

	if _, err := install.RunTrust(trustReq, false); err != nil {
		t.Fatalf("trust: %v", err)
	}
	assertBefore(t, readTestFile(t, path), `"rm *"`, `"*"`)

	if _, err := install.RunTrust(trustReq, true); err != nil {
		t.Fatalf("untrust: %v", err)
	}
	assertBefore(t, readTestFile(t, path), `"rm *"`, `"*"`)

	if _, err := install.Run(req, true); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	got := readTestFile(t, path)
	assertBefore(t, got, `"rm *"`, `"*"`)
	want := decodeTestObject(t, original)
	if gotCfg := decodeTestObject(t, got); !reflect.DeepEqual(gotCfg["permission"], want["permission"]) {
		t.Fatalf("permission changed: got %v want %v", gotCfg["permission"], want["permission"])
	}
}

func TestWriteJSONKeepsCommentsAndTrailingCommas(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "opencode.jsonc")
	writeTestFile(t, path, `// settings
{
  "zeta": 1, // trailing comment
  "url": "https://example.test/a//b",
  "list": [1, 2,],
}
`)
	cfg, malformed, err := common.ReadJSONObject(path)
	if err != nil || malformed {
		t.Fatalf("read: malformed=%v err=%v", malformed, err)
	}
	cfg["alpha"] = true
	if _, _, err := common.WriteJSON(path, cfg, common.Options{}); err != nil {
		t.Fatal(err)
	}
	const want = `// settings
{
  "zeta": 1, // trailing comment
  "url": "https://example.test/a//b",
  "list": [1, 2,],
  "alpha": true,
}
`
	if got := readTestFile(t, path); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteJSONKeepsUntouchedRawText checks a large integer and strings whose
// escapes encoding/json would otherwise rewrite, in a part the write did not
// change.
func TestWriteJSONKeepsLargeIntegerAndEscapesInUntouchedPart(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, `{"id":12345678901234567890,"note":"a<&>b \u00e9","lt":"\u003c","slash":"a\/b","servers":{"x":1}}`)

	cfg, _, err := common.ReadJSONObject(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg["servers"].(map[string]any)["x"] = 2
	if _, _, err := common.WriteJSON(path, cfg, common.Options{}); err != nil {
		t.Fatal(err)
	}
	got := readTestFile(t, path)
	for _, want := range []string{
		`"id": 12345678901234567890`,
		`"note": "a<&>b \u00e9"`,
		`"lt": "\u003c"`,
		`"slash": "a\/b"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("untouched value %q was rewritten:\n%s", want, got)
		}
	}
}

func TestWriteJSONArrayRemovedFirstElementKeepsObjectKeyOrder(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, `{"items":[{"b":1,"a":2},{"b":3,"a":4}]}`)

	cfg, _, err := common.ReadJSONObject(path)
	if err != nil {
		t.Fatal(err)
	}
	items := cfg["items"].([]any)
	cfg["items"] = items[1:]
	if _, _, err := common.WriteJSON(path, cfg, common.Options{}); err != nil {
		t.Fatal(err)
	}
	got := readTestFile(t, path)
	assertBefore(t, got, `"b": 3`, `"a": 4`)
	if strings.Contains(got, `"b": 1`) {
		t.Fatalf("removed element survived:\n%s", got)
	}
}

// TestWriteJSONFallsBackForDuplicateKeys covers a document jsonetto refuses. The
// write must not fail or drop data, so it takes the encoding/json path.
func TestWriteJSONFallsBackForDuplicateKeys(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, `{"k":1,"other":2,"k":3}`)

	value := map[string]any{"k": 3, "other": 5}
	if _, _, err := common.WriteJSON(path, value, common.Options{}); err != nil {
		t.Fatal(err)
	}
	got := readTestFile(t, path)
	want, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want)+"\n" {
		t.Fatalf("fallback output differs from MarshalIndent:\n%s", got)
	}
}

func TestWriteJSONHandlesTypedMapsAndSlices(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, `{"z":["p"],"servers":{"old":"o"}}`)

	value := map[string]any{
		"z":       []string{"q"},
		"servers": map[string]string{"new": "v"},
	}
	if _, _, err := common.WriteJSON(path, value, common.Options{}); err != nil {
		t.Fatal(err)
	}
	got := readTestFile(t, path)
	assertBefore(t, got, `"z"`, `"servers"`)
	cfg := decodeTestObject(t, got)
	if !reflect.DeepEqual(cfg["z"], []any{"q"}) || !reflect.DeepEqual(cfg["servers"], map[string]any{"new": "v"}) {
		t.Fatalf("typed values not written: %v", cfg)
	}
}

func TestWriteJSONKeepsEmptyContainers(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, `{"a":{},"b":[]}`)

	value := map[string]any{"a": map[string]any{}, "b": []any{}, "c": map[string]any{}}
	if _, _, err := common.WriteJSON(path, value, common.Options{}); err != nil {
		t.Fatal(err)
	}
	got := readTestFile(t, path)
	assertBefore(t, got, `"a": {}`, `"b": []`)
	assertBefore(t, got, `"b": []`, `"c": {}`)
}

// TestWriteJSONNewOrUnusableFileMatchesMarshalIndent covers the cases that must
// stay byte-for-byte what encoding/json produced before this change.
func TestWriteJSONNewOrUnusableFileMatchesMarshalIndent(t *testing.T) {
	value := map[string]any{"b": 1, "a": []any{1, "x<&>"}}
	want, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')

	cases := map[string]*string{
		"missing": nil,
		"blank":   new("  \n"),
		"broken":  new("{not json"),
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			isolateHostEnv(t)
			path := filepath.Join(t.TempDir(), "config.json")
			if content != nil {
				writeTestFile(t, path, *content)
			}
			if _, _, err := common.WriteJSON(path, value, common.Options{}); err != nil {
				t.Fatal(err)
			}
			if got := readTestFile(t, path); got != string(want) {
				t.Fatalf("output differs from MarshalIndent:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestRepeatedInstallIsANoOp(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, `{"zeta":1,"mcpServers":{"other":{"command":"x"}}}`)
	entry := map[string]any{"command": "demo", "args": []any{"--stdio"}}

	changed, _, err := common.UpsertMCPServerInKeyOnly(path, "test", "mcpServers", "srv", entry, common.Options{})
	if err != nil || !changed {
		t.Fatalf("first install changed=%v err=%v", changed, err)
	}
	before := readTestFile(t, path)
	changed, _, err = common.UpsertMCPServerInKeyOnly(path, "test", "mcpServers", "srv", entry, common.Options{})
	if err != nil || changed {
		t.Fatalf("second install changed=%v err=%v", changed, err)
	}
	if after := readTestFile(t, path); after != before {
		t.Fatalf("second install rewrote the file:\n%s", after)
	}
	assertBefore(t, before, `"zeta"`, `"mcpServers"`)
}

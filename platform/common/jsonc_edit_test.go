package common_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall/platform/common"
)

func demoEntry() map[string]any {
	return map[string]any{"command": "demo", "args": []any{"--stdio"}}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	if got := readTestFile(t, path); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestInstallAndUninstallKeepJSONCComments(t *testing.T) {
	cases := map[string]struct{ before, installed, after string }{
		"trailing commas and tabs": {
			before: "// My settings.\n{\n\t\"theme\": \"dark\", // easier at night\n\t\"servers\": {\n\t\t// Docs.\n\t\t\"docs\": {\"command\": \"docs\"}, // read only\n\t},\n}\n",
			installed: "// My settings.\n{\n\t\"theme\": \"dark\", // easier at night\n\t\"servers\": {\n\t\t// Docs.\n\t\t\"docs\": {\"command\": \"docs\"}, // read only\n" +
				"\t\t\"srv\": {\n\t\t\t\"args\": [\n\t\t\t\t\"--stdio\"\n\t\t\t],\n\t\t\t\"command\": \"demo\"\n\t\t},\n\t},\n}\n",
		},
		"CRLF and no server table": {
			before: "{\r\n  \"theme\": \"dark\" // easier at night\r\n}\r\n",
			installed: "{\r\n  \"theme\": \"dark\", // easier at night\r\n  \"servers\": {\r\n    \"srv\": {\r\n      \"args\": [\r\n        \"--stdio\"\r\n      ],\r\n" +
				"      \"command\": \"demo\"\r\n    }\r\n  }\r\n}\r\n",
		},
		"commented-out server in an empty table": {
			before: "{\n  \"servers\": {\n    // \"old\": {\"command\": \"old\"}\n  }\n}\n",
			installed: "{\n  \"servers\": {\n    // \"old\": {\"command\": \"old\"}\n    \"srv\": {\n      \"args\": [\n        \"--stdio\"\n      ],\n" +
				"      \"command\": \"demo\"\n    }\n  }\n}\n",
		},
		"only a comment": {
			before:    "// Managed by the team.\n{}\n",
			installed: "// Managed by the team.\n{\n  \"servers\": {\n    \"srv\": {\n      \"args\": [\n        \"--stdio\"\n      ],\n      \"command\": \"demo\"\n    }\n  }\n}\n",
			after:     "// Managed by the team.\n{}\n",
		},
		"no comments, own layout": {
			before:    "{\n    \"list\": [1, 2],\n    \"servers\": {}\n}",
			installed: "{\n    \"list\": [1, 2],\n    \"servers\": {\n        \"srv\": {\n            \"args\": [\n                \"--stdio\"\n            ],\n            \"command\": \"demo\"\n        }\n    }\n}",
			after:     "{\n    \"list\": [1, 2]\n}",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			isolateHostEnv(t)
			path := filepath.Join(t.TempDir(), "config.jsonc")
			writeTestFile(t, path, tc.before)

			changed, warning, err := common.UpsertMCPServerInKeyOnly(path, "test", "servers", "srv", demoEntry(), common.Options{})
			if err != nil || warning != "" || !changed {
				t.Fatalf("install changed=%v warning=%q err=%v", changed, warning, err)
			}
			assertFile(t, path, tc.installed)

			changed, warning, err = common.RemoveMCPServerInKeyOnly(path, "test", "servers", "srv", common.Options{})
			if err != nil || warning != "" || !changed {
				t.Fatalf("uninstall changed=%v warning=%q err=%v", changed, warning, err)
			}
			want := tc.after
			if want == "" {
				want = tc.before
			}
			// Adding after the last member needs a comma, and removing the member
			// takes it away again, so the file returns to where it began.
			assertFile(t, path, want)

			changed, _, err = common.RemoveMCPServerInKeyOnly(path, "test", "servers", "srv", common.Options{})
			if err != nil || changed {
				t.Fatalf("second uninstall changed=%v err=%v", changed, err)
			}
		})
	}
}

func TestUninstallDeletesFileWhoseOnlyCommentsWereInTheEntry(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.jsonc")
	const content = "{\n  \"mcp\": {\n    \"servers\": {\n      \"srv\": {\n        \"command\": \"demo\" // ours\n      } // ours too\n    }\n  }\n}\n"
	writeTestFile(t, path, content)

	keys := []string{"mcp", "servers"}
	changed, _, err := common.RemoveMCPServerAtPath(path, "test", keys, "srv", common.Options{DryRun: true})
	if err != nil || !changed {
		t.Fatalf("dry run changed=%v err=%v", changed, err)
	}
	assertFile(t, path, content)

	changed, _, err = common.RemoveMCPServerAtPath(path, "test", keys, "srv", common.Options{})
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file still exists: %v\n%s", err, readTestFile(t, path))
	}
}

func TestRenamedServerTableKeepsItsComments(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "config.jsonc")
	writeTestFile(t, path, "{\n  \"mcpServers\": {\n    // Docs.\n    \"docs\": {\n      \"command\": \"docs\" // read only\n    }\n  },\n  \"theme\": \"dark\"\n}\n")

	changed, _, err := common.UpsertMCPServerInKey(path, "test", "servers", "srv", demoEntry(), common.Options{})
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	got := readTestFile(t, path)
	for _, want := range []string{"// Docs.", "// read only", `"servers"`, `"srv"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "mcpServers") {
		t.Fatalf("old table survived:\n%s", got)
	}
}

func TestTrustRuleKeepsCommentsInItsList(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "settings.json")
	const before = "{\n  \"permissions\": {\n    \"allow\": [\n      // \"mcp__risky__*\"\n    ]\n  }\n}\n"
	writeTestFile(t, path, before)
	for _, removing := range []bool{false, true} {
		changed, warning, err := common.EditJSONObject(path, "test", common.Options{}, common.EditListRule("permissions", "mcp__srv__*", removing))
		if err != nil || warning != "" || !changed {
			t.Fatalf("removing=%v changed=%v warning=%q err=%v", removing, changed, warning, err)
		}
	}
	assertFile(t, path, before)
}

func TestWriteJSONKeepsCommentsAroundListChanges(t *testing.T) {
	isolateHostEnv(t)
	path := filepath.Join(t.TempDir(), "hooks.json")
	writeTestFile(t, path, "{\n  \"Stop\": [\n    {\"command\": \"managed old\"},\n    // Mine.\n    {\"command\": \"mine\", \"timeout\": 5}, // keep\n    {\"command\": \"other\"}\n  ]\n}\n")
	value := map[string]any{"Stop": []any{
		map[string]any{"command": "mine", "timeout": 6},
		map[string]any{"command": "other"},
		map[string]any{"command": "managed new"},
	}}
	if _, _, err := common.WriteJSON(path, value, common.Options{}); err != nil {
		t.Fatal(err)
	}
	assertFile(t, path, "{\n  \"Stop\": [\n    // Mine.\n    {\"command\": \"mine\", \"timeout\": 6}, // keep\n    {\"command\": \"other\"},\n    {\n      \"command\": \"managed new\"\n    }\n  ]\n}\n")
}

// FuzzWriteJSON checks that an edited document always decodes to the requested
// value, and that a removal does too apart from the empty containers it keeps.
func FuzzWriteJSON(f *testing.F) {
	for _, seed := range [][2]string{
		{"{\n  // c\n  \"a\": [1, {\"b\": 2}, 3], /* d */\n}", `{"a":[{"b":3},3,4],"c":{}}`},
		{`{"a":{"x":1,"y":[]},"b/~":[]}`, `{"z":{"x":1,"y":[2]},"b/~":[1]}`},
		{"{\"a\":[/*x*/1,2,2,1],}", `{"a":[2,1,1]}`},
		{"// top\n{\n\t\"a\": {\n\t\t// in\n\t}\n}\r\n", `{"a":{"b":null}}`},
		{"{\"\": {\"\": 0}}", `{}`},
	} {
		f.Add(seed[0], seed[1])
	}
	path := filepath.Join(f.TempDir(), "config.json")
	f.Fuzz(func(t *testing.T, document, target string) {
		var value map[string]any
		if json.Unmarshal([]byte(target), &value) != nil || value == nil {
			return
		}
		for _, removal := range []bool{false, true} {
			if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
				t.Fatal(err)
			}
			write := func() (bool, error) {
				if removal {
					changed, _, err := common.WriteJSONRemoval(path, value, false, common.Options{})
					return changed, err
				}
				changed, _, err := common.WriteJSON(path, value, common.Options{})
				return changed, err
			}
			if _, err := write(); err != nil {
				t.Fatalf("write: %v", err)
			}
			got, malformed, err := common.ReadJSONObject(path)
			if err != nil || malformed {
				t.Fatalf("malformed output: %v\n%s", err, readTestFile(t, path))
			}
			if removal {
				dropEmptyExtras(got, value)
			}
			if !common.EqualValues(got, value) {
				t.Fatalf("removal=%v wrote %v, want %v\n%s", removal, got, value, readTestFile(t, path))
			}
			if removal {
				continue
			}
			if changed, err := write(); err != nil || changed {
				t.Fatalf("second write changed=%v err=%v\n%s", changed, err, readTestFile(t, path))
			}
		}
	})
}

// dropEmptyExtras deletes the members of got that want lacks and that hold
// nothing but empty containers.
func dropEmptyExtras(got, want map[string]any) {
	for name, value := range got {
		expected, exists := want[name]
		child, isObject := value.(map[string]any)
		switch {
		case exists:
			if next, ok := expected.(map[string]any); ok && isObject {
				dropEmptyExtras(child, next)
			}
		case isObject:
			dropEmptyExtras(child, nil)
			if len(child) == 0 {
				delete(got, name)
			}
		default:
			if list, ok := value.([]any); ok && len(list) == 0 {
				delete(got, name)
			}
		}
	}
}

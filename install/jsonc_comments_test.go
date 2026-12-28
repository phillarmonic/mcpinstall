package install

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
	"github.com/phillarmonic/mcpinstall/platform/hooks"
)

const commentedConfig = `// Shared by the team.
{
	// Do not change the order.
	"zzUser": [1, 2], // first
	"aaUser": {"b": 1, "a": 2}, /* second */
}
`

// keepsHostSettings lists the hosts whose uninstall leaves settings the host
// needs, such as "version": 1 or "hooks": [], in a file the user also uses.
var keepsHostSettings = map[string]bool{
	"copilot-cli": true, "cursor": true, "kiro": true, "muse": true, "zcode": true, "zero": true,
}

func jsonFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasPrefix(filepath.Ext(path), ".json") {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestEveryJSONHostKeepsCommentedConfig finds the JSON files each host writes,
// starts over with a commented file in each place, and expects the comments to
// stay and the original text to return after a full install and uninstall.
func TestEveryJSONHostKeepsCommentedConfig(t *testing.T) {
	spec := mcpinstall.Spec{
		Name: "demo-server", Command: "demo-mcp", Args: []string{"--stdio"}, Marker: "demo-server",
		Hooks: []mcpinstall.Hook{{Event: "session-start", Command: "demo-server", Args: []string{"hook"}}},
	}
	names := catalog.Names()
	for _, name := range hooks.Names() {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	covered := 0
	for _, name := range names {
		for _, scope := range []platform.Scope{platform.ScopeProject, platform.ScopeGlobal} {
			t.Run(name+"/"+string(scope), func(t *testing.T) {
				clearTrustEnv(t)
				root := t.TempDir()
				t.Setenv("HOME", root)
				t.Setenv("USERPROFILE", root)
				run := func(removing bool) {
					t.Helper()
					if slices.Contains(catalog.Names(), name) {
						trust := func() {
							if _, err := RunTrust(TrustRequest{Spec: spec, Hosts: []string{name}, Scope: scope, Root: root}, removing); err != nil {
								t.Fatal(err)
							}
						}
						if removing {
							trust()
						}
						results, err := Run(Request{Spec: spec, Hosts: []string{name}, Scope: scope, Root: root}, removing)
						if err != nil || results[0].Error != "" {
							t.Fatalf("removing=%v err=%v results=%+v", removing, err, results)
						}
						if !removing {
							trust()
						}
					}
					if slices.Contains(hooks.Names(), name) {
						results, err := RunHooks(HookRequest{Spec: spec, Hosts: []string{name}, Scope: scope, Root: root}, removing)
						if err != nil || results[0].Error != "" {
							t.Fatalf("hooks removing=%v err=%v results=%+v", removing, err, results)
						}
					}
				}

				run(false)
				files := jsonFiles(t, root)
				if len(files) == 0 {
					t.Skip("no JSON file in this scope")
				}
				covered += len(files)
				for _, path := range files {
					if err := os.WriteFile(path, []byte(commentedConfig), 0o600); err != nil {
						t.Fatal(err)
					}
				}

				run(false)
				for _, path := range files {
					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if string(data) == commentedConfig {
						t.Errorf("%s was not written", path)
					}
					assertCommentsKept(t, path, string(data))
				}

				run(true)
				for _, path := range files {
					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if keepsHostSettings[name] {
						assertCommentsKept(t, path, string(data))
						if strings.Contains(string(data), spec.Name) {
							t.Errorf("%s still names the server:\n%s", path, data)
						}
						continue
					}
					if string(data) != commentedConfig {
						t.Errorf("%s did not return to its original text:\n%s", path, data)
					}
				}
			})
		}
	}
	t.Logf("covered %d files", covered)
	if covered == 0 {
		t.Fatal("no JSON host was covered")
	}
}

func assertCommentsKept(t *testing.T, path, text string) {
	t.Helper()
	for line := range strings.Lines(commentedConfig) {
		if !strings.Contains(text, line) {
			t.Errorf("%s lost the line %q:\n%s", path, line, text)
		}
	}
}

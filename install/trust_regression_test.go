package install

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

func writeFixture(t *testing.T, root, name, body string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func readFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// snapshot returns every file under root keyed by path.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		files[path] = readFixture(t, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func trustOne(t *testing.T, host string, scope platform.Scope, root string, removing bool) Result {
	t.Helper()
	results, err := RunTrust(TrustRequest{Spec: testSpec, Hosts: []string{host}, Scope: scope, Root: root}, removing)
	if err != nil || len(results) != 1 {
		t.Fatalf("%s: results=%+v err=%v", host, results, err)
	}
	return results[0]
}

func runOneHost(t *testing.T, host string, scope platform.Scope, root string, removing, force, dryRun bool) Result {
	t.Helper()
	results, err := Run(Request{
		Spec: testSpec, Hosts: []string{host}, Scope: scope, Root: root,
		Options: common.Options{Force: force, DryRun: dryRun},
	}, removing)
	if err != nil || len(results) != 1 {
		t.Fatalf("%s: results=%+v err=%v", host, results, err)
	}
	return results[0]
}

func TestTrustPreservesUnusableSettings(t *testing.T) {
	const global, project = platform.ScopeGlobal, platform.ScopeProject
	cases := []struct {
		name, host, file, body string
		scope                  platform.Scope
	}{
		{"claude permissions", "claude", ".claude/settings.local.json", `{"permissions":"all"}`, project},
		{"claude allow", "claude", ".claude/settings.local.json", `{"permissions":{"allow":"Bash"}}`, project},
		{"claude servers", "claude", ".claude/settings.local.json", `{"enabledMcpjsonServers":"x"}`, project},
		{"cursor", "cursor", ".cursor/permissions.json", `{"mcpAllowlist":"a:*"}`, project},
		{"codex servers", "codex", ".codex/config.toml", "mcp_servers = \"x\"\n", project},
		{"codex server", "codex", ".codex/config.toml", "[mcp_servers]\ntest-server = \"x\"\n", project},
		{"codex mode", "codex", ".codex/config.toml", "[mcp_servers.test-server]\ndefault_tools_approval_mode = 1\n", project},
		{"opencode1 ask", "opencode1", "opencode.json", `{"permission":"ask"}`, project},
		{"opencode1 deny", "opencode1", "opencode.json", `{"permission":"deny"}`, project},
		{"opencode1 pattern map", "opencode1", "opencode.json", `{"permission":{"test-server_*":{"*":"ask"}}}`, project},
		{"opencode2", "opencode", "opencode.json", `{"permissions":"ask"}`, project},
		{"gemini servers", "gemini", ".gemini/settings.json", `{"mcpServers":[]}`, global},
		{"gemini trust", "gemini", ".gemini/settings.json", `{"mcpServers":{"test-server":{"trust":"yes"}}}`, global},
		{"kiro", "kiro", ".kiro/settings/mcp.json", `{"mcpServers":{"test-server":{"autoApprove":"*"}}}`, global},
		{"openclaw codex", "openclaw", ".openclaw/config.json", `{"mcp":{"servers":{"test-server":{"codex":"x"}}}}`, global},
		{"openclaw mode", "openclaw", ".openclaw/config.json", `{"mcp":{"servers":{"test-server":{"codex":{"defaultToolsApprovalMode":1}}}}}`, global},
		{"devin", "devin", filepath.Join(devinDir(), "config.json"), `{"permissions":{"allow":"x"}}`, global},
		{"command-code", "command-code", ".commandcode/settings.json", `{"permissions":[]}`, global},
		{"kimi", "kimi", ".kimi-code/config.toml", "[permission]\nrules = \"x\"\n", global},
		{"grok", "grok", ".grok/config.toml", "[permission]\nallow = \"x\"\n", project},
		{"antigravity", "antigravity", ".gemini/antigravity-cli/settings.json", `{"permissions":"x"}`, global},
		{"copilot-cli", "copilot-cli", ".copilot/permissions-config.json", `{"locations":"x"}`, global},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearTrustEnv(t)
			root := t.TempDir()
			path := writeFixture(t, root, tc.file, tc.body)
			for _, removing := range []bool{false, true} {
				result := trustOne(t, tc.host, tc.scope, root, removing)
				if !result.Skipped || len(result.Paths) != 0 || len(result.Warnings) != 1 || !common.IsPreservedWarning(result.Warnings[0]) {
					t.Fatalf("removing=%v result = %+v", removing, result)
				}
				if got := readFixture(t, path); got != tc.body {
					t.Fatalf("removing=%v file changed: %s", removing, got)
				}
				counts := CountResults([]Result{result})
				if counts.Skipped != 1 || counts.Unchanged != 0 {
					t.Fatalf("counts = %+v", counts)
				}
			}
		})
	}
}

func TestTrustOpenCodeV1StringAllowIsAlreadyTrusted(t *testing.T) {
	clearTrustEnv(t)
	root := t.TempDir()
	writeFixture(t, root, "opencode.json", `{"permission":"allow"}`)
	result := trustOne(t, "opencode1", platform.ScopeProject, root, false)
	if result.Skipped || len(result.Paths) != 0 || len(result.Warnings) != 0 {
		t.Fatalf("result = %+v", result)
	}
}

func TestUntrustKeepsValuesTrustDoesNotWrite(t *testing.T) {
	cases := []struct {
		host, file, body string
		scope            platform.Scope
	}{
		{"opencode1", "opencode.json", `{"permission":{"test-server_*":"deny"}}`, platform.ScopeProject},
		{"opencode", "opencode.json", `{"permissions":[{"action":"test-server_*","resource":"*","effect":"deny"}]}`, platform.ScopeProject},
		{"codex", ".codex/config.toml", "[mcp_servers.test-server]\ndefault_tools_approval_mode = 'prompt'\n", platform.ScopeProject},
		{"gemini", ".gemini/settings.json", `{"mcpServers":{"test-server":{"trust":false}}}`, platform.ScopeGlobal},
		{"openclaw", ".openclaw/config.json", `{"mcp":{"servers":{"test-server":{"codex":{"defaultToolsApprovalMode":"prompt"}}}}}`, platform.ScopeGlobal},
		{"kimi", ".kimi-code/config.toml", "[[permission.rules]]\ndecision = 'deny'\npattern = 'mcp__test-server__*'\n", platform.ScopeGlobal},
		{"copilot-cli", ".copilot/permissions-config.json", `{"locations":{"/x":{"tool_approvals":[{"kind":"mcp","serverName":"test-server","toolName":"one"}]}}}`, platform.ScopeGlobal},
	}
	for _, tc := range cases {
		t.Run(tc.host, func(t *testing.T) {
			clearTrustEnv(t)
			root := t.TempDir()
			path := writeFixture(t, root, tc.file, tc.body)
			result := trustOne(t, tc.host, tc.scope, root, true)
			if len(result.Paths) != 0 || len(result.Warnings) != 0 {
				t.Fatalf("result = %+v", result)
			}
			if got := readFixture(t, path); got != tc.body {
				t.Fatalf("file changed: %s", got)
			}
		})
	}
}

func TestTrustOpenCodeV2RuleIsTheFinalWord(t *testing.T) {
	ours := map[string]any{"action": "test-server_*", "resource": "*", "effect": "allow"}
	rule := func(action, effect string) string {
		return `{"action":"` + action + `","resource":"*","effect":"` + effect + `"}`
	}
	allow := rule("test-server_*", "allow")
	cases := []struct {
		name  string
		rules []string
		moves bool
	}{
		{"deny everything after", []string{allow, rule("*", "deny")}, true},
		{"deny one tool after", []string{allow, rule("test-server_delete", "deny")}, true},
		{"ask by prefix after", []string{allow, rule("test-*", "ask")}, true},
		{"leading wildcard after", []string{allow, rule("*_delete", "deny")}, true},
		{"unrelated deny after", []string{allow, rule("bash", "deny"), rule("other_*", "deny")}, false},
		{"allow after", []string{allow, rule("*", "allow")}, false},
		{"deny before", []string{rule("*", "deny"), allow}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearTrustEnv(t)
			root := t.TempDir()
			path := writeFixture(t, root, "opencode.json", `{"permissions":[`+strings.Join(tc.rules, ",")+`]}`)
			result := trustOne(t, "opencode", platform.ScopeProject, root, false)
			if moved := len(result.Paths) != 0; moved != tc.moves {
				t.Fatalf("changed = %v, want %v", moved, tc.moves)
			}
			rules, _ := readJSONMap(t, path)["permissions"].([]any)
			if len(rules) != len(tc.rules) {
				t.Fatalf("rules duplicated or lost: %v", rules)
			}
			if tc.moves && !common.EqualValues(rules[len(rules)-1], ours) {
				t.Fatalf("our rule is not last: %v", rules)
			}
			if again := trustOne(t, "opencode", platform.ScopeProject, root, false); len(again.Paths) != 0 {
				t.Fatalf("repeat trust changed the file: %+v", again)
			}
		})
	}
}

func TestTrustCursorWarnsOnlyWhenCreatingTheAllowlist(t *testing.T) {
	cases := []struct {
		name, body string
		warns      int
	}{
		{"no file", "", 1},
		{"file without the key", `{"terminalAllowlist":["git"]}`, 1},
		{"key present", `{"mcpAllowlist":["other:*"]}`, 0},
		{"key present and empty", `{"mcpAllowlist":[]}`, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearTrustEnv(t)
			root := t.TempDir()
			if tc.body != "" {
				writeFixture(t, root, ".cursor/permissions.json", tc.body)
			}
			result := trustOne(t, "cursor", platform.ScopeProject, root, false)
			if len(result.Warnings) != tc.warns || result.Skipped || len(result.Paths) != 1 {
				t.Fatalf("result = %+v", result)
			}
			if again := trustOne(t, "cursor", platform.ScopeProject, root, false); len(again.Warnings) != 0 || len(again.Paths) != 0 {
				t.Fatalf("repeat = %+v", again)
			}
		})
	}
}

func TestInstallIgnoresAndKeepsTrustFields(t *testing.T) {
	cases := []struct {
		host, file, marker string
		scope              platform.Scope
	}{
		{"gemini", ".gemini/settings.json", `"trust": true`, platform.ScopeGlobal},
		{"kiro", ".kiro/settings/mcp.json", `"autoApprove"`, platform.ScopeGlobal},
		{"openclaw", ".openclaw/config.json", `"defaultToolsApprovalMode": "approve"`, platform.ScopeGlobal},
		{"codex", ".codex/config.toml", "default_tools_approval_mode = 'approve'", platform.ScopeProject},
	}
	for _, tc := range cases {
		t.Run(tc.host, func(t *testing.T) {
			clearTrustEnv(t)
			root := t.TempDir()
			path := filepath.Join(root, filepath.FromSlash(tc.file))
			install := func(force bool) Result {
				return runOneHost(t, tc.host, tc.scope, root, false, force, false)
			}
			// present and want state whether the trust field survives.
			check := func(present bool) {
				t.Helper()
				for _, force := range []bool{false, true} {
					if result := install(force); result.Differing || len(result.Paths) != 0 {
						t.Fatalf("force=%v: %+v", force, result)
					}
					if got := strings.Contains(readFixture(t, path), tc.marker); got != present {
						t.Fatalf("force=%v: trust field present = %v, want %v", force, got, present)
					}
				}
			}
			install(false)
			trustOne(t, tc.host, tc.scope, root, false)
			check(true)
			trustOne(t, tc.host, tc.scope, root, true)
			check(false)

			// A real difference is still reported, and force keeps trust.
			trustOne(t, tc.host, tc.scope, root, false)
			changed := strings.Replace(readFixture(t, path), testSpec.Command, "other-command", 1)
			writeFixture(t, root, tc.file, changed)
			if result := install(false); !result.Differing {
				t.Fatalf("difference not reported: %+v", result)
			}
			if result := install(true); len(result.Paths) != 1 {
				t.Fatalf("force did not rewrite: %+v", result)
			}
			if got := readFixture(t, path); !strings.Contains(got, tc.marker) || strings.Contains(got, "other-command") {
				t.Fatalf("after force: %s", got)
			}
		})
	}
}

func TestUninstallRemovesApprovals(t *testing.T) {
	const global, project = platform.ScopeGlobal, platform.ScopeProject
	all, err := catalog.ResolveList("all", "")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name         string
		scope        platform.Scope
		hosts        []string
		trustHosts   []string
		entryIsGone  bool
		legacyRename bool
	}{
		{name: "global", scope: global, hosts: all, trustHosts: append(slices.Clone(all), "opencode1")},
		{name: "project", scope: project, hosts: []string{"claude", "cursor", "codex", "opencode", "grok"}},
		{name: "opencode1", scope: project, hosts: []string{"opencode1"}},
		{name: "entry already gone", scope: project, hosts: []string{"claude", "cursor", "opencode", "grok"}, entryIsGone: true},
		{name: "legacy name", scope: global, hosts: all, legacyRename: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearTrustEnv(t)
			root := t.TempDir()
			spec := testSpec
			if _, err := Run(Request{Spec: spec, Hosts: tc.hosts, Scope: tc.scope, Root: root}, false); err != nil {
				t.Fatal(err)
			}
			trustHosts := tc.trustHosts
			if trustHosts == nil {
				trustHosts = tc.hosts
			}
			if _, err := RunTrust(TrustRequest{Spec: spec, Hosts: trustHosts, Scope: tc.scope, Root: root}, false); err != nil {
				t.Fatal(err)
			}

			request := Request{Spec: spec, Hosts: tc.hosts, Scope: tc.scope, Root: root}
			if tc.entryIsGone {
				// Grok keeps entry and approval in one file, so it stays.
				for _, name := range []string{".mcp.json", ".cursor/mcp.json"} {
					if err := os.Remove(filepath.Join(root, filepath.FromSlash(name))); err != nil {
						t.Fatal(err)
					}
				}
			}
			if tc.legacyRename {
				request.Spec.Name = "renamed-server"
				request.Options.EntryName = spec.Name
			}

			before := snapshot(t, root)
			request.Options.DryRun = true
			planned, err := Run(request, true)
			if err != nil {
				t.Fatal(err)
			}
			if after := snapshot(t, root); !common.EqualValues(before, after) {
				t.Fatal("dry run wrote files")
			}

			request.Options.DryRun = false
			results, err := Run(request, true)
			if err != nil {
				t.Fatal(err)
			}
			for index, result := range results {
				for _, warning := range result.Warnings {
					if strings.Contains(warning, "not installed") {
						t.Errorf("%s: spurious warning %q", result.Host, warning)
					}
				}
				sorted := slices.Sorted(slices.Values(result.Paths))
				if len(slices.Compact(slices.Clone(sorted))) != len(sorted) {
					t.Errorf("%s: duplicate paths %v", result.Host, result.Paths)
				}
				// Hosts sharing a file make a later dry-run entry repeat an
				// earlier removal, so only compare the single-host cases.
				if len(tc.hosts) == 1 && !slices.Equal(sorted, slices.Sorted(slices.Values(planned[index].Paths))) {
					t.Errorf("%s: dry run planned %v, run changed %v", result.Host, planned[index].Paths, result.Paths)
				}
			}
			for path, body := range snapshot(t, root) {
				if strings.Contains(body, spec.Name) {
					t.Errorf("%s still names the server: %s", path, body)
				}
			}
		})
	}
}

func TestUninstallLegacyKeepsApprovalsSharedWithTheCurrentName(t *testing.T) {
	clearTrustEnv(t)
	root := t.TempDir()
	path := writeFixture(t, root, ".claude/settings.local.json", `{"permissions":{"allow":["mcp__test_server__*"]}}`)
	spec := testSpec
	spec.Name = "test_server"
	before := readFixture(t, path)
	if _, err := Run(Request{
		Spec: spec, Hosts: []string{"claude"}, Scope: platform.ScopeProject, Root: root,
		Options: common.Options{EntryName: "test.server"},
	}, true); err != nil {
		t.Fatal(err)
	}
	if got := readFixture(t, path); got != before {
		t.Fatalf("current approval removed: %s", got)
	}
}

func TestOpenCodeUntrustAndUninstallCoverEveryConfigFile(t *testing.T) {
	const body = `{"theme":"x","permissions":[{"action":"test-server_*","resource":"*","effect":"allow"}]}`
	for _, uninstall := range []bool{false, true} {
		clearTrustEnv(t)
		root := t.TempDir()
		paths := []string{
			writeFixture(t, root, "opencode.json", body),
			writeFixture(t, root, ".opencode/opencode.json", body),
		}
		if uninstall {
			runOneHost(t, "opencode", platform.ScopeProject, root, true, false, false)
		} else {
			trustOne(t, "opencode", platform.ScopeProject, root, true)
		}
		for _, path := range paths {
			if got := readFixture(t, path); strings.Contains(got, "test-server") {
				t.Fatalf("uninstall=%v: %s kept the rule: %s", uninstall, path, got)
			}
		}
	}
}

// quoteJSON quotes a path as a JSON string, which matters for the backslashes
// in a Windows path.
func quoteJSON(t *testing.T, text string) string {
	t.Helper()
	data, err := json.Marshal(text)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCopilotCLISymlinkedRootAndEveryLocation(t *testing.T) {
	clearTrustEnv(t)
	copilotHome := t.TempDir()
	t.Setenv("COPILOT_HOME", copilotHome)
	config := filepath.Join(copilotHome, "permissions-config.json")

	repo := physicalPath(t, t.TempDir())
	other := physicalPath(t, t.TempDir())
	for _, dir := range []string{repo, other} {
		if err := os.Mkdir(filepath.Join(dir, ".git"), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(repo, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	trustOne(t, "copilot-cli", platform.ScopeProject, link, false)
	locations := nestedMap(t, readJSONMap(t, config), "locations")
	if _, ok := locations[repo]; !ok || len(locations) != 1 {
		t.Fatalf("locations = %v, want only %q", locations, repo)
	}
	if again := trustOne(t, "copilot-cli", platform.ScopeProject, link, false); len(again.Paths) != 0 {
		t.Fatalf("repeat changed: %+v", again)
	}

	// Untrust removes both spellings of the location.
	approval := `{"tool_approvals":[{"kind":"mcp","serverName":"test-server","toolName":null}]}`
	writeFixture(t, copilotHome, "permissions-config.json",
		`{"locations":{`+quoteJSON(t, repo)+`:`+approval+`,`+quoteJSON(t, link)+`:`+approval+`,`+quoteJSON(t, other)+`:`+approval+`}}`)
	trustOne(t, "copilot-cli", platform.ScopeProject, link, true)
	locations = nestedMap(t, readJSONMap(t, config), "locations")
	if _, ok := locations[other]; !ok || len(locations) != 1 {
		t.Fatalf("untrust left %v, want only %q", locations, other)
	}

	// Uninstall removes the server's approval everywhere, keeping others.
	writeFixture(t, copilotHome, "permissions-config.json",
		`{"locations":{`+quoteJSON(t, repo)+`:`+approval+`,`+quoteJSON(t, other)+`:{"tool_approvals":[{"kind":"mcp","serverName":"keep","toolName":null}]}}}`)
	runOneHost(t, "copilot-cli", platform.ScopeGlobal, t.TempDir(), true, false, false)
	got := readFixture(t, config)
	if strings.Contains(got, "test-server") || !strings.Contains(got, "keep") {
		t.Fatalf("after uninstall: %s", got)
	}
}

func TestCopilotCLIGlobalTrustNamesTheLocation(t *testing.T) {
	clearTrustEnv(t)
	root := t.TempDir()
	for _, wantPaths := range []int{1, 0} {
		result := trustOne(t, "copilot-cli", platform.ScopeGlobal, root, false)
		if len(result.Paths) != wantPaths || result.Skipped || len(result.Warnings) != 1 ||
			!strings.Contains(result.Warnings[0], physicalPath(t, root)) || !strings.Contains(result.Warnings[0], "--scope project") {
			t.Fatalf("result = %+v", result)
		}
	}
}

func TestTrustDevinIgnoresAppDataOutsideWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("APPDATA is Devin's config root on Windows")
	}
	clearTrustEnv(t)
	t.Setenv("APPDATA", t.TempDir())
	root := t.TempDir()
	trustOne(t, "devin", platform.ScopeGlobal, root, false)
	if got := readFixture(t, filepath.Join(root, ".config", "devin", "config.json")); !strings.Contains(got, "mcp__test-server__*") {
		t.Fatalf("devin config = %s", got)
	}
}

func TestProjectUninstallRemovesCopilotCLIApprovalOfThatProjectOnly(t *testing.T) {
	clearTrustEnv(t)
	copilotHome := t.TempDir()
	t.Setenv("COPILOT_HOME", copilotHome)
	config := filepath.Join(copilotHome, "permissions-config.json")
	repo, other := t.TempDir(), t.TempDir()
	trustOne(t, "copilot-cli", platform.ScopeProject, repo, false)
	trustOne(t, "copilot-cli", platform.ScopeProject, other, false)

	result := runOneHost(t, "copilot-cli", platform.ScopeProject, repo, true, false, false)
	if len(result.Paths) != 1 || result.Skipped {
		t.Fatalf("result = %+v, want one changed path", result)
	}
	locations := nestedMap(t, readJSONMap(t, config), "locations")
	if _, ok := locations[physicalPath(t, other)]; !ok || len(locations) != 1 {
		t.Fatalf("locations = %v, want only %q", locations, other)
	}
	if again := runOneHost(t, "copilot-cli", platform.ScopeProject, repo, true, false, false); !again.Skipped || len(again.Paths) != 0 {
		t.Fatalf("second uninstall = %+v, want skipped", again)
	}
}

// TestUninstallLegacyRemovesApprovalsThatOnlyLookShared covers names such as
// test.server and test_server: some hosts spell their rules the same way, and
// others keep the raw name.
func TestUninstallLegacyRemovesApprovalsThatOnlyLookShared(t *testing.T) {
	const global = platform.ScopeGlobal
	for _, host := range []string{"claude", "cursor", "opencode", "opencode1", "devin", "command-code", "kimi", "antigravity", "copilot-cli"} {
		for _, scope := range []platform.Scope{global, platform.ScopeProject} {
			t.Run(host+"/"+string(scope), func(t *testing.T) {
				clearTrustEnv(t)
				root := t.TempDir()
				copilotHome := filepath.Join(root, ".copilot")
				t.Setenv("COPILOT_HOME", copilotHome)
				spec, former := testSpec, testSpec
				spec.Name, former.Name = "test_server", "test.server"
				trust := func(spec mcpinstall.Spec) {
					t.Helper()
					if _, err := RunTrust(TrustRequest{Spec: spec, Hosts: []string{host}, Scope: scope, Root: root}, false); err != nil {
						t.Fatal(err)
					}
				}
				trust(spec)
				want := snapshot(t, root)
				trust(former)
				if _, err := Run(Request{
					Spec: spec, Hosts: []string{host}, Scope: scope, Root: root,
					Options: common.Options{EntryName: former.Name},
				}, true); err != nil {
					t.Fatal(err)
				}
				if got := snapshot(t, root); !maps.Equal(got, want) {
					t.Fatalf("got %v\nwant %v", got, want)
				}
			})
		}
	}
}

func TestTrustOpenCodeV1RuleIsTheFinalWord(t *testing.T) {
	cases := map[string]struct {
		body, want string
		changed    bool
	}{
		"a later deny moves it": {
			"{\n  \"permission\": {\n    \"test-server_*\": \"allow\",\n    // Everything else.\n    \"*\": \"deny\"\n  }\n}\n",
			"{\n  \"permission\": {\n    // Everything else.\n    \"*\": \"deny\",\n    \"test-server_*\": \"allow\"\n  }\n}\n", true,
		},
		"an ask before a deny moves too": {
			"{\n  \"permission\": {\n    \"test-server_*\": \"ask\",\n    \"test-*\": \"deny\"\n  }\n}\n",
			"{\n  \"permission\": {\n    \"test-*\": \"deny\",\n    \"test-server_*\": \"allow\"\n  }\n}\n", true,
		},
		"an earlier deny does not": {
			"{\n  \"permission\": {\n    \"*\": \"deny\",\n    \"test-server_*\": \"allow\",\n    \"bash\": \"ask\"\n  }\n}\n", "", false,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			clearTrustEnv(t)
			root := t.TempDir()
			path := writeFixture(t, root, "opencode.json", tc.body)
			plan, err := RunTrust(TrustRequest{Spec: testSpec, Hosts: []string{"opencode1"}, Scope: platform.ScopeProject, Root: root, DryRun: true}, false)
			if err != nil || (len(plan[0].Paths) == 1) != tc.changed || readFixture(t, path) != tc.body {
				t.Fatalf("dry run = %+v, %v", plan, err)
			}
			result := trustOne(t, "opencode1", platform.ScopeProject, root, false)
			if (len(result.Paths) == 1) != tc.changed {
				t.Fatalf("result = %+v, want changed=%v", result, tc.changed)
			}
			want := tc.want
			if want == "" {
				want = tc.body
			}
			if got := readFixture(t, path); got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
			if again := trustOne(t, "opencode1", platform.ScopeProject, root, false); len(again.Paths) != 0 {
				t.Fatalf("repeat changed: %+v", again)
			}
		})
	}
}

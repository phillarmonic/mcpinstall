package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	toml "github.com/pelletier/go-toml/v2"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
)

// preservedHost is a host whose configuration file a test corrupts: a global
// JSON host with a former location (Devin), a project JSON host (Claude Code),
// and a project TOML host (Codex).
type preservedHost struct {
	host, scope, file string
}

var preservedHosts = []preservedHost{
	{host: "devin", scope: "global", file: filepath.Join(devinDir(), "mcp_config.json")},
	{host: "claude", scope: "project", file: ".mcp.json"},
	{host: "codex", scope: "project", file: filepath.Join(".codex", "config.toml")},
}

// devinDir is where Devin CLI keeps its settings below the home directory.
func devinDir() string {
	if runtime.GOOS == "windows" {
		return filepath.Join("AppData", "Roaming", "devin")
	}
	return filepath.Join(".config", "devin")
}

// preservedBody returns a configuration file that is unusable in the named way:
// "malformed" does not parse, and "wrong shape" parses but its server table is
// not a table.
func preservedBody(host, shape string) string {
	if host == "codex" {
		if shape == "malformed" {
			return "mcp_servers = [\n"
		}
		return "mcp_servers = \"nope\"\n"
	}
	if shape == "malformed" {
		return "{bad"
	}
	return `{"mcpServers":[]}`
}

// preservedPayload is the subset of the JSON envelope these tests read.
type preservedPayload struct {
	Results []struct {
		Host     string   `json:"host"`
		Paths    []string `json:"paths"`
		Warnings []string `json:"warnings"`
		Skipped  bool     `json:"skipped"`
	} `json:"results"`
	Summary struct {
		Changed   int `json:"changed"`
		Unchanged int `json:"unchanged"`
		Skipped   int `json:"skipped"`
	} `json:"summary"`
}

func writeCLIFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestPreservedFileIsReportedSkippedNotCurrent checks that a host whose file is
// left untouched because it is malformed or has the wrong shape is reported as
// skipped, never as "already current" (install) or "not installed" (uninstall).
func TestPreservedFileIsReportedSkippedNotCurrent(t *testing.T) {
	for _, h := range preservedHosts {
		for _, shape := range []string{"malformed", "wrong shape"} {
			for _, action := range []string{"install", "uninstall"} {
				t.Run(h.host+"/"+shape+"/"+action, func(t *testing.T) {
					clearCLIEnv(t)
					root := t.TempDir()
					path := filepath.Join(root, h.file)
					body := preservedBody(h.host, shape)
					writeCLIFile(t, path, body)

					args := []string{action, "--host", h.host, "--scope", h.scope, "--root", root}
					code, stdout, stderr := run(t, args...)
					if code != 0 {
						t.Fatalf("exit code = %d, want 0; stderr=%q", code, stderr)
					}
					wantSummary := "0 configured, 1 skipped"
					if action == "uninstall" {
						wantSummary = "0 removed, 1 skipped"
					}
					if strings.Contains(stdout, h.host+": already current") || strings.Contains(stdout, "not installed") {
						t.Fatalf("a preserved file was reported as current or absent:\n%s", stdout)
					}
					if !strings.Contains(stdout, h.host+": skipped: preserved existing") {
						t.Fatalf("text output does not name the preserved file:\n%s", stdout)
					}
					if !strings.Contains(stdout, wantSummary) {
						t.Fatalf("summary %q missing from:\n%s", wantSummary, stdout)
					}

					jsonArgs := append(append([]string{}, args...), "--format", "json")
					code, stdout, stderr = run(t, jsonArgs...)
					if code != 0 {
						t.Fatalf("json exit code = %d, want 0; stderr=%q", code, stderr)
					}
					var payload preservedPayload
					if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
						t.Fatalf("parse JSON: %v\n%s", err, stdout)
					}
					if len(payload.Results) != 1 {
						t.Fatalf("results = %d, want 1", len(payload.Results))
					}
					got := payload.Results[0]
					if !got.Skipped || len(got.Paths) != 0 {
						t.Fatalf("result = %+v, want skipped with no paths", got)
					}
					if len(got.Warnings) == 0 || !strings.HasPrefix(got.Warnings[0], "preserved existing") {
						t.Fatalf("warnings = %v, want a preserved-existing warning", got.Warnings)
					}
					if payload.Summary.Skipped != 1 || payload.Summary.Unchanged != 0 || payload.Summary.Changed != 0 {
						t.Fatalf("summary = %+v, want one skipped and nothing else", payload.Summary)
					}

					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if string(data) != body {
						t.Fatalf("preserved file was rewritten: %q", data)
					}
				})
			}
		}
	}
}

// TestEveryGlobalHostReportsCorruptedFileAsSkipped installs every catalog host
// that supports global scope into a scratch root, then replaces each file the
// install wrote, first with a malformed body and then with a wrong-typed server
// table. Install and uninstall must both report the host as skipped, never as
// "already current" or "not installed", and name each preserved file.
func TestEveryGlobalHostReportsCorruptedFileAsSkipped(t *testing.T) {
	adapters := catalog.Adapters()
	tested := 0
	for _, host := range catalog.Names() {
		if scoped, ok := adapters[host].(platform.ScopeSupport); ok && !scoped.SupportsScope(platform.ScopeGlobal) {
			continue
		}
		tested++
		t.Run(host, func(t *testing.T) {
			// zcode writes only HTTP entries, so a stdio spec would write no file.
			var extra []string
			if host == catalog.ZCode {
				extra = []string{"--url", "https://example.test/mcp"}
			}
			for _, shape := range []string{"malformed", "wrong-typed"} {
				t.Run(shape, func(t *testing.T) {
					clearCLIEnv(t)
					root := t.TempDir()

					installArgs := append([]string{"install", "--host", host, "--scope", "global", "--root", root, "--format", "json"}, extra...)
					code, stdout, stderr := run(t, installArgs...)
					if code != 0 {
						t.Fatalf("install exit code = %d; stderr=%q", code, stderr)
					}
					var payload preservedPayload
					if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
						t.Fatalf("parse install JSON: %v\n%s", err, stdout)
					}
					if len(payload.Results) != 1 || len(payload.Results[0].Paths) == 0 {
						t.Fatalf("install wrote no file: %+v", payload.Results)
					}
					var paths []string
					for _, p := range payload.Results[0].Paths {
						if !filepath.IsAbs(p) {
							p = filepath.Join(root, p)
						}
						paths = append(paths, p)
					}
					for _, p := range paths {
						corruptServerFile(t, p, testSpec.Name, shape)
					}
					for _, action := range []string{"install", "uninstall"} {
						assertSkippedPreserved(t, host, action, root, extra, len(paths))
					}
				})
			}
		})
	}
	if tested < 20 {
		t.Fatalf("only %d global hosts were tested; the catalog may have changed", tested)
	}
}

// corruptServerFile replaces the file at path with a body that cannot be used:
// "malformed" does not parse, and "wrong-typed" keeps the document valid but
// turns the table that holds serverName into a scalar or an array.
func corruptServerFile(t *testing.T, path, serverName, shape string) {
	t.Helper()
	isTOML := strings.HasSuffix(path, ".toml")
	if shape == "malformed" {
		if isTOML {
			writeCLIFile(t, path, "mcp_servers = [\n")
		} else {
			writeCLIFile(t, path, "{bad")
		}
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := map[string]any{}
	if isTOML {
		err = toml.Unmarshal(data, &doc)
	} else {
		err = json.Unmarshal(data, &doc)
	}
	if err != nil {
		t.Fatalf("%s is not valid before corruption: %v", path, err)
	}
	parent, key, found := findServersContainer(doc, serverName)
	if !found {
		t.Fatalf("no table in %s holds server %q", path, serverName)
	}
	var out []byte
	if isTOML {
		parent[key] = "nope"
		out, err = toml.Marshal(doc)
	} else {
		parent[key] = []any{}
		out, err = json.MarshalIndent(doc, "", "  ")
	}
	if err != nil {
		t.Fatal(err)
	}
	writeCLIFile(t, path, string(out))
}

// findServersContainer returns the map and key under which the table holding
// serverName sits, searching nested tables too.
func findServersContainer(node map[string]any, serverName string) (map[string]any, string, bool) {
	for key, value := range node {
		child, ok := value.(map[string]any)
		if !ok {
			continue
		}
		if _, has := child[serverName]; has {
			return node, key, true
		}
		if parent, k, found := findServersContainer(child, serverName); found {
			return parent, k, found
		}
	}
	return nil, "", false
}

// assertSkippedPreserved runs one install or uninstall in text and JSON and
// checks the host is skipped with at least one preserved warning per corrupted
// file, and never reported as already current or not installed.
func assertSkippedPreserved(t *testing.T, host, action, root string, extra []string, wantPreserved int) {
	t.Helper()
	args := append([]string{action, "--host", host, "--scope", "global", "--root", root}, extra...)
	wantSummary := "0 configured, 1 skipped"
	if action == "uninstall" {
		wantSummary = "0 removed, 1 skipped"
	}

	code, stdout, stderr := run(t, args...)
	if code != 0 {
		t.Fatalf("%s exit code = %d; stderr=%q", action, code, stderr)
	}
	if strings.Contains(stdout, "already current") || strings.Contains(stdout, "not installed") {
		t.Fatalf("%s reported a preserved file as current or absent:\n%s", action, stdout)
	}
	if !strings.Contains(stdout, host+": skipped: preserved existing") {
		t.Fatalf("%s text does not name the preserved file:\n%s", action, stdout)
	}
	if !strings.Contains(stdout, wantSummary) {
		t.Fatalf("%s summary %q missing from:\n%s", action, wantSummary, stdout)
	}

	jsonArgs := append(append([]string{}, args...), "--format", "json")
	code, stdout, stderr = run(t, jsonArgs...)
	if code != 0 {
		t.Fatalf("%s json exit code = %d; stderr=%q", action, code, stderr)
	}
	var payload preservedPayload
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("%s parse JSON: %v\n%s", action, err, stdout)
	}
	if len(payload.Results) != 1 {
		t.Fatalf("%s results = %d, want 1", action, len(payload.Results))
	}
	got := payload.Results[0]
	if !got.Skipped || len(got.Paths) != 0 {
		t.Fatalf("%s result = %+v, want skipped with no paths", action, got)
	}
	preserved := 0
	for _, warning := range got.Warnings {
		if strings.HasPrefix(warning, "preserved existing ") {
			preserved++
		}
	}
	if preserved < wantPreserved {
		t.Fatalf("%s preserved warnings = %d, want at least %d (one per corrupted file): %v", action, preserved, wantPreserved, got.Warnings)
	}
	if payload.Summary.Skipped != 1 || payload.Summary.Changed != 0 || payload.Summary.Unchanged != 0 {
		t.Fatalf("%s summary = %+v, want one skipped and nothing else", action, payload.Summary)
	}
}

// TestUninstallNamesEveryPreservedFileUnderAmbiguousRoot checks that when both
// the server file and the approval file are malformed, each is named, even when
// the root directory's name contains text that looks like a warning separator.
func TestUninstallNamesEveryPreservedFileUnderAmbiguousRoot(t *testing.T) {
	clearCLIEnv(t)
	root := filepath.Join(t.TempDir(), "a because b")
	serverFile := filepath.Join(root, ".mcp.json")
	approvalFile := filepath.Join(root, ".claude", "settings.local.json")
	writeCLIFile(t, serverFile, "{bad")
	writeCLIFile(t, approvalFile, "{bad")

	args := []string{"uninstall", "--host", "claude", "--scope", "project", "--root", root, "--format", "json"}
	code, stdout, stderr := run(t, args...)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, stderr)
	}
	var payload preservedPayload
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("parse JSON: %v\n%s", err, stdout)
	}
	if len(payload.Results) != 1 {
		t.Fatalf("results = %d, want 1", len(payload.Results))
	}
	got := payload.Results[0]
	if !got.Skipped || len(got.Paths) != 0 {
		t.Fatalf("result = %+v, want skipped with no paths", got)
	}
	for _, file := range []string{serverFile, approvalFile} {
		named := false
		for _, warning := range got.Warnings {
			if strings.Contains(warning, file) {
				named = true
			}
		}
		if !named {
			t.Fatalf("no warning names %s; warnings = %v", file, got.Warnings)
		}
	}
}

// TestDevinWritesNewFileWhileFormerIsMalformed checks that a run that writes the
// new Devin file is a change, even when the former file it would migrate from is
// malformed and left alone.
func TestDevinWritesNewFileWhileFormerIsMalformed(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	former := filepath.Join(root, ".devin", "config.json")
	writeCLIFile(t, former, "{broken")

	code, stdout, stderr := run(t, "install", "--host", "devin", "--scope", "global", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "devin: wrote "+filepath.Join(devinDir(), "mcp_config.json")) {
		t.Fatalf("new file was not reported as written:\n%s", stdout)
	}
	if !strings.Contains(stdout, "devin: warning: preserved existing") {
		t.Fatalf("malformed former file was not warned about:\n%s", stdout)
	}
	if !strings.Contains(stdout, "1 configured") || strings.Contains(stdout, "skipped") {
		t.Fatalf("summary should count the host as configured, not skipped:\n%s", stdout)
	}
	if data, err := os.ReadFile(former); err != nil || string(data) != "{broken" {
		t.Fatalf("malformed former file was touched: %q, %v", data, err)
	}
}

// TestUninstallPreservedServerKeepsWarningWhenApprovalIsRemoved checks that an
// uninstall which cannot edit the server file but does remove a tool approval
// is a change, and still prints the warning about the preserved server file.
func TestUninstallPreservedServerKeepsWarningWhenApprovalIsRemoved(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	writeCLIFile(t, filepath.Join(root, ".mcp.json"), "{bad")
	writeCLIFile(t, filepath.Join(root, ".claude", "settings.local.json"),
		`{"permissions":{"allow":["mcp__test-server__*"]}}`)

	args := []string{"uninstall", "--host", "claude", "--scope", "project", "--root", root}
	code, stdout, stderr := run(t, args...)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "claude: warning: preserved existing") {
		t.Fatalf("warning about the preserved server file is missing:\n%s", stdout)
	}
	if strings.Contains(stdout, "claude: skipped") {
		t.Fatalf("a run that removed an approval must not be reported as skipped:\n%s", stdout)
	}

	// The text run already removed the approval, so restore both fixtures
	// before the JSON run.
	writeCLIFile(t, filepath.Join(root, ".mcp.json"), "{bad")
	writeCLIFile(t, filepath.Join(root, ".claude", "settings.local.json"),
		`{"permissions":{"allow":["mcp__test-server__*"]}}`)
	jsonArgs := append(append([]string{}, args...), "--format", "json")
	code, stdout, stderr = run(t, jsonArgs...)
	if code != 0 {
		t.Fatalf("json exit code = %d, want 0; stderr=%q", code, stderr)
	}
	var payload preservedPayload
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("parse JSON: %v\n%s", err, stdout)
	}
	if len(payload.Results) != 1 {
		t.Fatalf("results = %d, want 1", len(payload.Results))
	}
	got := payload.Results[0]
	if got.Skipped || len(got.Paths) == 0 {
		t.Fatalf("result = %+v, want a changed result with paths", got)
	}
	if len(got.Warnings) == 0 || !strings.HasPrefix(got.Warnings[0], "preserved existing") {
		t.Fatalf("warnings = %v, want the preserved-existing warning", got.Warnings)
	}
	if payload.Summary.Skipped != 0 || payload.Summary.Changed != 1 {
		t.Fatalf("summary = %+v, want one changed host", payload.Summary)
	}
}

package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/phillarmonic/mcpinstall/platform/catalog"
)

func TestInstallRequiresHost(t *testing.T) {
	code, _, stderr := run(t, "install")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "--host") {
		t.Fatalf("stderr does not mention --host: %q", stderr)
	}
}

func TestInstallRejectsUnsupportedHost(t *testing.T) {
	code, _, stderr := run(t, "install", "--host", "vim", "--root", t.TempDir())
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "unsupported host") {
		t.Fatalf("stderr = %q", stderr)
	}
	if !strings.Contains(stderr, "all") {
		t.Fatalf("stderr does not advertise the all selector: %q", stderr)
	}
}

func TestInstallAllFillsInEveryProjectHost(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "all", "--root", root)
	// Global-only hosts are skipped with a reason, so one host that has no
	// project-scope file does not fail the whole run.
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "gemini: skipped: no project-level configuration") {
		t.Fatalf("stdout does not report the skip with a reason: %q", stdout)
	}
	if !strings.Contains(stdout, "copilot-jetbrains: wrote "+filepath.Join(".github", "mcp.json")) {
		t.Fatalf("stdout does not report the JetBrains project file: %q", stdout)
	}
	if strings.Contains(stdout, "copilot-jetbrains: skipped") {
		t.Fatalf("Copilot for JetBrains supports project scope but was skipped: %q", stdout)
	}
	for _, relative := range []string{
		".mcp.json",
		filepath.Join(".github", "mcp.json"),
		filepath.Join(".codex", "config.toml"),
		filepath.Join(".vscode", "mcp.json"),
		filepath.Join(".cursor", "mcp.json"),
		filepath.Join(".grok", "config.toml"),
	} {
		if _, err := os.Stat(filepath.Join(root, relative)); err != nil {
			t.Fatalf("expected %s: %v", relative, err)
		}
	}
}

func TestInstallAllProjectScopeReportsSkippedHostsInJSON(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "all", "--scope", "project", "--root", root, "--format", "json")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	var payload struct {
		Results []struct {
			Host     string   `json:"host"`
			Error    string   `json:"error"`
			Paths    []string `json:"paths"`
			Warnings []string `json:"warnings"`
			Skipped  bool     `json:"skipped"`
		} `json:"results"`
		Summary struct {
			Changed   int `json:"changed"`
			Differing int `json:"differing"`
			Unchanged int `json:"unchanged"`
			Skipped   int `json:"skipped"`
			Failed    int `json:"failed"`
		} `json:"summary"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("parse JSON: %v\n%s", err, stdout)
	}
	counted := 0
	foundSkip := false
	foundJetBrains := false
	for _, result := range payload.Results {
		switch {
		case result.Error != "":
			counted++
		case result.Skipped:
			counted++
			foundSkip = true
			if len(result.Paths) != 0 {
				t.Fatalf("skipped host %s reported paths: %v", result.Host, result.Paths)
			}
			if len(result.Warnings) == 0 || !strings.Contains(strings.Join(result.Warnings, " "), "no project-level configuration") {
				t.Fatalf("skipped host %s has no reason: %+v", result.Host, result)
			}
		case len(result.Paths) > 0:
			counted++
			if result.Host == "copilot-jetbrains" {
				foundJetBrains = true
				if len(result.Paths) != 1 || result.Paths[0] != filepath.Join(".github", "mcp.json") {
					t.Fatalf("copilot-jetbrains paths = %v, want [.github/mcp.json]", result.Paths)
				}
			}
		default:
			counted++
		}
	}
	if !foundSkip {
		t.Fatalf("no host was reported as skipped: %+v", payload.Results)
	}
	if !foundJetBrains {
		t.Fatalf("copilot-jetbrains was not reported as writing .github/mcp.json: %+v", payload.Results)
	}
	if counted != len(payload.Results) {
		t.Fatalf("counted %d results, have %d", counted, len(payload.Results))
	}
	if total := payload.Summary.Changed + payload.Summary.Differing + payload.Summary.Unchanged + payload.Summary.Skipped + payload.Summary.Failed; total != len(payload.Results) {
		t.Fatalf("summary counts %d hosts, want %d: %+v", total, len(payload.Results), payload.Summary)
	}
	if payload.Summary.Skipped == 0 {
		t.Fatalf("summary did not count any skipped hosts: %+v", payload.Summary)
	}
}

func TestCopilotJetBrainsProjectInstallAndUninstallRoundTrip(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, ".github", "mcp.json")

	code, stdout, stderr := run(t, "install", "--host", "copilot-jetbrains", "--scope", "project", "--root", root)
	if code != 0 {
		t.Fatalf("install: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "copilot-jetbrains: wrote "+filepath.Join(".github", "mcp.json")) {
		t.Fatalf("install stdout = %q", stdout)
	}
	servers, ok := decodeObject(t, path)["servers"].(map[string]any)
	if !ok {
		t.Fatalf("%s has no servers object", path)
	}
	if _, ok := servers[testSpec.Name].(map[string]any); !ok {
		t.Fatalf("servers = %#v, want %s", servers, testSpec.Name)
	}

	code, stdout, stderr = run(t, "uninstall", "--host", "copilot-jetbrains", "--scope", "project", "--root", root)
	if code != 0 {
		t.Fatalf("uninstall: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("emptied project configuration survived uninstall: %v", err)
	}
}

func TestCursorAndGrokDesktopAliasesWriteSameEntry(t *testing.T) {
	clearCLIEnv(t)
	cursorRoot := t.TempDir()
	aliasRoot := t.TempDir()

	if code, stdout, stderr := run(t, "install", "--host", "cursor", "--root", cursorRoot); code != 0 {
		t.Fatalf("cursor install: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if code, stdout, stderr := run(t, "install", "--host", "grok-desktop", "--root", aliasRoot); code != 0 {
		t.Fatalf("grok-desktop install: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	cursorEntry := decodeObject(t, filepath.Join(cursorRoot, ".cursor", "mcp.json"))
	aliasEntry := decodeObject(t, filepath.Join(aliasRoot, ".cursor", "mcp.json"))
	if !reflect.DeepEqual(cursorEntry, aliasEntry) {
		t.Fatalf("cursor entry = %#v, grok-desktop entry = %#v", cursorEntry, aliasEntry)
	}
}

func TestGrokBuildProjectInstallAndUninstallRoundTrip(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, ".grok", "config.toml")

	code, stdout, stderr := run(t, "install", "--host", "grok-build", "--scope", "project", "--root", root)
	if code != 0 {
		t.Fatalf("install: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "grok: wrote "+filepath.Join(".grok", "config.toml")) {
		t.Fatalf("install stdout = %q", stdout)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse %s: %v\n%s", path, err, data)
	}
	servers, ok := doc["mcp_servers"].(map[string]any)
	if !ok {
		t.Fatalf("mcp_servers = %#v", doc["mcp_servers"])
	}
	entry, ok := servers[testSpec.Name].(map[string]any)
	if !ok {
		t.Fatalf("entry %q missing: %#v", testSpec.Name, servers)
	}
	if entry["command"] != testSpec.Command || entry["enabled"] != true {
		t.Fatalf("entry = %#v", entry)
	}

	code, stdout, stderr = run(t, "uninstall", "--host", "grok-build", "--scope", "project", "--root", root)
	if code != 0 {
		t.Fatalf("uninstall: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("emptied project configuration survived uninstall: %v", err)
	}
}

func TestInstallWithRelativeRootPrintsRelativePaths(t *testing.T) {
	clearCLIEnv(t)
	// Windows cannot make a path relative across drives, and the checkout and the
	// temporary directory can be on different ones.
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if mkdirErr := os.Mkdir(filepath.Join(root, ".git"), 0o750); mkdirErr != nil {
		t.Fatal(mkdirErr)
	}
	relRoot, err := filepath.Rel(cwd, root)
	if err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := run(t, "install", "--host", "swival", "--root", relRoot)
	if code != 0 {
		t.Fatalf("exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	want := "swival: wrote " + filepath.Join(".swival", "mcp.json")
	if !strings.Contains(stdout, want) {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if strings.Contains(stdout, filepath.Join(root, ".swival", "mcp.json")) {
		t.Fatalf("stdout printed an absolute path inside the root: %q", stdout)
	}
}

func TestInstallAllGlobalScopeStaysInsideTheRoot(t *testing.T) {
	// These would otherwise point the user-level hosts at the developer's real
	// configuration, which is the failure this test exists to catch.
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("APPDATA", "")
	for _, name := range []string{
		"CLAUDE_CONFIG_DIR", "CODEX_HOME", "GROK_HOME", "KIMI_CODE_HOME",
		"KIRO_HOME", "COPILOT_HOME", "PRIME_AGENT_CODING_AGENT_DIR",
		"PI_CODING_AGENT_DIR", "OMP_PROFILE", "PI_PROFILE", "PI_CONFIG_DIR",
	} {
		t.Setenv(name, "")
	}

	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "all", "--scope", "global", "--format", "json", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}

	var written []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			written = append(written, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// A host writes at most one file, and a global-only run cannot write the
	// project-only host (swival) or a stdio entry for the HTTP-only host
	// (zcode), so the count is bounded by the catalog rather than equal to it.
	if len(written) == 0 || len(written) > len(catalog.Names()) {
		t.Fatalf("wrote %d files under the root, want at most one per host: %v", len(written), written)
	}
	zed := filepath.Join(".config", "zed", "settings.json")
	if runtime.GOOS == "windows" {
		zed = filepath.Join("AppData", "Roaming", "Zed", "settings.json")
	}
	for _, relative := range []string{
		filepath.Join(".gemini", "settings.json"),
		filepath.Join(".openclaw", "config.json"),
		filepath.Join(".grok", "config.toml"),
		zed,
	} {
		if _, err := os.Stat(filepath.Join(root, relative)); err != nil {
			t.Fatalf("expected %s: %v", relative, err)
		}
	}
}

func TestInstallHTTPFlagsWriteTheRemoteEntry(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := run(t,
		"install", "--host", "gemini", "--scope", "global", "--root", root,
		"--url", "https://example.test/mcp", "--header", "Authorization=Bearer token",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}

	data, err := os.ReadFile(filepath.Join(root, ".gemini", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	servers, ok := cfg["mcpServers"].(map[string]any)
	if !ok {
		t.Fatalf("mcpServers missing: %#v", cfg)
	}
	entry, ok := servers[testSpec.Name].(map[string]any)
	if !ok {
		t.Fatalf("entry missing: %#v", servers)
	}
	if entry["httpUrl"] != "https://example.test/mcp" {
		t.Fatalf("httpUrl = %v", entry["httpUrl"])
	}
	headers, ok := entry["headers"].(map[string]any)
	if !ok || headers["Authorization"] != "Bearer token" {
		t.Fatalf("headers = %#v", entry["headers"])
	}
}

func TestInstallHTTPTransportReachesTheHTTPOnlyHost(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := run(t,
		"install", "--host", "zcode", "--scope", "global", "--root", root,
		"--transport", "http", "--url", "https://example.test/mcp",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, ".zcode", "cli", "config.json")); err != nil {
		t.Fatalf("expected the ZCode config: %v", err)
	}
}

func TestInstallRejectsUnsupportedScope(t *testing.T) {
	code, _, stderr := run(t, "install", "--host", "claude", "--scope", "galaxy", "--root", t.TempDir())
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "unsupported scope") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestInstallRejectsUnsupportedFormat(t *testing.T) {
	code, _, stderr := run(t, "install", "--host", "claude", "--format", "xml", "--root", t.TempDir())
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "unsupported format") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestInstallWritesRequestedHosts(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "claude,cursor", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "claude: wrote .mcp.json") {
		t.Fatalf("stdout = %q", stdout)
	}
	if !strings.Contains(stdout, "cursor: wrote "+filepath.Join(".cursor", "mcp.json")) {
		t.Fatalf("stdout = %q", stdout)
	}
	for _, relative := range []string{".mcp.json", filepath.Join(".cursor", "mcp.json")} {
		if _, err := os.Stat(filepath.Join(root, relative)); err != nil {
			t.Fatalf("expected %s: %v", relative, err)
		}
	}
}

func TestInstallDryRunReportsWithoutWriting(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "claude", "--dry-run", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "claude: would write .mcp.json") {
		t.Fatalf("stdout = %q", stdout)
	}
	if !strings.Contains(stdout, "1 would change") {
		t.Fatalf("summary does not describe a dry run: %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatal("dry run wrote a configuration file")
	}
}

func TestInstallDifferentEntryReportsForceWithoutLeakingHeaders(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	path := filepath.Join(root, ".mcp.json")
	secret := "Bearer super-secret-token"
	original := `{"mcpServers":{"test-server":{"command":"/old/server","args":[],"headers":{"Authorization":"` + secret + `"}}}}`
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := run(t, "install", "--host", "claude", "--root", root, "--command", "/new/server")
	if code != 0 {
		t.Fatalf("exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	for _, want := range []string{"kept a different existing entry", "--force"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("text output does not mention %q: %q", want, stdout)
		}
	}
	for _, leaked := range []string{"already current", secret, "Bearer", "/old/server"} {
		if strings.Contains(stdout+stderr, leaked) {
			t.Fatalf("text output leaked or misreported %q: stdout=%q stderr=%q", leaked, stdout, stderr)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != original {
		t.Fatalf("differing entry changed: %q, %v", got, err)
	}

	code, stdout, stderr = run(t, "install", "--host", "claude", "--root", root, "--command", "/new/server", "--format", "json")
	if code != 0 {
		t.Fatalf("json exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	for _, leaked := range []string{secret, "Bearer", "/old/server"} {
		if strings.Contains(stdout+stderr, leaked) {
			t.Fatalf("JSON output leaked existing entry content %q: %q", leaked, stdout)
		}
	}
	var payload struct {
		Results []struct {
			Host      string   `json:"host"`
			Paths     []string `json:"paths"`
			Warnings  []string `json:"warnings"`
			Differing bool     `json:"differing"`
		} `json:"results"`
	}
	if unmarshalErr := json.Unmarshal([]byte(stdout), &payload); unmarshalErr != nil {
		t.Fatalf("parse JSON: %v\n%s", unmarshalErr, stdout)
	}
	if len(payload.Results) != 1 {
		t.Fatalf("results = %+v", payload.Results)
	}
	result := payload.Results[0]
	if result.Host != "claude" || !result.Differing || len(result.Paths) != 0 {
		t.Fatalf("result = %+v, want differing claude with no written paths", result)
	}
	joinedWarnings := strings.Join(result.Warnings, "\n")
	for _, want := range []string{"different existing entry", "--force"} {
		if !strings.Contains(joinedWarnings, want) {
			t.Fatalf("warnings = %q, want %q", joinedWarnings, want)
		}
	}

	code, stdout, stderr = run(t, "install", "--host", "claude", "--root", root, "--command", "/new/server", "--force")
	if code != 0 {
		t.Fatalf("forced install exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "claude: wrote .mcp.json") {
		t.Fatalf("forced install output = %q", stdout)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/new/server") {
		t.Fatalf("forced install did not replace the entry: %s", data)
	}
}

func TestInstallSecondRunReportsAlreadyCurrent(t *testing.T) {
	root := t.TempDir()

	if code, _, stderr := run(t, "install", "--host", "claude", "--root", root); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	code, stdout, stderr := run(t, "install", "--host", "claude", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "already current") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestJSONFormatIsMachineReadable(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "claude,codex", "--format", "json", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}

	payload := map[string]any{}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if payload["action"] != "install" || payload["scope"] != "project" {
		t.Fatalf("unexpected envelope: %#v", payload)
	}
	results, ok := payload["results"].([]any)
	if !ok || len(results) != 2 {
		t.Fatalf("results = %#v", payload["results"])
	}
}

func TestCommandOverrideReachesEveryHost(t *testing.T) {
	root := t.TempDir()

	code, _, stderr := run(t, "install", "--host", "claude", "--command", "/opt/bin/kit", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}

	data, err := os.ReadFile(filepath.Join(root, ".mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/opt/bin/kit") {
		t.Fatalf("command override was not written: %s", data)
	}
}

func TestInstallAcceptsChatGPTAsCodex(t *testing.T) {
	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "chatgpt", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "codex: wrote "+filepath.Join(".codex", "config.toml")) {
		t.Fatalf("stdout = %q", stdout)
	}
}

// OpenCode defaults to V2: entries live under mcp.servers, the command is one
// array, and its user-level default filename differs from its project one. Both
// scopes are exercised here because the CLI is the only surface that resolves
// them.
func TestOpenCodeInstallAndUninstallRoundTrip(t *testing.T) {
	// OpenCode's user-level directory follows XDG_CONFIG_HOME, so clear it to
	// keep the run inside the temporary root.
	t.Setenv("XDG_CONFIG_HOME", "")
	root := t.TempDir()

	t.Run("project", func(t *testing.T) {
		path := filepath.Join(root, "opencode.json")
		if code, _, stderr := run(t, "install", "--host", "opencode", "--root", root); code != 0 {
			t.Fatalf("install: code=%d stderr=%q", code, stderr)
		}
		cfg := decodeObject(t, path)
		mcp, ok := cfg["mcp"].(map[string]any)
		if !ok {
			t.Fatalf("no mcp table in %s: %#v", path, cfg)
		}
		servers, ok := mcp["servers"].(map[string]any)
		if !ok {
			t.Fatalf("no mcp.servers table in %s: %#v", path, cfg)
		}
		entry, ok := servers["test-server"].(map[string]any)
		if !ok {
			t.Fatalf("no test-server entry: %#v", servers)
		}
		if _, legacy := mcp["test-server"]; legacy {
			t.Fatalf("V2 install also wrote a V1 entry: %#v", mcp)
		}
		if entry["type"] != "local" {
			t.Errorf("type = %v, want local", entry["type"])
		}
		command, ok := entry["command"].([]any)
		if !ok || len(command) != 1 || command[0] != "test-command" {
			t.Errorf("command = %#v, want [test-command]", entry["command"])
		}

		if code, _, stderr := run(t, "uninstall", "--host", "opencode", "--root", root); code != 0 {
			t.Fatalf("uninstall: code=%d stderr=%q", code, stderr)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("emptied configuration survived uninstall: %v", err)
		}
	})

	t.Run("global", func(t *testing.T) {
		path := filepath.Join(root, ".config", "opencode", "opencode.jsonc")
		args := []string{"--host", "opencode", "--scope", "global", "--root", root}
		if code, _, stderr := run(t, append([]string{"install"}, args...)...); code != 0 {
			t.Fatalf("install: code=%d stderr=%q", code, stderr)
		}
		mcp, ok := decodeObject(t, path)["mcp"].(map[string]any)
		if !ok {
			t.Fatalf("no mcp table in %s", path)
		}
		servers, ok := mcp["servers"].(map[string]any)
		if !ok || servers["test-server"] == nil {
			t.Fatalf("no V2 test-server entry in %s", path)
		}
		if _, legacy := mcp["test-server"]; legacy {
			t.Fatalf("V2 install also wrote a V1 entry in %s", path)
		}

		if code, _, stderr := run(t, append([]string{"uninstall"}, args...)...); code != 0 {
			t.Fatalf("uninstall: code=%d stderr=%q", code, stderr)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("emptied configuration survived uninstall: %v", err)
		}
	})
}

func TestOpenCodeAliasesAndExplicitV1(t *testing.T) {
	clearCLIEnv(t)
	for _, tc := range []struct {
		host string
		v1   bool
	}{
		{host: "opencode"},
		{host: "open-code"},
		{host: "opencode2"},
		{host: "opencode-v2"},
		{host: "opencode1", v1: true},
		{host: "opencode-v1", v1: true},
	} {
		t.Run(tc.host, func(t *testing.T) {
			root := t.TempDir()
			if code, _, stderr := run(t, "install", "--host", tc.host, "--root", root); code != 0 {
				t.Fatalf("install: code=%d stderr=%q", code, stderr)
			}
			mcp, ok := decodeObject(t, filepath.Join(root, "opencode.json"))["mcp"].(map[string]any)
			if !ok {
				t.Fatal("no mcp object")
			}
			if tc.v1 {
				entry, found := mcp["test-server"].(map[string]any)
				if !found || entry["enabled"] != true {
					t.Fatalf("V1 entry = %#v", mcp)
				}
				if _, nested := mcp["servers"]; nested {
					t.Fatalf("V1 install wrote mcp.servers: %#v", mcp)
				}
				return
			}
			servers, found := mcp["servers"].(map[string]any)
			if !found || servers["test-server"] == nil {
				t.Fatalf("V2 entry missing: %#v", mcp)
			}
			if _, legacy := mcp["test-server"]; legacy {
				t.Fatalf("V2 install wrote a V1 entry too: %#v", mcp)
			}
		})
	}
}

func TestOpenCodeInstallAllWritesOnlyV2AndUninstallRemovesBothShapes(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	if code, _, stderr := run(t, "install", "--host", "all", "--root", root); code != 0 {
		t.Fatalf("install all: code=%d stderr=%q", code, stderr)
	}
	path := filepath.Join(root, "opencode.json")
	mcp, ok := decodeObject(t, path)["mcp"].(map[string]any)
	if !ok {
		t.Fatalf("no mcp object in %s", path)
	}
	servers, ok := mcp["servers"].(map[string]any)
	if !ok || servers[testSpec.Name] == nil {
		t.Fatalf("all did not write the V2 entry: %#v", mcp)
	}
	if _, legacy := mcp[testSpec.Name]; legacy {
		t.Fatalf("all also wrote the V1 entry: %#v", mcp)
	}

	// An old V1 entry alongside the V2 one must also be removed by a default
	// uninstall, whichever host name wrote it.
	mcp[testSpec.Name] = map[string]any{"type": "local", "command": []any{"old"}, "enabled": true}
	data, err := json.MarshalIndent(map[string]any{"mcp": mcp}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := run(t, "uninstall", "--host", "opencode", "--root", root); code != 0 {
		t.Fatalf("uninstall: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("configuration survived uninstall: %v", err)
	}
}

func TestOpenCodeCLIUninstallRemovesV1EntryWrittenByOpencode1(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()
	if code, _, stderr := run(t, "install", "--host", "opencode1", "--root", root); code != 0 {
		t.Fatalf("install V1: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr := run(t, "uninstall", "--host", "opencode", "--root", root); code != 0 {
		t.Fatalf("uninstall V2 host: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "opencode.json")); !os.IsNotExist(err) {
		t.Fatalf("V1 configuration survived V2 uninstall: %v", err)
	}
}

func TestInstallOpenCodeV2NativeToolMode(t *testing.T) {
	clearCLIEnv(t)
	root := t.TempDir()

	code, stdout, stderr := run(t, "install", "--host", "opencode2", "--scope", "global", "--tool-mode", "native", "--root", root)
	if code != 0 {
		t.Fatalf("exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}

	path := filepath.Join(root, ".config", "opencode", "opencode.jsonc")
	mcp, ok := decodeObject(t, path)["mcp"].(map[string]any)
	if !ok {
		t.Fatalf("no mcp object in %s", path)
	}
	servers, ok := mcp["servers"].(map[string]any)
	if !ok {
		t.Fatalf("no mcp.servers object in %s", path)
	}
	entry, ok := servers[testSpec.Name].(map[string]any)
	if !ok {
		t.Fatalf("no %s entry in %s", testSpec.Name, path)
	}
	if entry["codemode"] != false {
		t.Fatalf("codemode = %v, want false", entry["codemode"])
	}
}

func TestInstallRejectsAnUnknownToolMode(t *testing.T) {
	code, _, stderr := run(t, "install", "--host", "opencode2", "--tool-mode", "magic", "--root", t.TempDir())
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "unsupported tool mode") {
		t.Fatalf("stderr = %q", stderr)
	}
}

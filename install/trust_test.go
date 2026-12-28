package install

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
)

func readJSONMap(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]any{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("%s is not valid JSON: %v", path, err)
	}
	return out
}

func physicalPath(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

// devinDir is where Devin CLI keeps its settings below the home directory.
func devinDir() string {
	if runtime.GOOS == "windows" {
		return filepath.Join("AppData", "Roaming", "devin")
	}
	return filepath.Join(".config", "devin")
}

func clearTrustEnv(t *testing.T) {
	t.Helper()
	// Copilot CLI project scope resolves the real home directory.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{
		"XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA",
		"CLAUDE_CONFIG_DIR", "CODEX_HOME", "GROK_HOME", "KIMI_CODE_HOME",
		"KIRO_HOME", "COPILOT_HOME", "PRIME_AGENT_CODING_AGENT_DIR",
		"PI_CODING_AGENT_DIR", "OMP_PROFILE", "PI_PROFILE", "PI_CONFIG_DIR",
	} {
		t.Setenv(name, "")
	}
}

func TestRunTrustCopilotCLIProjectScopeUsesGitRootLocation(t *testing.T) {
	clearTrustEnv(t)
	copilotHome := t.TempDir()
	t.Setenv("COPILOT_HOME", copilotHome)

	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o750); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(repo, "sub", "dir")
	if err := os.MkdirAll(nested, 0o750); err != nil {
		t.Fatal(err)
	}

	results, err := RunTrust(TrustRequest{
		Spec:  testSpec,
		Hosts: []string{"copilot-cli"},
		Scope: platform.ScopeProject,
		Root:  nested,
	}, false)
	if err != nil {
		t.Fatalf("trust: %v", err)
	}
	if len(results) != 1 || results[0].Error != "" || len(results[0].Paths) == 0 {
		t.Fatalf("results = %+v", results)
	}

	cfg := readJSONMap(t, filepath.Join(copilotHome, "permissions-config.json"))
	locations := nestedMap(t, cfg, "locations")
	// The location key is the physical directory, as Copilot CLI sees it.
	if _, ok := locations[physicalPath(t, repo)]; !ok {
		t.Fatalf("location key %q missing, have %v", repo, locations)
	}
	if _, ok := locations[nested]; ok {
		t.Fatalf("nested directory was used as location key: %v", locations)
	}
}

func readTOMLMap(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]any{}
	if err := toml.Unmarshal(data, &out); err != nil {
		t.Fatalf("%s is not valid TOML: %v", path, err)
	}
	return out
}

func nestedMap(t *testing.T, value any, keys ...string) map[string]any {
	t.Helper()
	current, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("nested %v is %T, want map", keys, value)
	}
	for _, key := range keys {
		next, ok := current[key].(map[string]any)
		if !ok {
			t.Fatalf("nested %v at %q is %T, want map", keys, key, current[key])
		}
		current = next
	}
	return current
}

func containsAny(list any, want string) bool {
	items, ok := list.([]any)
	if !ok {
		return false
	}
	for _, item := range items {
		if text, ok := item.(string); ok && text == want {
			return true
		}
	}
	return false
}

func TestRunTrustGlobalRoundTrip(t *testing.T) {
	clearTrustEnv(t)
	root := t.TempDir()
	all, err := catalog.ResolveList("all", "")
	if err != nil {
		t.Fatal(err)
	}

	if _, installErr := Run(Request{Spec: testSpec, Hosts: all, Scope: platform.ScopeGlobal, Root: root}, false); installErr != nil {
		t.Fatalf("install: %v", installErr)
	}

	results, err := RunTrust(TrustRequest{Spec: testSpec, Hosts: all, Scope: platform.ScopeGlobal, Root: root}, false)
	if err != nil {
		t.Fatalf("trust: %v", err)
	}
	for _, result := range results {
		if result.Error != "" {
			t.Fatalf("%s trust error: %s", result.Host, result.Error)
		}
	}

	// Codex install already writes default_tools_approval_mode = "approve",
	// so its trust run is a quiet no-op.
	for _, result := range results {
		if result.Host == "codex" && len(result.Paths) != 0 {
			t.Fatalf("codex trust changed an already trusted entry: %v", result.Paths)
		}
	}

	claude := readJSONMap(t, filepath.Join(root, ".claude", "settings.json"))
	perms := nestedMap(t, claude, "permissions")
	if !containsAny(perms["allow"], "mcp__test-server__*") {
		t.Fatalf("claude allow = %v", perms["allow"])
	}

	cursor := readJSONMap(t, filepath.Join(root, ".cursor", "permissions.json"))
	if !containsAny(cursor["mcpAllowlist"], "test-server:*") {
		t.Fatalf("cursor allowlist = %v", cursor["mcpAllowlist"])
	}

	codex := readTOMLMap(t, filepath.Join(root, ".codex", "config.toml"))
	codexServer := nestedMap(t, codex, "mcp_servers", testSpec.Name)
	if codexServer["default_tools_approval_mode"] != "approve" {
		t.Fatalf("codex approval mode = %v", codexServer["default_tools_approval_mode"])
	}

	opencode := readJSONMap(t, filepath.Join(root, ".config", "opencode", "opencode.jsonc"))
	rules, ok := opencode["permissions"].([]any)
	if !ok || len(rules) == 0 {
		t.Fatalf("opencode permissions = %v", opencode["permissions"])
	}
	foundRule := false
	for _, raw := range rules {
		rule, _ := raw.(map[string]any)
		if rule["action"] == "test-server_*" && rule["resource"] == "*" && rule["effect"] == "allow" {
			foundRule = true
		}
	}
	if !foundRule {
		t.Fatalf("opencode allow rule missing: %v", rules)
	}

	gemini := readJSONMap(t, filepath.Join(root, ".gemini", "settings.json"))
	geminiServer := nestedMap(t, gemini, "mcpServers", testSpec.Name)
	if geminiServer["trust"] != true {
		t.Fatalf("gemini trust = %v", geminiServer["trust"])
	}

	openclaw := readJSONMap(t, filepath.Join(root, ".openclaw", "config.json"))
	openclawServer := nestedMap(t, openclaw, "mcp", "servers", testSpec.Name)
	if nestedMap(t, openclawServer, "codex")["defaultToolsApprovalMode"] != "approve" {
		t.Fatalf("openclaw codex mode = %v", openclawServer["codex"])
	}

	antigravity := readJSONMap(t, filepath.Join(root, ".gemini", "antigravity-cli", "settings.json"))
	if !containsAny(nestedMap(t, antigravity, "permissions")["allow"], "mcp(test-server/*)") {
		t.Fatalf("antigravity allow = %v", antigravity)
	}

	devin := readJSONMap(t, filepath.Join(root, devinDir(), "config.json"))
	if !containsAny(nestedMap(t, devin, "permissions")["allow"], "mcp__test-server__*") {
		t.Fatalf("devin allow = %v", devin)
	}

	grok := readTOMLMap(t, filepath.Join(root, ".grok", "config.toml"))
	if !containsAny(nestedMap(t, grok, "permission")["allow"], "MCPTool(test-server__*)") {
		t.Fatalf("grok allow = %v", grok)
	}

	kimi := readTOMLMap(t, filepath.Join(root, ".kimi-code", "config.toml"))
	kimiRules, ok := nestedMap(t, kimi, "permission")["rules"].([]any)
	if !ok || len(kimiRules) == 0 {
		t.Fatalf("kimi rules = %v", kimi)
	}
	kimiRule, _ := kimiRules[0].(map[string]any)
	if kimiRule["decision"] != "allow" || kimiRule["pattern"] != "mcp__test-server__*" {
		t.Fatalf("kimi rule = %v", kimiRule)
	}

	commandCode := readJSONMap(t, filepath.Join(root, ".commandcode", "settings.json"))
	if !containsAny(nestedMap(t, commandCode, "permissions")["allow"], "mcp__test-server__*") {
		t.Fatalf("command-code allow = %v", commandCode)
	}

	copilot := readJSONMap(t, filepath.Join(root, ".copilot", "permissions-config.json"))
	locations := nestedMap(t, copilot, "locations")
	location, ok := locations[physicalPath(t, root)].(map[string]any)
	if !ok {
		t.Fatalf("copilot location %q missing: %v", root, locations)
	}
	approvals, ok := location["tool_approvals"].([]any)
	if !ok || len(approvals) != 1 {
		t.Fatalf("copilot approvals = %v", location["tool_approvals"])
	}
	approval, _ := approvals[0].(map[string]any)
	if approval["kind"] != "mcp" || approval["serverName"] != testSpec.Name || approval["toolName"] != nil {
		t.Fatalf("copilot approval = %v", approval)
	}

	again, err := RunTrust(TrustRequest{Spec: testSpec, Hosts: all, Scope: platform.ScopeGlobal, Root: root}, false)
	if err != nil {
		t.Fatalf("second trust: %v", err)
	}
	for _, result := range again {
		if result.Error != "" {
			t.Fatalf("%s second trust error: %s", result.Host, result.Error)
		}
		if len(result.Paths) != 0 && !result.Skipped {
			t.Fatalf("%s changed on repeat trust: %v", result.Host, result.Paths)
		}
	}

	removed, err := RunTrust(TrustRequest{Spec: testSpec, Hosts: all, Scope: platform.ScopeGlobal, Root: root}, true)
	if err != nil {
		t.Fatalf("untrust: %v", err)
	}
	for _, result := range removed {
		if result.Error != "" {
			t.Fatalf("%s untrust error: %s", result.Host, result.Error)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".claude", "settings.json")); !os.IsNotExist(err) {
		t.Fatalf("claude settings file should be gone after untrust: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".cursor", "permissions.json")); !os.IsNotExist(err) {
		t.Fatalf("cursor permissions file should be gone after untrust: %v", err)
	}
	afterGemini := readJSONMap(t, filepath.Join(root, ".gemini", "settings.json"))
	if _, exists := nestedMap(t, afterGemini, "mcpServers", testSpec.Name)["trust"]; exists {
		t.Fatalf("gemini trust survived untrust: %v", afterGemini)
	}
	afterCodex := readTOMLMap(t, filepath.Join(root, ".codex", "config.toml"))
	if _, exists := nestedMap(t, afterCodex, "mcp_servers", testSpec.Name)["default_tools_approval_mode"]; exists {
		t.Fatalf("codex approval mode survived untrust: %v", afterCodex)
	}
	afterOpenCode := readJSONMap(t, filepath.Join(root, ".config", "opencode", "opencode.jsonc"))
	if _, exists := afterOpenCode["permissions"]; exists {
		t.Fatalf("opencode permissions survived untrust: %v", afterOpenCode)
	}
}

func TestRunTrustProjectScopeAndSkipReasons(t *testing.T) {
	clearTrustEnv(t)
	root := t.TempDir()
	projectHosts := []string{"claude", "cursor", "codex", "opencode", "opencode1", "grok"}
	if _, err := Run(Request{Spec: testSpec, Hosts: projectHosts, Scope: platform.ScopeProject, Root: root}, false); err != nil {
		t.Fatalf("install: %v", err)
	}
	results, err := RunTrust(TrustRequest{Spec: testSpec, Hosts: projectHosts, Scope: platform.ScopeProject, Root: root}, false)
	if err != nil {
		t.Fatalf("trust: %v", err)
	}
	for _, result := range results {
		if result.Error != "" {
			t.Fatalf("%s error: %s", result.Host, result.Error)
		}
	}

	claude := readJSONMap(t, filepath.Join(root, ".claude", "settings.local.json"))
	if !containsAny(claude["enabledMcpjsonServers"], testSpec.Name) {
		t.Fatalf("claude project server approval missing: %v", claude)
	}
	if !containsAny(nestedMap(t, claude, "permissions")["allow"], "mcp__test-server__*") {
		t.Fatalf("claude project allow missing: %v", claude)
	}

	opencodeV1 := readJSONMap(t, filepath.Join(root, "opencode.json"))
	perms := nestedMap(t, opencodeV1, "permission")
	if perms["test-server_*"] != "allow" {
		t.Fatalf("opencode1 permission = %v", perms)
	}

	// Explicitly selected hosts that only offer GUI or per-tool approvals are
	// skipped with their researched reason, not treated as failures.
	skipHosts := []string{"zed", "droid", "ibm-bob", "copilot", "copilot-jetbrains", "claude-desktop", "swival", "prime-agent"}
	skipped, err := RunTrust(TrustRequest{Spec: testSpec, Hosts: skipHosts, Scope: platform.ScopeGlobal, Root: root}, false)
	if err != nil {
		t.Fatalf("skip run: %v", err)
	}
	for _, result := range skipped {
		if result.Error != "" {
			t.Fatalf("%s error: %s", result.Host, result.Error)
		}
		if !result.Skipped {
			t.Fatalf("%s should be skipped: %+v", result.Host, result)
		}
		if len(result.Warnings) != 1 || !strings.HasPrefix(result.Warnings[0], "skipped: ") {
			t.Fatalf("%s warnings = %v", result.Host, result.Warnings)
		}
	}

	if _, err := RunTrust(TrustRequest{Spec: testSpec, Hosts: projectHosts, Scope: platform.ScopeProject, Root: root}, true); err != nil {
		t.Fatalf("untrust: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude", "settings.local.json")); !os.IsNotExist(err) {
		t.Fatalf("claude project settings should be gone after untrust: %v", err)
	}
	afterV1 := readJSONMap(t, filepath.Join(root, "opencode.json"))
	if _, exists := afterV1["permission"]; exists {
		t.Fatalf("opencode1 permission survived untrust: %v", afterV1)
	}
}

func TestRunTrustPreservesMalformedFile(t *testing.T) {
	clearTrustEnv(t)
	root := t.TempDir()
	geminiDir := filepath.Join(root, ".gemini")
	if err := os.MkdirAll(geminiDir, 0o750); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(geminiDir, "settings.json")
	const bad = "{ not json"
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	results, err := RunTrust(TrustRequest{
		Spec:  testSpec,
		Hosts: []string{"gemini"},
		Scope: platform.ScopeGlobal,
		Root:  root,
	}, false)
	if err != nil {
		t.Fatalf("trust: %v", err)
	}
	if len(results) != 1 || len(results[0].Warnings) != 1 || !strings.Contains(results[0].Warnings[0], "preserved existing") {
		t.Fatalf("result = %+v", results)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != bad {
		t.Fatalf("malformed file was changed: %q", data)
	}
}

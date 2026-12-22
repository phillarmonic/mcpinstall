package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeEchoTool(t *testing.T) {
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hello"}}}`,
	}, "\n")

	var stdout, stderr bytes.Buffer
	if code := run(nil, strings.NewReader(input), &stdout, &stderr); code != 0 {
		t.Fatalf("serve exit code = %d, stderr = %q", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d responses, want 3 (notifications get none): %q", len(lines), stdout.String())
	}

	var init struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
			ServerInfo      struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &init); err != nil {
		t.Fatal(err)
	}
	if init.Result.ProtocolVersion != "2025-11-25" || init.Result.ServerInfo.Name != "tiny-mcp" || init.Result.ServerInfo.Version != version {
		t.Fatalf("initialize result = %+v", init.Result)
	}

	var list struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Result.Tools) != 1 || list.Result.Tools[0].Name != "echo" {
		t.Fatalf("tools = %+v, want the echo tool", list.Result.Tools)
	}

	var call struct {
		Result struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &call); err != nil {
		t.Fatal(err)
	}
	if len(call.Result.Content) != 1 || call.Result.Content[0].Type != "text" || call.Result.Content[0].Text != "hello" {
		t.Fatalf("tools/call result = %+v", call.Result)
	}
}

func TestRunDispatchesOtherCommandsToCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"version"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("version exit code = %d, stderr = %q", code, stderr.String())
	}
	if stdout.String() != version+"\n" {
		t.Fatalf("version output = %q, want %q", stdout.String(), version+"\n")
	}
}

func TestInstallAllAndUninstallLeaveScratchEmpty(t *testing.T) {
	scratch := t.TempDir()
	projectRoot := filepath.Join(scratch, "project")
	homeRoot := filepath.Join(scratch, "home")
	for _, dir := range []string{projectRoot, homeRoot} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	clearHostEnv(t)
	t.Setenv("HOME", homeRoot)
	t.Setenv("USERPROFILE", homeRoot)

	runOK(t, "install", "--host", "all", "--scope", "project", "--root", projectRoot)
	runOK(t, "install", "--host", "all", "--scope", "global", "--root", homeRoot)

	goldens := map[string]string{
		filepath.Join(projectRoot, ".mcp.json"):             filepath.Join("testdata", "golden", "project", ".mcp.json"),
		filepath.Join(projectRoot, ".cursor", "mcp.json"):   filepath.Join("testdata", "golden", "project", ".cursor", "mcp.json"),
		filepath.Join(projectRoot, ".codex", "config.toml"): filepath.Join("testdata", "golden", "project", ".codex", "config.toml"),
		filepath.Join(projectRoot, "opencode.json"):         filepath.Join("testdata", "golden", "project", "opencode.json"),
		filepath.Join(homeRoot, ".gemini", "settings.json"): filepath.Join("testdata", "golden", "home", ".gemini", "settings.json"),
	}
	for gotPath, wantPath := range goldens {
		got, err := os.ReadFile(gotPath)
		if err != nil {
			t.Fatalf("read installed file %s: %v", gotPath, err)
		}
		want, err := os.ReadFile(wantPath)
		if err != nil {
			t.Fatalf("read golden file %s: %v", wantPath, err)
		}
		if string(got) != string(want) {
			t.Fatalf("%s =\n%s\nwant %s =\n%s", gotPath, got, wantPath, want)
		}
	}

	runOK(t, "uninstall", "--host", "all", "--scope", "project", "--root", projectRoot)
	runOK(t, "uninstall", "--host", "all", "--scope", "global", "--root", homeRoot)
	assertNoFiles(t, scratch)
}

func TestEmbeddedGuidanceSkillAndHookRoundTrip(t *testing.T) {
	scratch := t.TempDir()
	projectRoot := filepath.Join(scratch, "project")
	if err := os.MkdirAll(projectRoot, 0o750); err != nil {
		t.Fatal(err)
	}
	clearHostEnv(t)
	t.Setenv("HOME", filepath.Join(scratch, "home"))
	t.Setenv("USERPROFILE", filepath.Join(scratch, "home"))

	runOK(t, "install-guidance", "--root", projectRoot)
	runOK(t, "install-skills", "--agent", "claude", "--scope", "project", "--root", projectRoot)
	runOK(t, "install-hooks", "--agent", "claude", "--scope", "project", "--root", projectRoot)
	for _, relative := range []string{
		filepath.Join(".claude", "CLAUDE.md"),
		"AGENTS.md",
		filepath.Join(".claude", "skills", "tiny-mcp-guide", "SKILL.md"),
		filepath.Join(".claude", "settings.local.json"),
	} {
		if _, err := os.Stat(filepath.Join(projectRoot, relative)); err != nil {
			t.Fatalf("expected %s: %v", relative, err)
		}
	}

	runOK(t, "uninstall-hooks", "--agent", "claude", "--scope", "project", "--root", projectRoot)
	runOK(t, "uninstall-skills", "--agent", "claude", "--scope", "project", "--root", projectRoot)
	runOK(t, "uninstall-guidance", "--root", projectRoot)
	assertNoFiles(t, scratch)
}

func runOK(t *testing.T, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := run(args, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("run %v: exit code = %d\nstdout = %q\nstderr = %q", args, code, stdout.String(), stderr.String())
	}
	return stdout.String()
}

func clearHostEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA",
		"CLAUDE_CONFIG_DIR", "CODEX_HOME", "GROK_HOME", "KIMI_CODE_HOME",
		"KIRO_HOME", "COPILOT_HOME", "PRIME_AGENT_CODING_AGENT_DIR",
		"PI_CODING_AGENT_DIR", "OMP_PROFILE", "PI_PROFILE", "PI_CONFIG_DIR",
	} {
		t.Setenv(name, "")
	}
}

func assertNoFiles(t *testing.T, root string) {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() || entry.Type()&os.ModeSymlink != 0 {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("scratch tree is not empty; remaining files: %v", files)
	}
}

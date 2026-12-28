package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/phillarmonic/mcpinstall"
)

// testSpec is the server identity used by the CLI tests. Guidance is read from
// testdata/guidance so the tests do not depend on any project's files.
var testSpec = mcpinstall.Spec{
	Name:     "test-server",
	Command:  "test-command",
	Program:  "test",
	Marker:   "test",
	Guidance: os.DirFS("testdata"),
}

// run invokes the CLI and returns its exit code with captured output.
func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(testSpec, args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// clearCLIEnv removes the relocation variables a developer machine may have
// set, so a test that writes global configuration stays inside its root.
func clearCLIEnv(t *testing.T) {
	t.Helper()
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

func extensionCLISpec() mcpinstall.Spec {
	spec := testSpec
	spec.Skills = []mcpinstall.Skill{{
		Name:    "demo",
		Content: "# Demo\n\nUse the demo skill.\n",
	}}
	spec.Hooks = []mcpinstall.Hook{{
		Event:   mcpinstall.HookSessionStart,
		Command: "test-command hook --event session-start",
	}}
	return spec
}

func runSpec(t *testing.T, spec mcpinstall.Spec, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(spec, args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func decodeObject(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("%s is not valid JSON: %v", path, err)
	}
	return cfg
}

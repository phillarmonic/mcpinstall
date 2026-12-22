package common

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nestedConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{
  "mcp": {
    "servers": {
      "other": {"command": "other-mcp", "headers": {"Authorization": "Bearer nested-secret"}}
    },
    "keep": true
  },
  "unrelated": "value"
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUpsertMCPServerAtPathCreatesTheEntry(t *testing.T) {
	path := nestedConfig(t)
	changed, warning, err := UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "demo",
		map[string]any{"command": "demo-mcp", "args": []any{}}, Options{},
	)
	if err != nil || warning != "" {
		t.Fatalf("upsert: changed=%v warning=%q err=%v", changed, warning, err)
	}
	if !changed {
		t.Fatal("expected a change")
	}
	cfg := readJSON(t, path)
	servers, ok := cfg["mcp"].(map[string]any)["servers"].(map[string]any)
	if !ok {
		t.Fatalf("nested servers missing: %#v", cfg)
	}
	if _, ok := servers["other"]; !ok {
		t.Fatal("sibling server was lost")
	}
	if _, ok := servers["demo"]; !ok {
		t.Fatal("new server was not written")
	}
	if cfg["unrelated"] != "value" {
		t.Fatalf("unrelated key was lost: %#v", cfg)
	}
}

func TestUpsertMCPServerAtPathLeavesAnExistingEntryAlone(t *testing.T) {
	path := nestedConfig(t)
	changed, warning, err := UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "other",
		map[string]any{"command": "replacement"}, Options{},
	)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if changed {
		t.Fatal("an existing entry should be preserved without Force")
	}
	if !IsKeptDifferentWarning(warning) || !strings.Contains(warning, "--force") {
		t.Fatalf("warning = %q, want a differing-entry outcome naming --force", warning)
	}
	for _, secret := range []string{"nested-secret", "Bearer", "other-mcp"} {
		if strings.Contains(warning, secret) {
			t.Fatalf("warning leaked existing entry content %q: %q", secret, warning)
		}
	}
	servers := readJSON(t, path)["mcp"].(map[string]any)["servers"].(map[string]any)
	if servers["other"].(map[string]any)["command"] != "other-mcp" {
		t.Fatalf("existing entry was overwritten: %#v", servers["other"])
	}
}

func TestUpsertMCPServerAtPathTreatsEqualEntryAsCurrent(t *testing.T) {
	path := nestedConfig(t)
	server := map[string]any{"command": "demo-mcp", "args": []any{}, "timeout": 5000}
	if changed, warning, err := UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "demo", server, Options{},
	); err != nil || !changed || warning != "" {
		t.Fatalf("first upsert: changed=%v warning=%q err=%v", changed, warning, err)
	}
	changed, warning, err := UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "demo", server, Options{},
	)
	if err != nil || warning != "" || changed {
		t.Fatalf("equal upsert: changed=%v warning=%q err=%v", changed, warning, err)
	}
}

func TestUpsertMCPServerAtPathForceReplacesExistingEntry(t *testing.T) {
	path := nestedConfig(t)
	changed, warning, err := UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "other",
		map[string]any{"command": "replacement"}, Options{Force: true},
	)
	if err != nil || warning != "" || !changed {
		t.Fatalf("forced upsert: changed=%v warning=%q err=%v", changed, warning, err)
	}
	servers := readJSON(t, path)["mcp"].(map[string]any)["servers"].(map[string]any)
	if servers["other"].(map[string]any)["command"] != "replacement" {
		t.Fatalf("existing entry was not replaced: %#v", servers["other"])
	}
}

func TestUpsertMCPServerAtPathDryRunReportsDifferentWithoutWriting(t *testing.T) {
	path := nestedConfig(t)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed, warning, err := UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "other",
		map[string]any{"command": "replacement"}, Options{DryRun: true},
	)
	if err != nil || changed || !IsKeptDifferentWarning(warning) {
		t.Fatalf("dry-run differing upsert: changed=%v warning=%q err=%v", changed, warning, err)
	}
	changed, warning, err = UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "other",
		map[string]any{"command": "replacement"}, Options{DryRun: true, Force: true},
	)
	if err != nil || warning != "" || !changed {
		t.Fatalf("dry-run forced upsert: changed=%v warning=%q err=%v", changed, warning, err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(original) {
		t.Fatalf("dry run changed the file: %q, %v", got, err)
	}
}

func TestRemoveMCPServerAtPathPrunesTheMap(t *testing.T) {
	path := nestedConfig(t)
	changed, warning, err := RemoveMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "other", Options{},
	)
	if err != nil || warning != "" {
		t.Fatalf("remove: changed=%v warning=%q err=%v", changed, warning, err)
	}
	if !changed {
		t.Fatal("expected a change")
	}
	cfg := readJSON(t, path)
	mcp, ok := cfg["mcp"].(map[string]any)
	if !ok {
		t.Fatalf("mcp object was removed even though it held a sibling: %#v", cfg)
	}
	if _, ok := mcp["servers"]; ok {
		t.Fatalf("emptied servers map was not pruned: %#v", mcp)
	}
	if mcp["keep"] != true {
		t.Fatalf("sibling key was lost: %#v", mcp)
	}
}

func TestNestedWriterPreservesANonObjectContainer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"mcp": "not an object"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	changed, warning, err := UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "demo",
		map[string]any{"command": "demo-mcp"}, Options{},
	)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if changed || warning == "" {
		t.Fatalf("changed=%v warning=%q, want a preserved file with a warning", changed, warning)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"mcp": "not an object"}` {
		t.Fatalf("file was rewritten: %s", data)
	}
}

func TestNestedWritersHonourDryRun(t *testing.T) {
	path := nestedConfig(t)
	opts := Options{DryRun: true}
	changed, _, err := UpsertMCPServerAtPath(
		path, "test settings", []string{"mcp", "servers"}, "demo",
		map[string]any{"command": "demo-mcp"}, opts,
	)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if !changed {
		t.Fatal("a dry run should report the pending change")
	}
	cfg := readJSON(t, path)
	servers := cfg["mcp"].(map[string]any)["servers"].(map[string]any)
	if _, ok := servers["demo"]; ok {
		t.Fatal("a dry run wrote the entry")
	}
}

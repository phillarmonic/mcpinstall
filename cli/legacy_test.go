package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func cliLegacySection(name string) string {
	return "<!-- " + name + "-guidance:begin -->\nold guidance\n<!-- " + name + "-guidance:end -->\n"
}

func guidancePathsFromJSON(t *testing.T, stdout string) []string {
	t.Helper()
	var payload struct {
		Scopes []struct {
			Results []struct {
				Host  string   `json:"host"`
				Paths []string `json:"paths"`
			} `json:"results"`
		} `json:"scopes"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("parse JSON: %v\n%s", err, stdout)
	}
	if len(payload.Scopes) != 1 {
		t.Fatalf("scopes = %+v", payload.Scopes)
	}
	for _, result := range payload.Scopes[0].Results {
		if result.Host == "guidance" {
			return result.Paths
		}
	}
	t.Fatalf("no guidance result in %s", stdout)
	return nil
}

func TestUninstallLegacyDryRunListsSameGuidancePaths(t *testing.T) {
	clearCLIEnv(t)
	spec := testSpec
	spec.LegacyNames = []string{"kit"}
	root := t.TempDir()
	files := map[string]string{
		"AGENTS.md": "# Notes\n" + cliLegacySection("kit"),
		filepath.Join(".github", "copilot-instructions.md"): "# Notes\n" + cliLegacySection("kit"),
		filepath.Join(".cursor", "instructions.md"):         "Always use kit tools.\n",
	}
	before := make(map[string][]byte, len(files))
	for rel, body := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		before[rel] = []byte(body)
	}

	code, stdout, stderr := runSpec(t, spec, "uninstall-legacy", "--scope", "project", "--root", root, "--dry-run", "--format", "json")
	if code != 0 {
		t.Fatalf("dry run exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	dryPaths := guidancePathsFromJSON(t, stdout)
	for rel, want := range before {
		got, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("dry run removed %s: %v", rel, err)
		}
		if string(got) != string(want) {
			t.Fatalf("dry run changed %s to %q", rel, got)
		}
	}

	code, stdout, stderr = runSpec(t, spec, "uninstall-legacy", "--scope", "project", "--root", root, "--format", "json")
	if code != 0 {
		t.Fatalf("real run exit code = %d\nstdout = %q\nstderr = %q", code, stdout, stderr)
	}
	realPaths := guidancePathsFromJSON(t, stdout)
	if !slices.Equal(dryPaths, realPaths) {
		t.Fatalf("dry run paths = %v, real run paths = %v", dryPaths, realPaths)
	}
	want := []string{"AGENTS.md", filepath.Join(".cursor", "instructions.md"), filepath.Join(".github", "copilot-instructions.md")}
	slices.Sort(want)
	got := slices.Clone(realPaths)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("real run paths = %v, want %v", realPaths, want)
	}
	for rel := range files {
		path := filepath.Join(root, rel)
		if rel == "AGENTS.md" || rel == filepath.Join(".github", "copilot-instructions.md") {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "# Notes\n" {
				t.Fatalf("%s = %q, want # Notes", rel, data)
			}
			continue
		}
		if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
			t.Fatalf("%s survived cleanup: %v", rel, statErr)
		}
	}
}

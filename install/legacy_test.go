package install

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func clearLegacyEnv(t *testing.T) {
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

func jetBrainsGlobalInstructionsRel() string {
	if runtime.GOOS == "windows" {
		return filepath.Join("AppData", "Local", "github-copilot", "intellij", "global-copilot-instructions.md")
	}
	return filepath.Join(".config", "github-copilot", "intellij", "global-copilot-instructions.md")
}

func legacyManagedSection(name, body string) string {
	begin, end := managedMarkers(name)
	return begin + "\n" + body + "\n" + end + "\n"
}

func writeLegacyGuidanceFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func snapshotTree(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := make(map[string][]byte)
	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		files[rel] = data
		return nil
	})
	if walkErr != nil {
		t.Fatal(walkErr)
	}
	return files
}

func assertTreeMatches(t *testing.T, root string, want map[string][]byte) {
	t.Helper()
	got := snapshotTree(t, root)
	if len(got) != len(want) {
		t.Fatalf("tree has %d files, want %d: got %v, want %v", len(got), len(want), got, want)
	}
	for rel, wantBytes := range want {
		gotBytes, ok := got[rel]
		if !ok {
			t.Fatalf("missing file %s", rel)
		}
		if string(gotBytes) != string(wantBytes) {
			t.Fatalf("%s = %q, want %q", rel, gotBytes, wantBytes)
		}
	}
}

func sortedPaths(paths []string) []string {
	out := slices.Clone(paths)
	slices.Sort(out)
	return out
}

func TestRemoveLegacyGuidanceStripsEveryManagedDestination(t *testing.T) {
	clearLegacyEnv(t)
	cases := []struct {
		name   string
		rel    string
		global bool
	}{
		{name: "claude project", rel: filepath.Join(".claude", "CLAUDE.md")},
		{name: "claude global", global: true, rel: filepath.Join(".claude", "CLAUDE.md")},
		{name: "codex project", rel: "AGENTS.md"},
		{name: "codex global", global: true, rel: filepath.Join(".codex", "AGENTS.md")},
		{name: "opencode project", rel: "AGENTS.md"},
		{name: "opencode global", global: true, rel: filepath.Join(".config", "opencode", "AGENTS.md")},
		{name: "copilot project", rel: filepath.Join(".github", "copilot-instructions.md")},
		{name: "copilot global", global: true, rel: filepath.Join(".copilot", "copilot-instructions.md")},
		{name: "copilot-jetbrains project", rel: filepath.Join(".github", "copilot-instructions.md")},
		{
			name:   "copilot-jetbrains global",
			global: true,
			rel:    jetBrainsGlobalInstructionsRel(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := testSpec
			spec.LegacyNames = []string{"kit"}
			root := t.TempDir()
			user := "# Notes\nKeep this.\n"
			path := filepath.Join(root, tc.rel)
			writeLegacyGuidanceFile(t, path, user+legacyManagedSection("kit", "Old kit guidance"))

			changed, err := RemoveLegacyGuidanceForScope(spec, root, tc.global, false)
			if err != nil {
				t.Fatal(err)
			}
			if len(changed) != 1 || changed[0] != tc.rel {
				t.Fatalf("changed = %v, want [%s]", changed, tc.rel)
			}
			got, readErr := os.ReadFile(path)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(got) != user {
				t.Fatalf("file = %q, want %q", got, user)
			}
		})
	}
}

func TestRemoveLegacyGuidanceRemovesWholeFileDestinations(t *testing.T) {
	clearLegacyEnv(t)
	cases := []struct {
		name   string
		rel    string
		body   string
		global bool
	}{
		{
			name: "cursor project",
			rel:  filepath.Join(".cursor", "instructions.md"),
			body: "Always use kit tools.\n",
		},
		{
			name:   "cursor global legacy rule",
			global: true,
			rel:    filepath.Join(".cursor", "rules", "kit.mdc"),
			body:   "old cursor rule\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := testSpec
			spec.LegacyNames = []string{"kit"}
			root := t.TempDir()
			path := filepath.Join(root, tc.rel)
			writeLegacyGuidanceFile(t, path, tc.body)

			changed, err := RemoveLegacyGuidanceForScope(spec, root, tc.global, false)
			if err != nil {
				t.Fatal(err)
			}
			if len(changed) != 1 || changed[0] != tc.rel {
				t.Fatalf("changed = %v, want [%s]", changed, tc.rel)
			}
			if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
				t.Fatalf("legacy file %s survived cleanup: %v", path, statErr)
			}
		})
	}
}

func TestRemoveLegacyGuidanceKeepsCurrentGuidanceWhenLegacyNameIsSubstring(t *testing.T) {
	clearLegacyEnv(t)
	spec := guidanceSpecWith(map[string]string{
		"claude":            "Prefer the toolkit MCP tools.\n",
		"codex":             "Prefer the toolkit MCP tools.\n",
		"copilot":           "Prefer the toolkit MCP tools.\n",
		"copilot-jetbrains": "Prefer the toolkit MCP tools.\n",
		"cursor":            "Prefer the toolkit MCP tools.\n",
		"opencode":          "Prefer the toolkit MCP tools.\n",
	})
	spec.Name = "toolkit"
	spec.Marker = "toolkit"
	spec.LegacyNames = []string{"kit"}

	projectRoot := t.TempDir()
	globalRoot := t.TempDir()
	if _, err := ApplyGuidance(spec, GuidanceRequest{Root: projectRoot, Harness: "all"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyGuidance(spec, GuidanceRequest{Root: globalRoot, Harness: "all", Global: true}); err != nil {
		t.Fatal(err)
	}

	projectSnapshot := snapshotTree(t, projectRoot)
	globalSnapshot := snapshotTree(t, globalRoot)
	if len(projectSnapshot) == 0 || len(globalSnapshot) == 0 {
		t.Fatal("installation wrote no current guidance")
	}

	for _, path := range []string{
		filepath.Join(projectRoot, "AGENTS.md"),
		filepath.Join(projectRoot, ".github", "copilot-instructions.md"),
	} {
		existing, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeLegacyGuidanceFile(t, path, legacyManagedSection("kit", "Old kit guidance")+string(existing))
	}
	for _, path := range []string{
		filepath.Join(globalRoot, ".codex", "AGENTS.md"),
		filepath.Join(globalRoot, ".copilot", "copilot-instructions.md"),
	} {
		existing, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeLegacyGuidanceFile(t, path, legacyManagedSection("kit", "Old kit guidance")+string(existing))
	}
	legacyRule := filepath.Join(globalRoot, ".cursor", "rules", "kit.mdc")
	writeLegacyGuidanceFile(t, legacyRule, "old cursor rule\n")

	projectChanged, err := RemoveLegacyGuidanceForScope(spec, projectRoot, false, false)
	if err != nil {
		t.Fatal(err)
	}
	wantProject := sortedPaths([]string{"AGENTS.md", filepath.Join(".github", "copilot-instructions.md")})
	if !slices.Equal(sortedPaths(projectChanged), wantProject) {
		t.Fatalf("project changed = %v, want %v", projectChanged, wantProject)
	}
	globalChanged, err := RemoveLegacyGuidanceForScope(spec, globalRoot, true, false)
	if err != nil {
		t.Fatal(err)
	}
	wantGlobal := sortedPaths([]string{
		filepath.Join(".codex", "AGENTS.md"),
		filepath.Join(".copilot", "copilot-instructions.md"),
		filepath.Join(".cursor", "rules", "kit.mdc"),
	})
	if !slices.Equal(sortedPaths(globalChanged), wantGlobal) {
		t.Fatalf("global changed = %v, want %v", globalChanged, wantGlobal)
	}
	if _, statErr := os.Stat(legacyRule); !os.IsNotExist(statErr) {
		t.Fatalf("legacy cursor rule survived cleanup: %v", statErr)
	}
	assertTreeMatches(t, projectRoot, projectSnapshot)
	assertTreeMatches(t, globalRoot, globalSnapshot)
}

func TestRemoveLegacyGuidanceDryRunMatchesRealRun(t *testing.T) {
	clearLegacyEnv(t)
	spec := testSpec
	spec.LegacyNames = []string{"kit"}

	projectRoot := t.TempDir()
	globalRoot := t.TempDir()
	projectFiles := map[string]string{
		"AGENTS.md": "# Notes\n" + legacyManagedSection("kit", "old"),
		filepath.Join(".github", "copilot-instructions.md"): "# Notes\n" + legacyManagedSection("kit", "old"),
		filepath.Join(".claude", "CLAUDE.md"):               "# Notes\n" + legacyManagedSection("kit", "old"),
		filepath.Join(".cursor", "instructions.md"):         "Always use kit tools.\n",
		filepath.Join(".cursor", "rules", "kit.mdc"):        "old cursor rule\n",
	}
	globalFiles := map[string]string{
		filepath.Join(".codex", "AGENTS.md"):                 "# Home notes\n" + legacyManagedSection("kit", "old"),
		filepath.Join(".config", "opencode", "AGENTS.md"):    "# Home notes\n" + legacyManagedSection("kit", "old"),
		filepath.Join(".claude", "CLAUDE.md"):                "# Home notes\n" + legacyManagedSection("kit", "old"),
		filepath.Join(".copilot", "copilot-instructions.md"): "# Home notes\n" + legacyManagedSection("kit", "old"),
		jetBrainsGlobalInstructionsRel():                     "# Home notes\n" + legacyManagedSection("kit", "old"),
		filepath.Join(".cursor", "rules", "kit.mdc"):         "old cursor rule\n",
	}
	for rel, content := range projectFiles {
		writeLegacyGuidanceFile(t, filepath.Join(projectRoot, rel), content)
	}
	for rel, content := range globalFiles {
		writeLegacyGuidanceFile(t, filepath.Join(globalRoot, rel), content)
	}
	projectSnapshot := snapshotTree(t, projectRoot)
	globalSnapshot := snapshotTree(t, globalRoot)

	dryProject, err := RemoveLegacyGuidanceForScope(spec, projectRoot, false, true)
	if err != nil {
		t.Fatal(err)
	}
	dryGlobal, err := RemoveLegacyGuidanceForScope(spec, globalRoot, true, true)
	if err != nil {
		t.Fatal(err)
	}
	assertTreeMatches(t, projectRoot, projectSnapshot)
	assertTreeMatches(t, globalRoot, globalSnapshot)

	realProject, err := RemoveLegacyGuidanceForScope(spec, projectRoot, false, false)
	if err != nil {
		t.Fatal(err)
	}
	realGlobal, err := RemoveLegacyGuidanceForScope(spec, globalRoot, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(sortedPaths(dryProject), sortedPaths(realProject)) {
		t.Fatalf("project dry run = %v, real run = %v", dryProject, realProject)
	}
	if !slices.Equal(sortedPaths(dryGlobal), sortedPaths(realGlobal)) {
		t.Fatalf("global dry run = %v, real run = %v", dryGlobal, realGlobal)
	}
	if len(dryProject) != 5 || len(slices.Compact(sortedPaths(dryProject))) != 5 {
		t.Fatalf("project paths = %v, want five unique paths", dryProject)
	}
	if len(dryGlobal) != 6 || len(slices.Compact(sortedPaths(dryGlobal))) != 6 {
		t.Fatalf("global paths = %v, want six unique paths", dryGlobal)
	}

	for _, rel := range []string{
		"AGENTS.md",
		filepath.Join(".github", "copilot-instructions.md"),
		filepath.Join(".claude", "CLAUDE.md"),
	} {
		got, readErr := os.ReadFile(filepath.Join(projectRoot, rel))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if string(got) != "# Notes\n" {
			t.Fatalf("%s = %q, want # Notes", rel, got)
		}
	}
	for _, rel := range []string{
		filepath.Join(".codex", "AGENTS.md"),
		filepath.Join(".config", "opencode", "AGENTS.md"),
		filepath.Join(".claude", "CLAUDE.md"),
		filepath.Join(".copilot", "copilot-instructions.md"),
		jetBrainsGlobalInstructionsRel(),
	} {
		got, readErr := os.ReadFile(filepath.Join(globalRoot, rel))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if string(got) != "# Home notes\n" {
			t.Fatalf("%s = %q, want # Home notes", rel, got)
		}
	}
	for _, path := range []string{
		filepath.Join(projectRoot, ".cursor", "instructions.md"),
		filepath.Join(projectRoot, ".cursor", "rules", "kit.mdc"),
		filepath.Join(globalRoot, ".cursor", "rules", "kit.mdc"),
	} {
		if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
			t.Fatalf("%s survived cleanup: %v", path, statErr)
		}
	}
}

func TestRemoveLegacyGuidanceNeverDeletesFileWithCurrentMarker(t *testing.T) {
	clearLegacyEnv(t)
	spec := testSpec
	spec.LegacyNames = []string{"kit"}
	root := t.TempDir()
	path := filepath.Join(root, ".cursor", "instructions.md")
	content := legacyManagedSection("test", "Use kit tools.")
	writeLegacyGuidanceFile(t, path, content)

	changed, err := RemoveLegacyGuidanceForScope(spec, root, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("changed = %v, want none", changed)
	}
	got, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != content {
		t.Fatalf("file = %q, want %q", got, content)
	}
}

func TestRemoveLegacyGuidanceBothLayoutsUnderRoot(t *testing.T) {
	clearLegacyEnv(t)
	spec := testSpec
	spec.LegacyNames = []string{"kit"}
	root := t.TempDir()
	managed := []string{
		"AGENTS.md",
		filepath.Join(".codex", "AGENTS.md"),
		filepath.Join(".copilot", "copilot-instructions.md"),
	}
	for _, rel := range managed {
		writeLegacyGuidanceFile(t, filepath.Join(root, rel), "# Notes\n"+legacyManagedSection("kit", "old"))
	}
	writeLegacyGuidanceFile(t, filepath.Join(root, ".cursor", "rules", "kit.mdc"), "old cursor rule\n")

	changed, err := RemoveLegacyGuidance(spec, root, false)
	if err != nil {
		t.Fatal(err)
	}
	want := sortedPaths(append(slices.Clone(managed), filepath.Join(".cursor", "rules", "kit.mdc")))
	if !slices.Equal(sortedPaths(changed), want) {
		t.Fatalf("changed = %v, want %v", changed, want)
	}
	for _, rel := range managed {
		got, readErr := os.ReadFile(filepath.Join(root, rel))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if string(got) != "# Notes\n" {
			t.Fatalf("%s = %q, want # Notes", rel, got)
		}
	}
}

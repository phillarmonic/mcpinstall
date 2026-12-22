package install

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/phillarmonic/mcpinstall"
)

func guidanceSpecWith(bodies map[string]string) mcpinstall.Spec {
	spec := testSpec
	files := fstest.MapFS{}
	for harnessName, body := range bodies {
		files["guidance/"+harnessName+".md"] = &fstest.MapFile{Data: []byte(body)}
	}
	spec.Guidance = files
	return spec
}

func TestApplyGuidanceRejectsNilGuidance(t *testing.T) {
	spec := testSpec
	spec.Guidance = nil

	_, err := ApplyGuidance(spec, GuidanceRequest{Root: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "spec embeds no guidance") {
		t.Fatalf("error = %v", err)
	}
}

func TestApplyGuidanceRejectsUnknownHarness(t *testing.T) {
	_, err := ApplyGuidance(testSpec, GuidanceRequest{Root: t.TempDir(), Harness: "bogus"})
	if !errors.Is(err, ErrUnknownGuidanceHarness) {
		t.Fatalf("error = %v, want ErrUnknownGuidanceHarness", err)
	}
	for _, want := range []string{"bogus", "claude", "codex", "copilot", "cursor", "opencode"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error does not mention %q: %v", want, err)
		}
	}
}

func TestApplyGuidanceWritesHarnessList(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "claude,codex"})
	if err != nil {
		t.Fatal(err)
	}
	wantClaude := filepath.Join(root, ".claude", "CLAUDE.md")
	wantCodex := filepath.Join(root, "AGENTS.md")
	if results["claude"] != wantClaude {
		t.Fatalf("claude path = %q, want %q", results["claude"], wantClaude)
	}
	if results["codex"] != wantCodex {
		t.Fatalf("codex path = %q, want %q", results["codex"], wantCodex)
	}
	for _, path := range []string{wantClaude, wantCodex} {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), testBegin) {
			t.Fatalf("%s missing managed markers: %s", path, body)
		}
	}
}

func TestApplyGuidanceTrimsAndDeduplicatesHarnessList(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: " claude , claude "})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results["claude"] == "" {
		t.Fatalf("results = %v, want one claude entry", results)
	}
}

func TestApplyGuidanceRejectsEmptyHarnessListEntry(t *testing.T) {
	root := t.TempDir()

	_, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "claude,,codex"})
	if !errors.Is(err, ErrInvalidGuidanceHarness) {
		t.Fatalf("error = %v, want ErrInvalidGuidanceHarness", err)
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Fatalf("error does not mention the empty entry: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(root, ".claude", "CLAUDE.md")); !os.IsNotExist(statErr) {
		t.Fatal("empty harness entry still wrote CLAUDE.md")
	}
	if _, statErr := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(statErr) {
		t.Fatal("empty harness entry still wrote AGENTS.md")
	}
}

func TestApplyGuidanceRejectsUnknownHarnessInListBeforeWriting(t *testing.T) {
	root := t.TempDir()

	_, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "claude,bogus"})
	if !errors.Is(err, ErrUnknownGuidanceHarness) {
		t.Fatalf("error = %v, want ErrUnknownGuidanceHarness", err)
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Fatalf("error does not name bogus: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(root, ".claude", "CLAUDE.md")); !os.IsNotExist(statErr) {
		t.Fatal("unknown harness in a valid list still wrote CLAUDE.md")
	}
	if _, statErr := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(statErr) {
		t.Fatal("unknown harness in a list still wrote AGENTS.md")
	}
}

func TestApplyGuidanceWritesProjectLayout(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "cursor"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".cursor", "rules", "test.mdc")
	if results["cursor"] != want {
		t.Fatalf("path = %q, want %q", results["cursor"], want)
	}
	body, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.HasPrefix(text, "---\n") || !strings.Contains(text, "alwaysApply: true\n") {
		t.Fatalf("project rule missing valid frontmatter: %s", body)
	}
	if !strings.Contains(text, "Always Use Test Tools First") {
		t.Fatalf("project guidance missing body: %s", body)
	}
}

func TestApplyGuidanceProjectCursorMigratesOldInstructionsWhenOurs(t *testing.T) {
	root := t.TempDir()
	oldPath := filepath.Join(root, ".cursor", "instructions.md")
	writeLegacyGuidanceFile(t, oldPath, "Always Use Test Tools First\n")

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "cursor"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".cursor", "rules", "test.mdc")
	if results["cursor"] != want {
		t.Fatalf("path = %q, want %q", results["cursor"], want)
	}
	if _, statErr := os.Stat(oldPath); !os.IsNotExist(statErr) {
		t.Fatalf("old project cursor instructions survived migration: %v", statErr)
	}
	body, readErr := os.ReadFile(want)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !strings.Contains(string(body), "alwaysApply: true") || !strings.Contains(string(body), "Always Use Test Tools First") {
		t.Fatalf("migrated rule = %s", body)
	}
}

func TestApplyGuidanceProjectCursorPreservesForeignInstructions(t *testing.T) {
	root := t.TempDir()
	oldPath := filepath.Join(root, ".cursor", "instructions.md")
	foreign := "# Hand-written guidance\n"
	writeLegacyGuidanceFile(t, oldPath, foreign)

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "cursor"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".cursor", "rules", "test.mdc")
	if results["cursor"] != want {
		t.Fatalf("path = %q, want %q", results["cursor"], want)
	}
	got, readErr := os.ReadFile(oldPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != foreign {
		t.Fatalf("foreign instructions = %q, want %q", got, foreign)
	}

	if _, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "cursor", Removing: true}); err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(want); !os.IsNotExist(statErr) {
		t.Fatalf("project rule survived uninstall: %v", statErr)
	}
	got, readErr = os.ReadFile(oldPath)
	if readErr != nil {
		t.Fatalf("foreign instructions vanished on uninstall: %v", readErr)
	}
	if string(got) != foreign {
		t.Fatalf("foreign instructions = %q, want %q", got, foreign)
	}
}

func TestApplyGuidanceProjectCursorUninstallRemovesOldInstructionsWhenOurs(t *testing.T) {
	root := t.TempDir()
	oldPath := filepath.Join(root, ".cursor", "instructions.md")
	writeLegacyGuidanceFile(t, oldPath, "Always Use Test Tools First\n")

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "cursor", Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".cursor", "rules", "test.mdc")
	if results["cursor"] != want {
		t.Fatalf("removed = %q, want %q", results["cursor"], want)
	}
	if _, statErr := os.Stat(oldPath); !os.IsNotExist(statErr) {
		t.Fatalf("old project cursor instructions survived uninstall: %v", statErr)
	}
}

func TestApplyGuidanceProjectCursorDryRunDoesNotMigrate(t *testing.T) {
	root := t.TempDir()
	oldPath := filepath.Join(root, ".cursor", "instructions.md")
	writeLegacyGuidanceFile(t, oldPath, "Always Use Test Tools First\n")

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "cursor", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".cursor", "rules", "test.mdc")
	if results["cursor"] != want {
		t.Fatalf("path = %q, want %q", results["cursor"], want)
	}
	if _, statErr := os.Stat(oldPath); statErr != nil {
		t.Fatalf("dry run removed old instructions: %v", statErr)
	}
	if _, statErr := os.Stat(want); !os.IsNotExist(statErr) {
		t.Fatalf("dry run wrote project rule: %v", statErr)
	}
}

func TestApplyGuidanceGlobalCursorWritesAlwaysApplyRule(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "cursor", Global: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".cursor", "rules", "test.mdc")
	if results["cursor"] != want {
		t.Fatalf("path = %q, want %q", results["cursor"], want)
	}
	body, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.HasPrefix(text, "---\n") {
		t.Fatalf("missing frontmatter: %s", body)
	}
	if !strings.Contains(text, "alwaysApply: true") {
		t.Fatalf("missing alwaysApply: %s", body)
	}
	if !strings.Contains(text, "Always Use Test Tools First") {
		t.Fatalf("wrapped rule missing body: %s", body)
	}
}

func TestApplyGuidanceGlobalCopilotWritesPersonalInstructions(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "copilot", Global: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".copilot", "copilot-instructions.md")
	if results["copilot"] != want {
		t.Fatalf("path = %q, want %q", results["copilot"], want)
	}
	body, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), testBegin) || !strings.Contains(string(body), "Always Use Test Tools First") {
		t.Fatalf("copilot personal instructions missing managed body: %s", body)
	}

	removed, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "copilot", Global: true, Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	if removed["copilot"] != want {
		t.Fatalf("removed = %q, want %q", removed["copilot"], want)
	}
	if _, statErr := os.Stat(want); !os.IsNotExist(statErr) {
		t.Fatal("copilot personal instructions survived uninstall")
	}
}

func TestApplyGuidanceSkipsExistingUnlessForced(t *testing.T) {
	root := t.TempDir()
	req := GuidanceRequest{Root: root, Harness: "cursor"}
	if _, err := ApplyGuidance(testSpec, req); err != nil {
		t.Fatal(err)
	}
	second, err := ApplyGuidance(testSpec, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("repeat install reported changes: %v", second)
	}
	req.Force = true
	forced, err := ApplyGuidance(testSpec, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(forced) != 1 {
		t.Fatalf("forced install = %v", forced)
	}
}

func TestApplyGuidanceDryRunDoesNotWrite(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{
		Root:    root,
		Harness: "copilot",
		DryRun:  true,
		Global:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("dry run results = %v", results)
	}
	if _, err := os.Stat(results["copilot"]); !os.IsNotExist(err) {
		t.Fatal("dry run wrote a guidance file")
	}
}

func TestApplyGuidanceUninstallRemovesOnlyTheFile(t *testing.T) {
	root := t.TempDir()
	req := GuidanceRequest{Root: root, Harness: "cursor", Global: true}
	if _, err := ApplyGuidance(testSpec, req); err != nil {
		t.Fatal(err)
	}
	req.Removing = true
	removed, err := ApplyGuidance(testSpec, req)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".cursor", "rules", "test.mdc")
	if removed["cursor"] != want {
		t.Fatalf("removed = %q, want %q", removed["cursor"], want)
	}
	if _, statErr := os.Stat(want); !os.IsNotExist(statErr) {
		t.Fatal("global cursor rule survived uninstall")
	}
	if _, statErr := os.Stat(filepath.Join(root, ".cursor", "rules")); statErr != nil {
		t.Fatalf("rules directory should remain: %v", statErr)
	}

	empty, err := ApplyGuidance(testSpec, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("second uninstall reported changes: %v", empty)
	}
}

func TestApplyGuidanceCodexProjectWritesManagedAgentsFile(t *testing.T) {
	root := t.TempDir()
	user := []byte("# Project notes\nDo not drop this.\n")
	path := filepath.Join(root, "AGENTS.md")
	if err := os.WriteFile(path, user, 0o600); err != nil {
		t.Fatal(err)
	}

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "chatgpt"})
	if err != nil {
		t.Fatal(err)
	}
	if results["codex"] != path {
		t.Fatalf("path = %q, want %q", results["codex"], path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.Contains(text, "# Project notes") || !strings.Contains(text, testBegin) {
		t.Fatalf("managed install lost surrounding text: %s", body)
	}

	second, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "openai"})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("repeat managed install reported changes: %v", second)
	}
}

func TestApplyGuidanceCodexGlobalWritesHomeAgentsFile(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "codex", Global: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".codex", "AGENTS.md")
	if results["codex"] != want {
		t.Fatalf("path = %q, want %q", results["codex"], want)
	}

	req := GuidanceRequest{Root: root, Harness: "codex", Global: true, Removing: true}
	removed, err := ApplyGuidance(testSpec, req)
	if err != nil {
		t.Fatal(err)
	}
	if removed["codex"] != want {
		t.Fatalf("removed = %q", removed["codex"])
	}
	if _, statErr := os.Stat(want); !os.IsNotExist(statErr) {
		t.Fatal("global Codex AGENTS.md survived uninstall")
	}
}

func TestApplyGuidanceCodexUninstallKeepsUserAgentsText(t *testing.T) {
	spec := guidanceSpecWith(map[string]string{"codex": "Always Use Test Tools First\n"})
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")
	user := []byte("keep\n")
	if err := os.WriteFile(path, user, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "codex"}); err != nil {
		t.Fatal(err)
	}

	removed, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "codex", Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	if removed["codex"] != path {
		t.Fatalf("removed = %q", removed["codex"])
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, user) {
		t.Fatalf("leftover = %q, want %q", body, user)
	}
	if strings.Contains(string(body), testBegin) {
		t.Fatal("managed markers survived uninstall")
	}
}

func TestApplyGuidanceOpenCodeProjectWritesManagedAgentsFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")
	if err := os.WriteFile(path, []byte("# Project notes\nDo not drop this.\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "opencode"})
	if err != nil {
		t.Fatal(err)
	}
	if results["opencode"] != path {
		t.Fatalf("path = %q, want %q", results["opencode"], path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "# Project notes") || !strings.Contains(string(body), testBegin) {
		t.Fatalf("managed install lost surrounding text: %s", body)
	}

	second, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "opencode"})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("repeat managed install reported changes: %v", second)
	}
}

func TestApplyGuidanceOpenCodeGlobalWritesConfigAgentsFile(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "opencode", Global: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".config", "opencode", "AGENTS.md")
	if results["opencode"] != want {
		t.Fatalf("path = %q, want %q", results["opencode"], want)
	}

	removed, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "opencode", Global: true, Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	if removed["opencode"] != want {
		t.Fatalf("removed = %q", removed["opencode"])
	}
	if _, err := os.Stat(want); !os.IsNotExist(err) {
		t.Fatal("global OpenCode AGENTS.md survived uninstall")
	}
}

// OpenCode and Codex both read the project AGENTS.md, and their guidance bodies
// are identical, so installing both has to converge on one managed section.
func TestApplyGuidanceOpenCodeAndCodexShareOneAgentsSection(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "codex,opencode"})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results["codex, opencode"] != path {
		t.Fatalf("results = %v, want one codex, opencode entry", results)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(body), testBegin); got != 1 {
		t.Fatalf("AGENTS.md holds %d managed sections, want 1:\n%s", got, body)
	}
	if got := strings.Count(string(body), "Always Use Test Tools First"); got != 1 {
		t.Fatalf("AGENTS.md repeats the shared body %d times:\n%s", got, body)
	}

	second, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "codex,opencode"})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("second shared install reported changes: %v", second)
	}

	// A single-harness uninstall keeps the shared section because the other
	// embedded harness still uses it.
	for _, tc := range []struct {
		harness string
		other   string
	}{
		{harness: "codex", other: "opencode"},
		{harness: "opencode", other: "codex"},
	} {
		reports, reportErr := ApplyGuidanceReport(testSpec, GuidanceRequest{Root: root, Harness: tc.harness, Removing: true})
		if reportErr != nil {
			t.Fatal(reportErr)
		}
		if len(reports) != 1 || reports[0].Changed || !slices.Equal(reports[0].KeptFor, []string{tc.other}) {
			t.Fatalf("removing %s reports = %+v, want kept for %s", tc.harness, reports, tc.other)
		}
		if _, statErr := os.Stat(path); statErr != nil {
			t.Fatalf("AGENTS.md disappeared while %s still uses it: %v", tc.other, statErr)
		}
	}

	removed, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "codex,opencode", Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 1 || removed["codex, opencode"] != path {
		t.Fatalf("removed = %v", removed)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("AGENTS.md still exists after removing every embedded harness that uses it: %v", err)
	}
}

// An embedded harness that was never installed must not keep the file alive.
func TestApplyGuidanceUninstallIgnoresHarnessesThatWereNotInstalled(t *testing.T) {
	for name, bodies := range map[string]map[string]string{
		"distinct bodies":       {"codex": "Codex guidance\n", "opencode": "OpenCode guidance\n"},
		"other body is a part":  {"codex": "Shared\n\nCodex extra\n", "opencode": "Shared\n"},
		"other body is a whole": {"codex": "Shared\n", "opencode": "Shared\n\nOpenCode extra\n"},
	} {
		t.Run(name, func(t *testing.T) {
			spec := guidanceSpecWith(bodies)
			root := t.TempDir()
			if _, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "codex"}); err != nil {
				t.Fatal(err)
			}
			reports, err := ApplyGuidanceReport(spec, GuidanceRequest{Root: root, Harness: "codex", Removing: true})
			if err != nil {
				t.Fatal(err)
			}
			if len(reports) != 1 || !reports[0].Changed || len(reports[0].KeptFor) != 0 {
				t.Fatalf("reports = %+v, want one plain removal", reports)
			}
			if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
				t.Fatalf("AGENTS.md survived uninstall: %v", err)
			}
		})
	}
}

// A section written by an older version matches no embedded body, and a single
// uninstall still has to remove it.
func TestApplyGuidanceUninstallRemovesOutdatedSection(t *testing.T) {
	root := t.TempDir()
	old := guidanceSpecWith(map[string]string{"codex": "Old codex\n", "opencode": "Old opencode\n"})
	if _, err := ApplyGuidance(old, GuidanceRequest{Root: root, Harness: "codex"}); err != nil {
		t.Fatal(err)
	}
	current := guidanceSpecWith(map[string]string{"codex": "New codex\n", "opencode": "New opencode\n"})
	if _, err := ApplyGuidance(current, GuidanceRequest{Root: root, Harness: "codex", Removing: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("outdated section survived uninstall: %v", err)
	}
}

func TestApplyGuidancePartialUninstallDryRunWritesNothing(t *testing.T) {
	spec := guidanceSpecWith(map[string]string{"codex": "Codex guidance\n", "opencode": "OpenCode guidance\n"})
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")
	if _, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "all"}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	reports, err := ApplyGuidanceReport(spec, GuidanceRequest{Root: root, Harness: "codex", Removing: true, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 1 || !reports[0].Changed || !slices.Equal(reports[0].KeptFor, []string{"opencode"}) {
		t.Fatalf("dry-run reports = %+v", reports)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("dry run rewrote AGENTS.md:\n%s", after)
	}
}

func TestApplyGuidanceSharedDestinationMergesDistinctBodiesInNameOrder(t *testing.T) {
	spec := guidanceSpecWith(map[string]string{
		"codex":    "Codex guidance\n",
		"opencode": "OpenCode guidance\n",
	})
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")
	user := []byte("# Project notes\nDo not drop this.\n")
	if err := os.WriteFile(path, user, 0o600); err != nil {
		t.Fatal(err)
	}

	results, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "opencode,codex"})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results["codex, opencode"] != path {
		t.Fatalf("results = %v, want one codex, opencode entry", results)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if got := strings.Count(text, testBegin); got != 1 {
		t.Fatalf("AGENTS.md holds %d managed sections, want 1:\n%s", got, body)
	}
	if !strings.HasPrefix(text, string(user)) {
		t.Fatalf("install altered user text before the managed section:\n%s", body)
	}
	codexAt := strings.Index(text, "Codex guidance")
	opencodeAt := strings.Index(text, "OpenCode guidance")
	if codexAt < 0 || opencodeAt < 0 {
		t.Fatalf("AGENTS.md is missing a shared body:\n%s", body)
	}
	if codexAt >= opencodeAt {
		t.Fatalf("shared bodies are not in harness-name order:\n%s", body)
	}
	if strings.Count(text, "Codex guidance") != 1 || strings.Count(text, "OpenCode guidance") != 1 {
		t.Fatalf("AGENTS.md should carry each distinct body once:\n%s", body)
	}

	second, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "opencode,codex"})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("second shared install reported changes: %v", second)
	}
	again, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, body) {
		t.Fatalf("second install rewrote AGENTS.md:\nfirst:\n%s\nsecond:\n%s", body, again)
	}

	// Installing one harness after the other must converge on both bodies.
	sequentialRoot := t.TempDir()
	if _, seqErr := ApplyGuidance(spec, GuidanceRequest{Root: sequentialRoot, Harness: "codex"}); seqErr != nil {
		t.Fatal(seqErr)
	}
	if _, seqErr := ApplyGuidance(spec, GuidanceRequest{Root: sequentialRoot, Harness: "opencode"}); seqErr != nil {
		t.Fatal(seqErr)
	}
	sequential, err := os.ReadFile(filepath.Join(sequentialRoot, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sequential), "Codex guidance") || !strings.Contains(string(sequential), "OpenCode guidance") {
		t.Fatalf("sequential installs lost a shared body:\n%s", sequential)
	}
	if strings.Index(string(sequential), "Codex guidance") >= strings.Index(string(sequential), "OpenCode guidance") {
		t.Fatalf("sequential bodies are not in harness-name order:\n%s", sequential)
	}

	reports, err := ApplyGuidanceReport(spec, GuidanceRequest{Root: root, Harness: "opencode", Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 1 || !reports[0].Changed || !slices.Equal(reports[0].KeptFor, []string{"codex"}) {
		t.Fatalf("removing one shared harness reports = %+v", reports)
	}
	kept, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := string(user) + testBegin + "\nCodex guidance\n" + testEnd + "\n"; string(kept) != want {
		t.Fatalf("after removing opencode AGENTS.md = %q, want %q", kept, want)
	}

	if _, removeErr := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "codex,opencode", Removing: true}); removeErr != nil {
		t.Fatal(removeErr)
	}
	restored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(restored, user) {
		t.Fatalf("user text after uninstall = %q, want %q", restored, user)
	}
}

func TestApplyGuidanceClaudeWritesManagedClaudeMD(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".claude", "CLAUDE.md")
	user := "# Project notes\nKeep this.\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(user), 0o600); err != nil {
		t.Fatal(err)
	}

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if results["claude"] != path {
		t.Fatalf("path = %q, want %q", results["claude"], path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.Contains(text, "# Project notes") || !strings.Contains(text, testBegin) {
		t.Fatalf("managed install lost user text: %s", body)
	}

	second, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("repeat managed install reported changes: %v", second)
	}

	if _, removeErr := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "claude", Removing: true}); removeErr != nil {
		t.Fatal(removeErr)
	}
	body, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != user {
		t.Fatalf("leftover = %q, want %q", body, user)
	}
}

func TestApplyGuidanceClaudeGlobalWritesHomeClaudeMD(t *testing.T) {
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "claude", Global: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".claude", "CLAUDE.md")
	if results["claude"] != want {
		t.Fatalf("path = %q, want %q", results["claude"], want)
	}

	removed, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "claude", Global: true, Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	if removed["claude"] != want {
		t.Fatalf("removed = %q, want %q", removed["claude"], want)
	}
	if _, statErr := os.Stat(want); !os.IsNotExist(statErr) {
		t.Fatal("global Claude CLAUDE.md survived uninstall")
	}
}

func TestApplyGuidanceCopilotWritesRepositoryInstructions(t *testing.T) {
	spec := guidanceSpecWith(map[string]string{"copilot": "Always Use Test Tools First\n"})
	root := t.TempDir()
	path := filepath.Join(root, ".github", "copilot-instructions.md")
	user := "# Project notes\nKeep this.\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(user), 0o600); err != nil {
		t.Fatal(err)
	}

	results, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "copilot"})
	if err != nil {
		t.Fatal(err)
	}
	if results["copilot"] != path {
		t.Fatalf("path = %q, want %q", results["copilot"], path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.HasPrefix(text, user) || !strings.Contains(text, testBegin) {
		t.Fatalf("managed install altered user text: %s", body)
	}

	second, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "copilot"})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("repeat managed install reported changes: %v", second)
	}

	if _, removeErr := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "copilot", Removing: true}); removeErr != nil {
		t.Fatal(removeErr)
	}
	body, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != user {
		t.Fatalf("leftover = %q, want %q", body, user)
	}
}

func TestApplyGuidanceCopilotJetBrainsWritesGlobalInstructions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the default path is AppData/Local on Windows")
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	root := t.TempDir()

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "copilot-jetbrains", Global: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".config", "github-copilot", "intellij", "global-copilot-instructions.md")
	if results["copilot-jetbrains"] != want {
		t.Fatalf("path = %q, want %q", results["copilot-jetbrains"], want)
	}
	body, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), testBegin) || !strings.Contains(string(body), "Always Use Test Tools First") {
		t.Fatalf("jetbrains global instructions missing managed body: %s", body)
	}

	removed, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "copilot-jetbrains", Global: true, Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	if removed["copilot-jetbrains"] != want {
		t.Fatalf("removed = %q, want %q", removed["copilot-jetbrains"], want)
	}
	if _, statErr := os.Stat(want); !os.IsNotExist(statErr) {
		t.Fatal("jetbrains global instructions survived uninstall")
	}
}

func TestApplyGuidanceCopilotJetBrainsHonorsXDGConfigHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("XDG_CONFIG_HOME is the POSIX branch")
	}
	root := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "copilot-jetbrains", Global: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(xdg, "github-copilot", "global-copilot-instructions.md")
	if results["copilot-jetbrains"] != want {
		t.Fatalf("path = %q, want %q", results["copilot-jetbrains"], want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("XDG destination not written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(xdg, "github-copilot", "intellij", "global-copilot-instructions.md")); !os.IsNotExist(err) {
		t.Fatalf("guidance wrote an intellij path under XDG: %v", err)
	}
}

func TestApplyGuidanceCopilotJetBrainsIgnoresRelativeXDG(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the default path is AppData/Local on Windows")
	}
	root := t.TempDir()
	t.Chdir(t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", filepath.Join("relative", "config"))
	spec := guidanceSpecWith(map[string]string{"copilot-jetbrains": "Always Use Test Tools First\n"})

	results, err := ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: "copilot-jetbrains", Global: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, ".config", "github-copilot", "intellij", "global-copilot-instructions.md")
	if results["copilot-jetbrains"] != want {
		t.Fatalf("path = %q, want %q", results["copilot-jetbrains"], want)
	}
}

func TestApplyGuidanceCopilotAndJetBrainsShareRepositoryInstructions(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".github", "copilot-instructions.md")

	results, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "copilot,copilot-jetbrains"})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results["copilot, copilot-jetbrains"] != path {
		t.Fatalf("results = %v, want one shared destination result", results)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(body), testBegin); got != 1 {
		t.Fatalf(".github/copilot-instructions.md holds %d managed sections, want 1:\n%s", got, body)
	}

	reports, err := ApplyGuidanceReport(testSpec, GuidanceRequest{Root: root, Harness: "copilot-jetbrains", Removing: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 1 || reports[0].Changed || !slices.Equal(reports[0].KeptFor, []string{"copilot"}) {
		t.Fatalf("removing one Copilot harness reports = %+v", reports)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("copilot-instructions.md disappeared while copilot still uses it: %v", err)
	}

	if _, err := ApplyGuidance(testSpec, GuidanceRequest{Root: root, Harness: "copilot,copilot-jetbrains", Removing: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("copilot-instructions.md still exists after removing every embedded harness that uses it: %v", err)
	}
}

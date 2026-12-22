package install

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
	"github.com/phillarmonic/mcpinstall/platform/copilotjetbrains"
)

const guidanceAll = "all"

// ErrUnknownGuidanceHarness reports a requested harness that has no embedded
// guidance file. Callers can use errors.Is to treat it as a usage error.
var ErrUnknownGuidanceHarness = errors.New("unknown guidance harness")

// ErrInvalidGuidanceHarness reports a malformed harness list such as an empty
// comma-separated entry. Callers can use errors.Is to treat it as a usage error.
var ErrInvalidGuidanceHarness = errors.New("invalid guidance harness")

// GuidanceRequest describes one project or user-level guidance install or
// uninstall. An empty Harness selects every embedded file.
type GuidanceRequest struct {
	Root     string
	Harness  string
	Force    bool
	DryRun   bool
	Removing bool
	Global   bool
}

type guidanceDest struct {
	rel     string
	managed bool
}

type guidanceItem struct {
	harness  string
	filename string
}

// GuidanceReport describes the outcome at one resolved guidance destination.
type GuidanceReport struct {
	// Harnesses are the selected harness names sharing this destination, in
	// name order.
	Harnesses []string
	// Path is the resolved destination file.
	Path string
	// KeptFor names the harnesses whose bodies stay in a shared managed section
	// after a partial uninstall. Changed is also true when the removed harness's
	// own body was taken out of that section.
	KeptFor []string
	// Changed is true when the destination was written or removed, or would
	// be under a dry run.
	Changed bool
}

// WriteGuidance writes agent guidance files for a spec to a project root.
func WriteGuidance(spec mcpinstall.Spec, root, harness string) (map[string]string, error) {
	return ApplyGuidance(spec, GuidanceRequest{Root: root, Harness: harness})
}

// ApplyGuidance installs or removes the spec's agent guidance files.
// Returns a map of changed files keyed by the harness names that share each
// destination, joined with ", ".
func ApplyGuidance(spec mcpinstall.Spec, req GuidanceRequest) (map[string]string, error) {
	reports, err := ApplyGuidanceReport(spec, req)
	results := make(map[string]string)
	for _, report := range reports {
		if report.Changed {
			results[guidanceLabel(report.Harnesses)] = report.Path
		}
	}
	if err != nil {
		return results, err
	}
	return results, nil
}

// ApplyGuidanceReport installs or removes the spec's agent guidance files and
// returns one report per resolved destination, naming every selected harness
// that maps to it.
func ApplyGuidanceReport(spec mcpinstall.Spec, req GuidanceRequest) ([]GuidanceReport, error) {
	if spec.Guidance == nil {
		return nil, errors.New("guidance: the spec embeds no guidance")
	}

	names, stems, err := guidanceFiles(spec)
	if err != nil {
		return nil, err
	}

	requested, err := catalog.ResolveListWith(req.Harness, guidanceAll, func(entry, fallback string) ([]string, error) {
		return resolveGuidanceHarness(entry, fallback, stems)
	})
	if err != nil {
		if errors.Is(err, ErrUnknownGuidanceHarness) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", ErrInvalidGuidanceHarness, err)
	}
	selected := make(map[string]bool, len(requested))
	for _, harnessName := range requested {
		selected[harnessName] = true
	}

	type groupKey struct {
		path    string
		managed bool
	}
	type group struct {
		key     groupKey
		dest    guidanceDest
		outPath string
		items   []guidanceItem
	}

	groups := make([]*group, 0, len(requested))
	byKey := make(map[groupKey]*group, len(requested))
	embeddedByKey := make(map[groupKey][]guidanceItem)
	for _, filename := range names {
		harnessName := strings.TrimSuffix(filename, filepath.Ext(filename))
		dest, outPath := guidanceDestination(spec, harnessName, req.Global, req.Root)
		key := groupKey{path: outPath, managed: dest.managed}
		entry := guidanceItem{harness: harnessName, filename: filename}
		embeddedByKey[key] = append(embeddedByKey[key], entry)
		if !selected[harnessName] {
			continue
		}
		current, ok := byKey[key]
		if !ok {
			current = &group{key: key, dest: dest, outPath: outPath}
			byKey[key] = current
			groups = append(groups, current)
		}
		current.items = append(current.items, entry)
	}

	reports := make([]GuidanceReport, 0, len(groups))
	for _, current := range groups {
		slices.SortFunc(current.items, func(a, b guidanceItem) int {
			return strings.Compare(a.harness, b.harness)
		})
		harnesses := make([]string, 0, len(current.items))
		for _, entry := range current.items {
			harnesses = append(harnesses, entry.harness)
		}
		report := GuidanceReport{Harnesses: harnesses, Path: current.outPath}

		switch {
		case req.Removing && current.dest.managed:
			changed, keptFor, removeErr := removeManagedGuidance(spec, req, selected, embeddedByKey[current.key], current.outPath)
			if removeErr != nil {
				return append(reports, report), removeErr
			}
			report.Changed = changed
			report.KeptFor = keptFor
		case req.Removing:
			changed, applyErr := applyWholeGuidance(spec, req, current.dest.rel, current.items[0].filename, current.outPath)
			if applyErr != nil {
				return append(reports, report), applyErr
			}
			report.Changed = changed
		case current.dest.managed:
			changed, applyErr := applyManagedGuidance(spec, req, current.items, embeddedByKey[current.key], current.outPath)
			if applyErr != nil {
				return append(reports, report), applyErr
			}
			report.Changed = changed
		default:
			changed, applyErr := applyWholeGuidance(spec, req, current.dest.rel, current.items[0].filename, current.outPath)
			if applyErr != nil {
				return append(reports, report), applyErr
			}
			report.Changed = changed
		}
		reports = append(reports, report)
	}

	// The project rule used to live at .cursor/instructions.md. Writing the
	// new .cursor/rules/<marker>.mdc location migrates and removes that file
	// only when its bytes are ours, so a hand-written instructions.md survives.
	if !req.Global && selected["cursor"] {
		removed, migrateErr := removePriorCursorProjectGuidance(spec, req.Root, req.DryRun)
		if migrateErr != nil {
			return reports, migrateErr
		}
		if removed {
			for i := range reports {
				if slices.Contains(reports[i].Harnesses, "cursor") {
					reports[i].Changed = true
				}
			}
		}
	}

	return reports, nil
}

func priorCursorProjectGuidancePath(root string) string {
	return filepath.Join(root, ".cursor", "instructions.md")
}

// removePriorCursorProjectGuidance removes the old project cursor guidance
// file only when it is ours: it carries the current managed marker or is
// byte-for-byte the embedded cursor guidance the previous writer copied there.
func removePriorCursorProjectGuidance(spec mcpinstall.Spec, root string, dryRun bool) (bool, error) {
	path := priorCursorProjectGuidancePath(root)
	// #nosec G304 -- path is under the requested guidance root
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	owned := carriesManagedMarker(data, spec.Marker)
	if !owned {
		content, readErr := readGuidanceFile(spec, "cursor.md")
		owned = readErr == nil && bytes.Equal(data, content)
	}
	if !owned {
		return false, nil
	}
	if dryRun {
		return true, nil
	}
	// #nosec G304 -- path is under the requested guidance root
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("remove %s: %w", path, err)
	}
	return true, nil
}

func guidanceLabel(harnesses []string) string {
	return strings.Join(harnesses, ", ")
}

func guidanceDestination(spec mcpinstall.Spec, harnessName string, global bool, root string) (guidanceDest, string) {
	if harnessName == "copilot-jetbrains" && global {
		// Resolve the plugin directory through the same function the MCP
		// adapter uses, so guidance and mcp.json always land together.
		rel := filepath.Join(copilotjetbrains.ConfigDirFor(runtime.GOOS, root, os.Getenv), "global-copilot-instructions.md")
		return guidanceDest{rel: rel, managed: true}, rel
	}
	dest := guidanceDestFor(spec, harnessName, global)
	outPath := dest.rel
	if !filepath.IsAbs(outPath) {
		outPath = filepath.Join(root, outPath)
	}
	return dest, outPath
}

// GuidanceHarnesses returns the sorted harness stems embedded by the spec.
// It returns nil when the spec embeds no readable guidance directory.
func GuidanceHarnesses(spec mcpinstall.Spec) []string {
	if spec.Guidance == nil {
		return nil
	}
	_, stems, err := guidanceFiles(spec)
	if err != nil {
		return nil
	}
	return stems
}

func guidanceFiles(spec mcpinstall.Spec) ([]string, []string, error) {
	entries, err := fs.ReadDir(spec.Guidance, spec.SourceDir())
	if err != nil {
		return nil, nil, fmt.Errorf("read guidance directory: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	slices.Sort(names)

	stems := make([]string, 0, len(names))
	for _, filename := range names {
		stems = append(stems, strings.TrimSuffix(filename, filepath.Ext(filename)))
	}
	return names, stems, nil
}

func resolveGuidanceHarness(entry, fallback string, stems []string) ([]string, error) {
	name := normalizeGuidanceHarness(entry)
	if name == "" {
		name = normalizeGuidanceHarness(fallback)
	}
	if name == guidanceAll {
		return stems, nil
	}
	if !slices.Contains(stems, name) {
		available := guidanceAll
		if len(stems) > 0 {
			available = strings.Join(stems, ", ") + ", or " + guidanceAll
		}
		return nil, fmt.Errorf("%w %q (available: %s)", ErrUnknownGuidanceHarness, name, available)
	}
	return []string{name}, nil
}

func applyWholeGuidance(spec mcpinstall.Spec, req GuidanceRequest, rel, filename, outPath string) (bool, error) {
	if req.Removing {
		if _, statErr := os.Stat(outPath); errors.Is(statErr, os.ErrNotExist) {
			return false, nil
		} else if statErr != nil {
			return false, fmt.Errorf("stat %s: %w", outPath, statErr)
		}
		if !req.DryRun {
			if err := os.Remove(outPath); err != nil {
				return false, fmt.Errorf("remove %s: %w", outPath, err)
			}
		}
		return true, nil
	}

	if _, statErr := os.Stat(outPath); statErr == nil && !req.Force {
		return false, nil
	}

	content, err := readEncodedGuidance(spec, filename, rel)
	if err != nil {
		return false, err
	}
	return writeGuidanceFile(req.DryRun, outPath, content)
}

func applyManagedGuidance(spec mcpinstall.Spec, req GuidanceRequest, selectedItems, embeddedItems []guidanceItem, outPath string) (bool, error) {
	existing, err := readExistingGuidance(outPath)
	if err != nil {
		return false, err
	}
	begin, end := managedMarkers(spec.Marker)

	// Keep another embedded harness's body when it is already in the shared
	// section, so installing harnesses one at a time still converges on both.
	byHarness := make(map[string]guidanceItem, len(selectedItems))
	for _, item := range selectedItems {
		byHarness[item.harness] = item
	}
	installed, err := installedGuidance(spec, managedSectionBody(existing, begin, end), embeddedItems, outPath)
	if err != nil {
		return false, err
	}
	for _, item := range installed {
		byHarness[item.harness] = item
	}
	items := make([]guidanceItem, 0, len(byHarness))
	for _, item := range byHarness {
		items = append(items, item)
	}
	slices.SortFunc(items, func(a, b guidanceItem) int {
		return strings.Compare(a.harness, b.harness)
	})

	content, err := composeManagedGuidance(spec, items, outPath)
	if err != nil {
		return false, err
	}
	next, changed := upsertManaged(existing, content, begin, end)
	if !changed {
		return false, nil
	}
	return writeGuidanceFile(req.DryRun, outPath, next)
}

func managedSectionBody(existing []byte, begin, endMark string) string {
	if _, _, ok := markedSpan(existing, begin, endMark); !ok {
		return ""
	}
	text := string(existing)
	start := strings.Index(text, begin) + len(begin)
	endAt := strings.Index(text, endMark)
	if endAt < start {
		return ""
	}
	return text[start:endAt]
}

// installedGuidance returns the embedded items whose current body is in a
// managed section. Longer bodies are matched first and cut out, so a body that
// is part of another one only counts when it is present in its own right.
// Harnesses with identical bodies cannot be told apart and are all returned.
func installedGuidance(spec mcpinstall.Spec, section string, items []guidanceItem, outPath string) ([]guidanceItem, error) {
	section = strings.TrimRight(strings.TrimPrefix(section, "\n"), "\n")
	if section == "" {
		return nil, nil
	}
	byBody := make(map[string][]guidanceItem, len(items))
	bodies := make([]string, 0, len(items))
	for _, item := range items {
		content, err := readEncodedGuidance(spec, item.filename, filepath.Base(outPath))
		if err != nil {
			return nil, err
		}
		body := strings.TrimRight(string(content), "\n")
		if body == "" {
			continue
		}
		if _, seen := byBody[body]; !seen {
			bodies = append(bodies, body)
		}
		byBody[body] = append(byBody[body], item)
	}
	slices.SortStableFunc(bodies, func(a, b string) int { return len(b) - len(a) })

	var installed []guidanceItem
	for _, body := range bodies {
		rest, found := cutGuidanceBody(section, body)
		if !found {
			continue
		}
		section = rest
		installed = append(installed, byBody[body]...)
	}
	slices.SortFunc(installed, func(a, b guidanceItem) int {
		return strings.Compare(a.harness, b.harness)
	})
	return installed, nil
}

// cutGuidanceBody replaces the first occurrence of body that is delimited the
// way composeManagedGuidance joins bodies: by a blank line or a section edge.
func cutGuidanceBody(section, body string) (string, bool) {
	for offset := 0; ; {
		at := strings.Index(section[offset:], body)
		if at < 0 {
			return section, false
		}
		start := offset + at
		before, after := section[:start], section[start+len(body):]
		if (before == "" || strings.HasSuffix(before, "\n\n")) && (after == "" || strings.HasPrefix(after, "\n\n")) {
			return before + "\x00" + after, true
		}
		offset = start + 1
	}
}

// composeManagedGuidance combines the selected harness bodies for one managed
// destination. Identical bodies appear once, in harness-name order, and
// distinct bodies are separated by a blank line.
func composeManagedGuidance(spec mcpinstall.Spec, items []guidanceItem, outPath string) ([]byte, error) {
	parts := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		content, err := readEncodedGuidance(spec, item.filename, filepath.Base(outPath))
		if err != nil {
			return nil, err
		}
		body := strings.TrimRight(string(content), "\n")
		if seen[body] {
			continue
		}
		seen[body] = true
		parts = append(parts, body)
	}
	return []byte(strings.Join(parts, "\n\n")), nil
}

// removeManagedGuidance takes the selected harnesses out of a managed section.
// The section stays, holding only the other bodies, when an unselected harness
// is installed in it. Otherwise the whole section goes, including one whose
// bodies come from an older version and match nothing embedded now.
func removeManagedGuidance(spec mcpinstall.Spec, req GuidanceRequest, selected map[string]bool, embeddedItems []guidanceItem, outPath string) (bool, []string, error) {
	existing, err := readExistingGuidance(outPath)
	if err != nil {
		return false, nil, err
	}
	if existing == nil {
		return false, nil, nil
	}
	begin, end := managedMarkers(spec.Marker)
	if _, _, found := markedSpan(existing, begin, end); !found {
		return false, nil, nil
	}
	installed, err := installedGuidance(spec, managedSectionBody(existing, begin, end), embeddedItems, outPath)
	if err != nil {
		return false, nil, err
	}
	remaining := slices.DeleteFunc(installed, func(item guidanceItem) bool { return selected[item.harness] })
	if len(remaining) > 0 {
		keptFor := make([]string, 0, len(remaining))
		for _, item := range remaining {
			keptFor = append(keptFor, item.harness)
		}
		content, composeErr := composeManagedGuidance(spec, remaining, outPath)
		if composeErr != nil {
			return false, nil, composeErr
		}
		next, changed := upsertManaged(existing, content, begin, end)
		if !changed {
			return false, keptFor, nil
		}
		changed, err = writeGuidanceFile(req.DryRun, outPath, next)
		return changed, keptFor, err
	}

	next, _ := removeManaged(existing, begin, end)
	if req.DryRun {
		return true, nil, nil
	}
	if len(next) == 0 {
		if removeErr := os.Remove(outPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return false, nil, fmt.Errorf("remove %s: %w", outPath, removeErr)
		}
		return true, nil, nil
	}
	changed, err := writeGuidanceFile(false, outPath, next)
	if err != nil {
		return false, nil, err
	}
	return changed, nil, nil
}

func readExistingGuidance(outPath string) ([]byte, error) {
	// #nosec G304 -- dest is under the requested guidance root
	existing, err := os.ReadFile(outPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", outPath, err)
	}
	return existing, nil
}

// readGuidanceFile joins with path rather than filepath: fs.FS names use forward
// slashes on every platform, and an embedded file is not found otherwise.
func readGuidanceFile(spec mcpinstall.Spec, filename string) ([]byte, error) {
	return fs.ReadFile(spec.Guidance, path.Join(spec.SourceDir(), filename))
}

func readEncodedGuidance(spec mcpinstall.Spec, filename, rel string) ([]byte, error) {
	content, err := readGuidanceFile(spec, filename)
	if err != nil {
		return nil, fmt.Errorf("read guidance file %s: %w", filename, err)
	}
	return encodeGuidance(spec, rel, content), nil
}

func writeGuidanceFile(dryRun bool, outPath string, content []byte) (bool, error) {
	if dryRun {
		return true, nil
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o750); err != nil {
		return false, fmt.Errorf("create %s directory: %w", filepath.Dir(outPath), err)
	}
	// #nosec G304 G703 -- dest is under the requested guidance root
	if err := os.WriteFile(outPath, content, 0o600); err != nil {
		return false, fmt.Errorf("write %s: %w", outPath, err)
	}
	return true, nil
}

func normalizeGuidanceHarness(name string) string {
	folded := strings.ToLower(strings.TrimSpace(name))
	folded = strings.ReplaceAll(folded, "_", "-")
	folded = strings.Join(strings.Fields(folded), "-")
	switch folded {
	case "openai", "chatgpt", "chat-gpt":
		return "codex"
	default:
		return folded
	}
}

func guidanceDestFor(spec mcpinstall.Spec, harnessName string, global bool) guidanceDest {
	switch {
	// Grok Build desktop (formerly Cursor) reads project and global rules from
	// .cursor/rules/*.mdc. Both scopes use the historical .cursor directory.
	case harnessName == "cursor":
		return guidanceDest{rel: filepath.Join(".cursor", "rules", spec.CursorRule())}
	case harnessName == "codex" && global:
		return guidanceDest{rel: filepath.Join(".codex", "AGENTS.md"), managed: true}
	case harnessName == "codex":
		return guidanceDest{rel: "AGENTS.md", managed: true}
	// OpenCode reads AGENTS.md, the same file Codex uses, so both harnesses
	// share one managed section rather than competing for the file: the body is
	// identical, and upsertManaged rewrites the section in place. The
	// user-level copy lives beside OpenCode's own configuration.
	case harnessName == "opencode" && global:
		return guidanceDest{rel: filepath.Join(".config", "opencode", "AGENTS.md"), managed: true}
	case harnessName == "opencode":
		return guidanceDest{rel: "AGENTS.md", managed: true}
	// Claude Code reads ~/.claude/CLAUDE.md as user memory and
	// .claude/CLAUDE.md as project memory. Copilot CLI also reads the project
	// file, so both harnesses share one managed section there.
	case harnessName == "claude":
		return guidanceDest{rel: filepath.Join(".claude", "CLAUDE.md"), managed: true}
	// Copilot CLI reads ~/.copilot/copilot-instructions.md as personal
	// instructions. The repository file is the one both Copilot CLI and
	// Copilot in VS Code read.
	case harnessName == "copilot" && global:
		return guidanceDest{rel: filepath.Join(".copilot", "copilot-instructions.md"), managed: true}
	case harnessName == "copilot":
		return guidanceDest{rel: filepath.Join(".github", "copilot-instructions.md"), managed: true}
	// Copilot for JetBrains reads the same repository file, plus its own
	// global-copilot-instructions.md in the plugin's configuration directory.
	// guidanceDestination resolves that directory through
	// copilotjetbrains.ConfigDirFor; this relative path is the no-environment
	// fallback legacy cleanup uses when it deliberately ignores env vars.
	case harnessName == "copilot-jetbrains" && global:
		base := filepath.Join(".config", "github-copilot", "intellij")
		if runtime.GOOS == "windows" {
			base = filepath.Join("AppData", "Local", "github-copilot", "intellij")
		}
		return guidanceDest{rel: filepath.Join(base, "global-copilot-instructions.md"), managed: true}
	case harnessName == "copilot-jetbrains":
		return guidanceDest{rel: filepath.Join(".github", "copilot-instructions.md"), managed: true}
	default:
		return guidanceDest{rel: filepath.Join("."+harnessName, "instructions.md")}
	}
}

func encodeGuidance(spec mcpinstall.Spec, rel string, body []byte) []byte {
	if filepath.Ext(rel) != ".mdc" {
		return body
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("description: ")
	b.WriteString(spec.CursorDescription())
	b.WriteString("\nalwaysApply: true\n---\n\n")
	b.Write(body)
	return []byte(b.String())
}

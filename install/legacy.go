package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/phillarmonic/mcpinstall"
)

// legacyFile is one pre-rename guidance path under a scope root.
// Named files are deleted whenever they exist. Managed destinations strip the
// legacy marker sections and leave the rest of the file. Every other file is
// deleted only when its body names a legacy server as a whole name.
type legacyFile struct {
	rel     string
	named   bool
	markers bool
}

// RemoveLegacyGuidance deletes and strips guidance left by a former server
// name under root for both project and global layouts. Current guidance files
// are left in place. Paths in the result are displayed relative to root. A dry
// run reports the same paths and writes nothing. A spec with no LegacyNames is
// a no-op.
func RemoveLegacyGuidance(spec mcpinstall.Spec, root string, dryRun bool) ([]string, error) {
	return removeLegacyGuidance(spec, root, true, true, false, dryRun)
}

// RemoveLegacyGuidanceForScope cleans legacy guidance for one scope under root.
// Global scope resolves absolute destinations such as the JetBrains plugin
// configuration directory through the same environment as guidance writes.
func RemoveLegacyGuidanceForScope(spec mcpinstall.Spec, root string, global, dryRun bool) ([]string, error) {
	return removeLegacyGuidance(spec, root, !global, global, true, dryRun)
}

func removeLegacyGuidance(spec mcpinstall.Spec, root string, includeProject, includeGlobal, honorEnv, dryRun bool) ([]string, error) {
	if len(spec.LegacyNames) == 0 || spec.Guidance == nil {
		return nil, nil
	}

	names, _, err := guidanceFiles(spec)
	if err != nil {
		return nil, err
	}

	var changed []string
	for _, target := range legacyTargets(spec, names, root, includeProject, includeGlobal, honorEnv) {
		hit, hitErr := removeLegacyFile(spec, target.rel, target, dryRun)
		if hitErr != nil {
			return changed, hitErr
		}
		if hit {
			changed = append(changed, FormatPath(root, target.rel))
		}
	}
	return changed, nil
}

func legacyTargets(spec mcpinstall.Spec, filenames []string, root string, includeProject, includeGlobal, honorEnv bool) []legacyFile {
	targets := make([]legacyFile, 0, len(filenames)*2+len(spec.LegacyNames))
	index := make(map[string]int, len(filenames)*2+len(spec.LegacyNames))
	add := func(path string, named, markers bool) {
		clean := filepath.Clean(path)
		if at, ok := index[clean]; ok {
			targets[at].named = targets[at].named || named
			targets[at].markers = targets[at].markers || markers
			return
		}
		index[clean] = len(targets)
		targets = append(targets, legacyFile{rel: clean, named: named, markers: markers})
	}

	// Legacy Grok Build desktop (formerly Cursor) rules used the former name
	// in the rules directory. Its old project instructions file is a
	// historical location too.
	cursorRule := guidanceDestFor(spec, "cursor", true)
	for _, name := range spec.LegacyNames {
		if name == "" || name == spec.Marker {
			continue
		}
		rule := filepath.Join(filepath.Dir(cursorRule.rel), name+".mdc")
		add(legacyUnderRoot(root, rule), true, false)
	}
	if includeProject {
		add(legacyUnderRoot(root, filepath.Join(".cursor", "instructions.md")), false, false)
	}

	for _, filename := range filenames {
		harness := strings.TrimSuffix(filename, filepath.Ext(filename))
		if includeProject && harness != "cursor" {
			dest := guidanceDestFor(spec, harness, false)
			add(legacyUnderRoot(root, dest.rel), false, dest.managed)
		}
		if !includeGlobal || harness == "cursor" {
			// The current Grok Build desktop rule is whole-file guidance owned by
			// this tool, so only the old named rules and instructions file are legacy
			// targets.
			continue
		}
		dest := guidanceDestFor(spec, harness, true)
		path := legacyUnderRoot(root, dest.rel)
		if honorEnv {
			_, path = guidanceDestination(spec, harness, true, root)
		}
		add(path, false, dest.managed)
	}
	return targets
}

func legacyUnderRoot(root, rel string) string {
	if filepath.IsAbs(rel) {
		if volume := filepath.VolumeName(rel); volume != "" {
			rel = strings.TrimPrefix(rel, volume)
		}
		rel = strings.TrimLeft(rel, string(filepath.Separator))
	}
	return filepath.Join(root, rel)
}

func removeLegacyFile(spec mcpinstall.Spec, path string, target legacyFile, dryRun bool) (bool, error) {
	// #nosec G304 -- path is under the scope root the caller asked to clean
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read %s: %w", path, err)
	}

	switch {
	case target.named:
		if carriesManagedMarker(data, spec.Marker) {
			return false, nil
		}
		return deleteLegacy(path, dryRun)
	case target.markers:
		return stripLegacyMarkers(spec, path, data, dryRun)
	default:
		if carriesManagedMarker(data, spec.Marker) {
			return false, nil
		}
		for _, name := range spec.LegacyNames {
			if name == "" || name == spec.Marker {
				continue
			}
			if containsWholeName(string(data), name) {
				return deleteLegacy(path, dryRun)
			}
		}
		return false, nil
	}
}

func stripLegacyMarkers(spec mcpinstall.Spec, path string, data []byte, dryRun bool) (bool, error) {
	next := data
	changed := false
	for _, name := range spec.LegacyNames {
		if name == "" || name == spec.Marker {
			continue
		}
		begin, end := managedMarkers(name)
		for {
			updated, found := removeMarked(next, begin, end)
			if !found {
				break
			}
			changed = true
			next = updated
		}
	}
	if !changed {
		return false, nil
	}
	if dryRun {
		return true, nil
	}
	if len(next) == 0 {
		if carriesManagedMarker(data, spec.Marker) {
			return false, nil
		}
		return deleteLegacy(path, false)
	}
	// #nosec G703 -- path is under the scope root the caller asked to clean
	if writeErr := os.WriteFile(path, next, 0o600); writeErr != nil {
		return false, fmt.Errorf("write %s: %w", path, writeErr)
	}
	return true, nil
}

func carriesManagedMarker(data []byte, marker string) bool {
	if marker == "" {
		return false
	}
	begin, end := managedMarkers(marker)
	text := string(data)
	return strings.Contains(text, begin) || strings.Contains(text, end)
}

func containsWholeName(body, name string) bool {
	if name == "" {
		return false
	}
	for offset := 0; offset < len(body); {
		at := strings.Index(body[offset:], name)
		if at < 0 {
			return false
		}
		start := offset + at
		end := start + len(name)
		if legacyBoundaryOK(body, start, end) {
			return true
		}
		offset = start + 1
	}
	return false
}

func legacyBoundaryOK(body string, start, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(body[:start])
		if isLegacyNameRune(r) {
			return false
		}
	}
	if end < len(body) {
		r, _ := utf8.DecodeRuneInString(body[end:])
		if isLegacyNameRune(r) {
			return false
		}
	}
	return true
}

func isLegacyNameRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-'
}

func deleteLegacy(path string, dryRun bool) (bool, error) {
	if dryRun {
		return true, nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("remove %s: %w", path, err)
	}
	return true, nil
}

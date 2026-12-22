package opencode

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// retiredGlobalConfig is a global filename mcpinstall 0.3.0 wrote when it was
// the only one present. It is cleaned up but never chosen for a new entry.
const retiredGlobalConfig = "config.json"

// existingConfigs returns every existing file that may hold a managed entry.
// Releases up to 0.3.0 probed the candidates in a different order, so an entry
// can sit in a file other than the one ConfigPath selects now.
func existingConfigs(target platform.Target) ([]string, error) {
	dir, names := target.Root, projectCandidates
	if target.Scope == platform.ScopeGlobal {
		dir = configDir(target.Root)
		names = append(append([]string{}, globalCandidates...), retiredGlobalConfig)
	}
	paths := make([]string, 0, len(names))
	for _, name := range names {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		switch {
		case err == nil && !info.IsDir():
			paths = append(paths, path)
		case err != nil && !errors.Is(err, os.ErrNotExist):
			return nil, err
		}
	}
	return paths, nil
}

// InstallV2 writes entry to the configuration file ConfigPath selects, then
// removes equal managed entries from the other files. A differing entry there
// is kept with a warning unless opts.Force is set.
func InstallV2(target platform.Target, label string, opts common.Options, entry map[string]any) ([]string, []string, error) {
	path, err := ConfigPath(target)
	if err != nil {
		return nil, nil, err
	}
	changed, warning, err := UpsertV2(path, label, opts, entry)
	if err != nil {
		return nil, nil, err
	}
	paths, warnings := common.Paths(path, changed), common.Warnings(warning)
	if warning != "" {
		// The entry was not written, so another file may hold the only copy.
		return paths, warnings, nil
	}

	others, err := existingConfigs(target)
	if err != nil {
		return nil, nil, err
	}
	for _, other := range others {
		if sameFile(path, other) {
			continue
		}
		changed, warning, err = removeStaleEntry(other, label, opts, entry)
		if err != nil {
			return nil, nil, err
		}
		paths = append(paths, common.Paths(other, changed)...)
		warnings = append(warnings, common.Warnings(warning)...)
	}
	return paths, warnings, nil
}

// RemoveAll deletes name in both shapes from every existing configuration file.
func RemoveAll(target platform.Target, label, name string, opts common.Options) ([]string, []string, error) {
	configs, err := existingConfigs(target)
	if err != nil {
		return nil, nil, err
	}
	var paths, warnings []string
	for _, path := range configs {
		changed, warning, removeErr := RemoveBoth(path, label, name, opts)
		if removeErr != nil {
			return nil, nil, removeErr
		}
		paths = append(paths, common.Paths(path, changed)...)
		warnings = append(warnings, common.Warnings(warning)...)
	}
	return paths, warnings, nil
}

// removeStaleEntry removes the server from a file that is not the install
// destination. A file that cannot be parsed is left alone.
func removeStaleEntry(path, label string, opts common.Options, entry map[string]any) (bool, string, error) {
	cfg, malformed, err := common.ReadJSONObject(path)
	if err != nil {
		return false, "", err
	}
	mcp, ok := cfg["mcp"].(map[string]any)
	if malformed || !ok {
		return false, "", nil
	}
	legacy, hasV1 := legacyEntry(mcp, opts.ServerName)
	servers, _ := mcp["servers"].(map[string]any)
	current, hasV2 := servers[opts.ServerName]
	if !hasV1 && !hasV2 {
		return false, "", nil
	}
	differs := hasV1 && !common.EqualValues(legacy, serverEntry(opts)) ||
		hasV2 && !common.EqualValues(current, entry)
	if differs && !opts.Force {
		return false, common.KeptDifferentWarning(label, path), nil
	}
	return RemoveBoth(path, label, opts.ServerName, opts)
}

// sameFile reports whether both paths reach one file, including through a
// symlink, so cleanup never removes the entry that was just written.
func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	aInfo, aErr := os.Stat(a)
	bInfo, bErr := os.Stat(b)
	return aErr == nil && bErr == nil && os.SameFile(aInfo, bInfo)
}

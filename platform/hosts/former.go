package hosts

import (
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// installWithFormer writes a JSONTop server into path and migrates the copy an
// earlier release left in the former file.
//
// A server found in the former file, when path lacks it and --force is not set,
// moves into path exactly as it was, so a user's customisation such as env is
// kept. The requested entry is written instead under --force, or when path
// already has the server. The former entry is deleted only after path was
// written, and not when path was preserved. A malformed former file is kept
// with a warning. A former entry that is not an object is left alone.
func (d Descriptor) installWithFormer(target platform.Target, path string, opts common.Options, entry map[string]any) ([]string, []string, error) {
	former, err := d.FormerPath(target)
	if err != nil {
		return nil, nil, err
	}
	name := opts.ServerName
	var warnings []string

	formerCfg, formerMalformed, err := common.ReadJSONObject(former)
	if err != nil {
		return nil, nil, err
	}
	var formerEntry map[string]any
	if formerMalformed {
		warnings = append(warnings, common.PreservedWarning(d.Label, former, "the former file is not valid JSON"))
	} else {
		formerEntry = serverEntry(formerCfg, d.Key, name)
	}

	newCfg, _, err := common.ReadJSONObject(path)
	if err != nil {
		return nil, nil, err
	}
	adopt := formerEntry != nil && !serverPresent(newCfg, d.Key, name) && !opts.Force
	server := entry
	if adopt {
		server = formerEntry
	}

	// The new file is written first.
	changed, warning, err := common.UpsertMCPServerInKeyOnly(path, d.Label, d.Key, name, server, opts)
	if err != nil {
		return nil, nil, err
	}
	paths := common.Paths(path, changed)
	warnings = append(warnings, common.Warnings(warning)...)
	preserved := common.IsPreservedWarning(warning)
	if adopt && !preserved && !common.EqualValues(formerEntry, entry) {
		warnings = append(warnings, common.KeptDifferentWarning(d.Label, path))
	}
	if formerEntry == nil || preserved {
		return paths, warnings, nil
	}

	formerPaths, formerWarnings, err := d.removeFormer(target, opts, name)
	if err != nil {
		return nil, nil, err
	}
	return append(paths, formerPaths...), append(warnings, formerWarnings...), nil
}

// removeFormer deletes name from the former file, keeping every other key and
// server, and removes the file once nothing is left in it.
func (d Descriptor) removeFormer(target platform.Target, opts common.Options, name string) ([]string, []string, error) {
	former, err := d.FormerPath(target)
	if err != nil {
		return nil, nil, err
	}
	changed, warning, err := common.RemoveMCPServerInKeyOnly(former, d.Label, d.Key, name, opts)
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(former, changed), common.Warnings(warning), nil
}

// serverEntry returns the object stored under servers[name], or nil when the
// servers table or the entry is absent or not an object.
func serverEntry(cfg map[string]any, key, name string) map[string]any {
	servers, _ := cfg[key].(map[string]any)
	entry, _ := servers[name].(map[string]any)
	return entry
}

// serverPresent reports whether the servers table under key holds name at all.
func serverPresent(cfg map[string]any, key, name string) bool {
	servers, ok := cfg[key].(map[string]any)
	if !ok {
		return false
	}
	_, present := servers[name]
	return present
}

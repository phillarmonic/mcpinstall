package opencode

import (
	"fmt"

	"github.com/phillarmonic/mcpinstall/platform/common"
)

// UpsertV2 merges entry into mcp.servers. An equal managed V1 entry under mcp
// is migrated by removing it and writing the V2 shape; a differing V1 entry is
// preserved with a warning unless opts.Force asks for it to be replaced.
func UpsertV2(path, label string, opts common.Options, entry map[string]any) (bool, string, error) {
	cfg, malformed, err := common.ReadJSONObject(path)
	if err != nil {
		return false, "", err
	}
	if malformed {
		return false, fmt.Sprintf("preserved existing %s %s because the file is not valid JSON", label, path), nil
	}

	mcp := map[string]any{}
	if existing, ok := cfg["mcp"]; ok {
		object, ok := existing.(map[string]any)
		if !ok {
			return false, fmt.Sprintf("preserved existing %s %s because mcp is not a JSON object", label, path), nil
		}
		mcp = object
	} else {
		cfg["mcp"] = mcp
	}

	servers := map[string]any{}
	if existing, ok := mcp["servers"]; ok {
		object, ok := existing.(map[string]any)
		if !ok {
			return false, fmt.Sprintf("preserved existing %s %s because mcp.servers is not a JSON object", label, path), nil
		}
		servers = object
	}

	legacy, hasLegacy := legacyEntry(mcp, opts.ServerName)
	legacyMatches := hasLegacy && common.EqualValues(legacy, serverEntry(opts))

	if existing, hasV2 := servers[opts.ServerName]; hasV2 {
		if opts.Force {
			servers[opts.ServerName] = entry
			if hasLegacy {
				delete(mcp, opts.ServerName)
			}
			mcp["servers"] = servers
			changed, _, writeErr := common.WriteJSON(path, cfg, opts)
			return changed, "", writeErr
		}
		if !common.EqualValues(existing, entry) || (hasLegacy && !legacyMatches) {
			return false, common.KeptDifferentWarning(label, path), nil
		}
		if hasLegacy {
			delete(mcp, opts.ServerName)
			changed, _, writeErr := common.WriteJSON(path, cfg, opts)
			return changed, "", writeErr
		}
		return false, "", nil
	}

	if hasLegacy && !opts.Force && !legacyMatches {
		return false, common.KeptDifferentWarning(label, path), nil
	}
	if hasLegacy {
		delete(mcp, opts.ServerName)
	}
	servers[opts.ServerName] = entry
	mcp["servers"] = servers
	changed, _, err := common.WriteJSON(path, cfg, opts)
	return changed, "", err
}

// legacyEntry returns the V1 entry stored directly under mcp, if this server
// name is one. A server literally named "servers" cannot be distinguished from
// the V2 container, so it is never treated as a legacy entry.
func legacyEntry(mcp map[string]any, name string) (any, bool) {
	if name == "servers" {
		return nil, false
	}
	value, ok := mcp[name]
	return value, ok
}

// RemoveBoth deletes name from mcp.servers and from the V1 shape directly under
// mcp, so an uninstall cleans up whichever shape a previous install wrote.
// Containers emptied by the removal are pruned, and the file is deleted when
// nothing else remains.
func RemoveBoth(path, label, name string, opts common.Options) (bool, string, error) {
	cfg, malformed, err := common.ReadJSONObject(path)
	if err != nil {
		return false, "", err
	}
	if malformed {
		return false, fmt.Sprintf("preserved existing %s %s during uninstall because the file is not valid JSON", label, path), nil
	}
	if len(cfg) == 0 {
		return false, "", nil
	}

	mcpValue, ok := cfg["mcp"]
	if !ok {
		return false, "", nil
	}
	mcp, ok := mcpValue.(map[string]any)
	if !ok {
		return false, fmt.Sprintf("preserved existing %s %s during uninstall because mcp is not a JSON object", label, path), nil
	}

	changed := false
	if serversValue, exists := mcp["servers"]; exists {
		servers, ok := serversValue.(map[string]any)
		if !ok {
			return false, fmt.Sprintf("preserved existing %s %s during uninstall because mcp.servers is not a JSON object", label, path), nil
		}
		if _, exists := servers[name]; exists {
			delete(servers, name)
			changed = true
			if len(servers) == 0 {
				delete(mcp, "servers")
			}
		}
	}
	if name != "servers" {
		if _, exists := mcp[name]; exists {
			delete(mcp, name)
			changed = true
		}
	}
	if !changed {
		return false, "", nil
	}

	if len(mcp) == 0 {
		delete(cfg, "mcp")
	}
	if len(cfg) == 0 {
		if _, removeErr := common.RemoveFile(path, opts); removeErr != nil {
			return false, "", removeErr
		}
		return true, "", nil
	}
	changed, _, err = common.WriteJSON(path, cfg, opts)
	return changed, "", err
}

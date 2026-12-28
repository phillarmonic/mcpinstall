package cursor

import (
	"fmt"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

const (
	trustLabel   = "Grok Build desktop (formerly Cursor) permissions"
	allowlistKey = "mcpAllowlist"
)

// trustPath returns the permissions.json beside the host's mcp.json. The
// desktop app and its Agents Window read mcpAllowlist entries as server:tool.
func trustPath(target platform.Target) string {
	return target.Rel(".cursor", "permissions.json")
}

func trustEntry(server string) string {
	return server + ":*"
}

// Trust adds <server>:* to mcpAllowlist. Creating the key replaces the in-app
// allowlist, so that case is warned about.
func (Adapter) Trust(target platform.Target, opts common.Options) ([]string, []string, error) {
	path := trustPath(target)
	entry := trustEntry(opts.ServerName)
	created := false
	changed, warning, err := common.EditJSONObject(path, trustLabel, opts, func(cfg map[string]any) (bool, string) {
		created = cfg[allowlistKey] == nil
		added, ok := common.AddString(cfg, allowlistKey, entry)
		if !ok {
			return false, allowlistKey + " is not a list"
		}
		return added, ""
	})
	if err != nil {
		return nil, nil, err
	}
	warnings := common.Warnings(warning)
	if changed && created {
		warnings = append(warnings, fmt.Sprintf("%s in %s replaces the in-app MCP allowlist; add the approvals you made in the app to that file", allowlistKey, path))
	}
	return common.Paths(path, changed), warnings, nil
}

// Untrust removes <server>:* from mcpAllowlist.
func (Adapter) Untrust(target platform.Target, opts common.Options) ([]string, []string, error) {
	path := trustPath(target)
	entry := trustEntry(opts.ServerName)
	changed, warning, err := common.EditJSONObject(path, trustLabel, opts, func(cfg map[string]any) (bool, string) {
		removed, ok := common.RemoveString(cfg, allowlistKey, entry)
		if !ok {
			return false, allowlistKey + " is not a list"
		}
		return removed, ""
	})
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// TrustInfo reports that Grok Build desktop has a persistent trust writer.
func (Adapter) TrustInfo(platform.Scope) platform.TrustStatus {
	return platform.TrustStatus{Supported: true}
}

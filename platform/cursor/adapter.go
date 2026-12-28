// Package cursor distributes the MCP server into Grok Build desktop's
// (formerly Cursor) configuration. The catalog id and package name stay
// cursor so existing paths and callers keep working.
package cursor

import (
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// Adapter implements platform.Adapter for Grok Build desktop (formerly
// Cursor).
type Adapter struct{}

// Name is the catalog name used to select this adapter.
func (Adapter) Name() string { return "cursor" }

// Status reports that Grok Build desktop (formerly Cursor) has a
// machine-readable MCP configuration.
func (Adapter) Status() platform.AdapterStatus {
	return platform.AdapterStatus{
		Supported: true,
		Capabilities: platform.Capabilities{
			MCP:        true,
			Format:     "json",
			ServersKey: "mcpServers",
			Trust:      true,
		},
	}
}

// Install merges the managed server entry into the Grok Build desktop
// (formerly Cursor) configuration.
func (Adapter) Install(target platform.Target, opts common.Options) ([]string, []string, error) {
	path := mcpPath(target)
	changed, warning, err := upsertMCP(path, opts)
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// Remove deletes the managed server entry from the Grok Build desktop
// (formerly Cursor) configuration.
func (Adapter) Remove(target platform.Target, opts common.Options) ([]string, []string, error) {
	path := mcpPath(target)
	changed, warning, err := removeMCP(path, opts)
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

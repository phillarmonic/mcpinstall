// Package opencode distributes the MCP server into OpenCode's configuration.
//
// V2 is the default host and owns the catalog name "opencode"; this adapter is
// the explicit V1 writer registered as "opencode1".
package opencode

import (
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// Adapter implements platform.Adapter for OpenCode V1.
type Adapter struct{}

// Name is the catalog name used to select this V1 adapter.
func (Adapter) Name() string { return "opencode1" }

// Status reports that OpenCode V1 has a machine-readable MCP configuration.
func (Adapter) Status() platform.AdapterStatus {
	return platform.AdapterStatus{
		Supported: true,
		Capabilities: platform.Capabilities{
			MCP:        true,
			Format:     "json",
			ServersKey: serversKey,
			Trust:      true,
		},
	}
}

// Install merges the managed server entry into the OpenCode V1 configuration.
func (Adapter) Install(target platform.Target, opts common.Options) ([]string, []string, error) {
	path, err := ConfigPath(target)
	if err != nil {
		return nil, nil, err
	}
	changed, warning, err := upsertMCP(path, opts)
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// Remove deletes the managed server entry in both OpenCode shapes from every
// existing configuration file.
func (Adapter) Remove(target platform.Target, opts common.Options) ([]string, []string, error) {
	return RemoveAll(target, settingsLabel, common.EntryName(opts), opts)
}

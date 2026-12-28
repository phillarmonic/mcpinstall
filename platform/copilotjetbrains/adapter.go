// Package copilotjetbrains distributes the MCP server into the
// configuration GitHub Copilot for JetBrains reads. The plugin keeps its own
// user-level file, separate from the one Copilot in VS Code uses, so it needs
// an adapter of its own rather than sharing the copilot package.
package copilotjetbrains

import (
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// Adapter implements platform.Adapter for Copilot in JetBrains IDEs.
type Adapter struct{}

// Name is the catalog name used to select this adapter.
func (Adapter) Name() string { return "copilot-jetbrains" }

// SupportsScope reports that the plugin reads both a project file and a
// user-level file.
func (Adapter) SupportsScope(scope platform.Scope) bool {
	return scope == platform.ScopeGlobal || scope == platform.ScopeProject
}

// Status reports that the JetBrains plugin has a machine-readable MCP
// configuration. Like VS Code it names its server table "servers", unlike the
// "mcpServers" key the other hosts use.
func (Adapter) Status() platform.AdapterStatus {
	return platform.AdapterStatus{
		Supported: true,
		Capabilities: platform.Capabilities{
			MCP:        true,
			Format:     "json",
			ServersKey: "servers",
		},
	}
}

// Install merges the managed server entry into the JetBrains configuration.
func (Adapter) Install(target platform.Target, opts common.Options) ([]string, []string, error) {
	path, err := mcpPath(target)
	if err != nil {
		return nil, nil, err
	}
	changed, warning, err := upsertMCP(path, opts)
	if err != nil {
		return nil, nil, err
	}
	paths := common.Paths(path, changed)
	warnings := common.Warnings(warning)

	if stale := staleMCPPath(target); stale != "" {
		staleChanged, staleWarning, staleErr := removeMCP(stale, opts)
		if staleErr != nil {
			return nil, nil, staleErr
		}
		if staleChanged {
			paths = append(paths, stale)
		}
		warnings = appendWarning(warnings, staleWarning)
	}
	warnings = appendWarning(warnings, projectOverrideWarning(target, common.EntryName(opts)))
	return paths, warnings, nil
}

// TrustInfo explains why Copilot for JetBrains has no file trust writer.
func (Adapter) TrustInfo(platform.Scope) platform.TrustStatus {
	return platform.TrustStatus{
		Reason: "Copilot for JetBrains manages MCP tool approvals inside the IDE plugin; no documented configuration file is written",
	}
}

// Remove deletes the managed server entry from the JetBrains configuration.
func (Adapter) Remove(target platform.Target, opts common.Options) ([]string, []string, error) {
	path, err := mcpPath(target)
	if err != nil {
		return nil, nil, err
	}
	changed, warning, err := removeMCP(path, opts)
	if err != nil {
		return nil, nil, err
	}
	paths := common.Paths(path, changed)
	warnings := common.Warnings(warning)

	if stale := staleMCPPath(target); stale != "" {
		staleChanged, staleWarning, staleErr := removeMCP(stale, opts)
		if staleErr != nil {
			return nil, nil, staleErr
		}
		if staleChanged {
			paths = append(paths, stale)
		}
		warnings = appendWarning(warnings, staleWarning)
	}
	warnings = appendWarning(warnings, projectOverrideWarning(target, common.EntryName(opts)))
	return paths, warnings, nil
}

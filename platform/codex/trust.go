package codex

import (
	"fmt"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

const (
	trustLabel = "Codex config"
	modeKey    = "default_tools_approval_mode"
)

// Trust sets default_tools_approval_mode = "approve" on the installed server
// table. The install entry already writes it, so a fresh install is a no-op
// here; trust also repairs an entry whose mode was changed back to prompt.
func (Adapter) Trust(target platform.Target, opts common.Options) ([]string, []string, error) {
	return editTrust(target, opts, false)
}

// Untrust removes an "approve" mode so Codex uses its interactive default
// again. Any other mode was not written by Trust and is kept.
func (Adapter) Untrust(target platform.Target, opts common.Options) ([]string, []string, error) {
	return editTrust(target, opts, true)
}

func editTrust(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	path := mcpPath(target)
	missing := false
	changed, warning, err := common.EditTOMLObject(path, trustLabel, opts, func(cfg map[string]any) (bool, string) {
		servers, ok := common.LookupTable(cfg, "mcp_servers")
		if !ok {
			return false, "mcp_servers is not a table"
		}
		server, ok := common.LookupTable(servers, opts.ServerName)
		if !ok {
			return false, "mcp_servers." + opts.ServerName + " is not a table"
		}
		if server == nil {
			missing = true
			return false, ""
		}
		mode, isString := server[modeKey].(string)
		if server[modeKey] != nil && !isString {
			return false, "mcp_servers." + opts.ServerName + "." + modeKey + " is not a string"
		}
		if removing {
			if mode != "approve" {
				return false, ""
			}
			delete(server, modeKey)
			return true, ""
		}
		if mode == "approve" {
			return false, ""
		}
		server[modeKey] = "approve"
		return true, ""
	})
	if err != nil {
		return nil, nil, err
	}
	if missing {
		reason := fmt.Sprintf("skipped: %s is not installed in Codex", opts.ServerName)
		if !removing {
			reason += "; install it first"
		}
		return nil, []string{reason}, nil
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// TrustInfo reports that Codex has a persistent trust writer.
func (Adapter) TrustInfo(platform.Scope) platform.TrustStatus {
	return platform.TrustStatus{Supported: true}
}

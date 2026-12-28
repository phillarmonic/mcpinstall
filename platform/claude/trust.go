package claude

import (
	"os"
	"path/filepath"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

const (
	trustLabel = "Claude settings"
	serversKey = "enabledMcpjsonServers"
)

// trustPath returns the Claude Code settings file that carries MCP approvals.
// Project approvals are personal and live in .claude/settings.local.json; user
// approvals live in settings.json beside the rest of Claude's config home.
func trustPath(target platform.Target) string {
	if target.Scope == platform.ScopeGlobal {
		if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
			return filepath.Join(dir, "settings.json")
		}
		return target.Rel(".claude", "settings.json")
	}
	return target.Rel(".claude", "settings.local.json")
}

func trustRule(server string) string {
	return "mcp__" + common.SanitizeToolSegment(server) + "__*"
}

// Trust adds the server-wide MCP allow rule, and for project scope also
// approves the server defined in .mcp.json so Claude connects it without a
// separate prompt.
func (Adapter) Trust(target platform.Target, opts common.Options) ([]string, []string, error) {
	return editTrust(target, opts, false)
}

// Untrust removes the server-wide rule and the project server approval it
// added, keeping every other permission intact.
func (Adapter) Untrust(target platform.Target, opts common.Options) ([]string, []string, error) {
	return editTrust(target, opts, true)
}

func editTrust(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	path := trustPath(target)
	editRule := common.EditListRule("permissions", trustRule(opts.ServerName), removing)
	editServer := common.AddString
	if removing {
		editServer = common.RemoveString
		if common.SharesToolRule(opts) {
			editRule = func(map[string]any) (bool, string) { return false, "" }
		}
	}
	changed, warning, err := common.EditJSONObject(path, trustLabel, opts, func(cfg map[string]any) (bool, string) {
		changed, unusable := editRule(cfg)
		if unusable != "" || target.Scope != platform.ScopeProject {
			return changed, unusable
		}
		serverChanged, ok := editServer(cfg, serversKey, opts.ServerName)
		if !ok {
			return false, serversKey + " is not a list"
		}
		return changed || serverChanged, ""
	})
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// TrustInfo reports that Claude Code has a persistent trust writer.
func (Adapter) TrustInfo(platform.Scope) platform.TrustStatus {
	return platform.TrustStatus{Supported: true}
}

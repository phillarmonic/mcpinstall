package hosts

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
	"github.com/phillarmonic/mcpinstall/platform/opencode"
)

func skippedNotInstalled(host, server string) []string {
	return []string{fmt.Sprintf("skipped: %s is not installed in %s; install it first", server, host)}
}

// entryTrust describes a host that keeps its approval inside the server entry.
type entryTrust struct {
	// edit changes the server table; where is its dotted path, for reasons.
	edit func(server map[string]any, where string) (bool, string)
	// label names the file in warnings, host names the host in skip reasons.
	label, host string
	// keys lead from the document root to the server map.
	keys []string
}

// apply runs the edit against the installed server table, reporting a skip when
// the server is not installed.
func (t entryTrust) apply(path string, opts common.Options) ([]string, []string, error) {
	missing := false
	changed, warning, err := common.EditJSONObject(path, t.label, opts, func(cfg map[string]any) (bool, string) {
		current := cfg
		keys := append(slices.Clone(t.keys), opts.ServerName)
		for index, key := range keys {
			next, ok := common.LookupTable(current, key)
			if !ok {
				return false, strings.Join(keys[:index+1], ".") + " is not an object"
			}
			if next == nil {
				missing = true
				return false, ""
			}
			current = next
		}
		return t.edit(current, strings.Join(keys, "."))
	})
	if err != nil {
		return nil, nil, err
	}
	if missing {
		return nil, skippedNotInstalled(t.host, opts.ServerName), nil
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// trustGemini sets the per-server trust flag Gemini CLI documents on the
// mcpServers entry.
func trustGemini(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	path, err := geminiPath(target)
	if err != nil {
		return nil, nil, err
	}
	return entryTrust{
		label: "Gemini MCP settings",
		host:  "Gemini CLI",
		keys:  []string{"mcpServers"},
		edit: func(server map[string]any, where string) (bool, string) {
			trusted, isBool := server["trust"].(bool)
			if server["trust"] != nil && !isBool {
				return false, where + ".trust is not a boolean"
			}
			if removing {
				if !trusted {
					return false, ""
				}
				delete(server, "trust")
				return true, ""
			}
			if trusted {
				return false, ""
			}
			server["trust"] = true
			return true, ""
		},
	}.apply(path, opts)
}

// trustKiro writes autoApprove: ["*"] on the server entry. Other tool names
// already in autoApprove are kept.
func trustKiro(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	path, err := kiroPath(target)
	if err != nil {
		return nil, nil, err
	}
	return entryTrust{
		label: "Kiro MCP settings",
		host:  "Kiro CLI",
		keys:  []string{"mcpServers"},
		edit: func(server map[string]any, where string) (bool, string) {
			edit := common.AddString
			if removing {
				edit = common.RemoveString
			}
			changed, ok := edit(server, "autoApprove", "*")
			if !ok {
				return false, where + ".autoApprove is not a list"
			}
			return changed, ""
		},
	}.apply(path, opts)
}

// trustOpenClaw writes the Codex-projected approval mode OpenClaw documents
// under mcp.servers.<name>.codex.defaultToolsApprovalMode.
func trustOpenClaw(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	path, err := openclawPath(target)
	if err != nil {
		return nil, nil, err
	}
	const modeKey = "defaultToolsApprovalMode"
	return entryTrust{
		label: "OpenClaw MCP settings",
		host:  "OpenClaw",
		keys:  []string{"mcp", "servers"},
		edit: func(server map[string]any, where string) (bool, string) {
			codex, ok := common.LookupTable(server, "codex")
			if !ok {
				return false, where + ".codex is not an object"
			}
			mode, isString := codex[modeKey].(string)
			if codex[modeKey] != nil && !isString {
				return false, where + ".codex." + modeKey + " is not a string"
			}
			if removing {
				if mode != "approve" {
					return false, ""
				}
				delete(codex, modeKey)
				if len(codex) == 0 {
					delete(server, "codex")
				}
				return true, ""
			}
			if mode == "approve" {
				return false, ""
			}
			codex, _ = common.Table(server, "codex")
			codex[modeKey] = "approve"
			return true, ""
		},
	}.apply(path, opts)
}

// trustOpencodeV2 uses OpenCode V2's ordered permissions array.
func trustOpencodeV2(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	if removing {
		return opencode.UntrustV2(target, "OpenCode permissions", opts)
	}
	return opencode.TrustV2(target, "OpenCode permissions", opts)
}

// devinPermissionsPath returns the user config that holds permissions.allow:
// config.json beside mcp_config.json in devinConfigDir.
func devinPermissionsPath(target platform.Target) (string, error) {
	dir, err := devinConfigDir(target)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func mcpDoubleUnderscoreRule(server string) string {
	return "mcp__" + common.SanitizeToolSegment(server) + "__*"
}

// permissionsAllow adds or removes a rule under permissions.allow in the JSON
// file at path.
func permissionsAllow(path, label string, opts common.Options, rule string, removing bool) ([]string, []string, error) {
	changed, warning, err := common.EditJSONObject(path, label, opts, common.EditListRule("permissions", rule, removing))
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// trustDevin adds mcp__<server>__* to permissions.allow.
func trustDevin(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	if removing && common.SharesToolRule(opts) {
		return nil, nil, nil
	}
	path, err := devinPermissionsPath(target)
	if err != nil {
		return nil, nil, err
	}
	return permissionsAllow(path, "Devin permissions", opts, mcpDoubleUnderscoreRule(opts.ServerName), removing)
}

// trustCommandCode adds mcp__<server>__* to ~/.commandcode/settings.json.
func trustCommandCode(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	if removing && common.SharesToolRule(opts) {
		return nil, nil, nil
	}
	path, err := globalPath(target, ".commandcode", "settings.json")
	if err != nil {
		return nil, nil, err
	}
	return permissionsAllow(path, "Command Code settings", opts, mcpDoubleUnderscoreRule(opts.ServerName), removing)
}

// trustKimi appends one [[permission.rules]] entry in $KIMI_CODE_HOME/config.toml.
func trustKimi(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	if removing && common.SharesToolRule(opts) {
		return nil, nil, nil
	}
	mcpPath, err := kimiPath(target)
	if err != nil {
		return nil, nil, err
	}
	path := filepath.Join(filepath.Dir(mcpPath), "config.toml")
	pattern := mcpDoubleUnderscoreRule(opts.ServerName)
	changed, warning, err := common.EditTOMLObject(path, "Kimi Code config", opts, editKimiRules(pattern, removing))
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// trustGrok adds MCPTool(<server>__*) to the [permission] allow list in
// .grok/config.toml or $GROK_HOME/config.toml.
func trustGrok(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	path, err := grokPath(target)
	if err != nil {
		return nil, nil, err
	}
	rule := "MCPTool(" + opts.ServerName + "__*)"
	changed, warning, err := common.EditTOMLObject(path, "Grok Build config", opts, common.EditListRule("permission", rule, removing))
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// antigravityPermissionsPath returns the CLI settings file that stores the
// permissions allow/ask/deny lists.
func antigravityPermissionsPath(target platform.Target) (string, error) {
	return globalPath(target, ".gemini", "antigravity-cli", "settings.json")
}

// trustAntigravity adds mcp(<server>/*) to permissions.allow.
func trustAntigravity(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	path, err := antigravityPermissionsPath(target)
	if err != nil {
		return nil, nil, err
	}
	return permissionsAllow(path, "Antigravity CLI settings", opts, "mcp("+opts.ServerName+"/*)", removing)
}

// copilotCLITrustPath returns permissions-config.json beside mcp-config.json.
func copilotCLITrustPath(target platform.Target) (string, error) {
	home := target.Root
	if target.Scope == platform.ScopeProject {
		resolved, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		home = resolved
	}
	mcpPath, err := copilotCLIPath(platform.Target{Scope: platform.ScopeGlobal, Root: home})
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(mcpPath), "permissions-config.json"), nil
}

// copilotCLILocations returns the location keys for a target. The first is the
// one Copilot CLI uses, built from the physical directory because that is what
// Node's process.cwd() reports. A second, unresolved spelling follows when the
// root goes through a symlink, so untrust can clean it too.
func copilotCLILocations(target platform.Target) ([]string, error) {
	root, err := filepath.Abs(target.Root)
	if err != nil {
		return nil, err
	}
	physical, err := filepath.EvalSymlinks(root)
	if err != nil {
		physical = root
	}
	location := func(dir string) string {
		if target.Scope != platform.ScopeProject {
			return dir
		}
		return gitRootOr(dir)
	}
	key := location(physical)
	other := location(root)
	if other == key {
		return []string{key}, nil
	}
	// Skip a spelling that climbed out into an unrelated repository.
	resolved, err := filepath.EvalSymlinks(other)
	if err == nil && (resolved == key || strings.HasPrefix(resolved, key+string(filepath.Separator))) {
		return []string{key, other}, nil
	}
	return []string{key}, nil
}

// gitRootOr returns the nearest ancestor of dir holding .git, or dir itself.
func gitRootOr(dir string) string {
	current := dir
	for {
		if _, err := os.Stat(filepath.Join(current, ".git")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return dir
		}
		current = parent
	}
}

// trustCopilotCLI writes a server-wide MCP approval in the location entry of
// ~/.copilot/permissions-config.json. Copilot CLI scopes saved approvals to a
// repository or directory rather than to the whole machine.
func trustCopilotCLI(target platform.Target, opts common.Options, removing bool) ([]string, []string, error) {
	path, err := copilotCLITrustPath(target)
	if err != nil {
		return nil, nil, err
	}
	locations, err := copilotCLILocations(target)
	if err != nil {
		return nil, nil, err
	}
	edit := addCopilotApproval(locations[0], opts.ServerName)
	if removing {
		edit = removeCopilotApprovals(locations, opts)
	}
	changed, warning, err := common.EditJSONObject(path, "Copilot CLI permissions", opts, edit)
	if err != nil {
		return nil, nil, err
	}
	warnings := common.Warnings(warning)
	if !removing && warning == "" && target.Scope == platform.ScopeGlobal {
		warnings = append(warnings, fmt.Sprintf("approved only for %s; Copilot CLI saves approvals per repository or directory, so run trust --scope project in each repository", locations[0]))
	}
	return common.Paths(path, changed), warnings, nil
}

func copilotApproval(server string) map[string]any {
	return map[string]any{"kind": "mcp", "serverName": server, "toolName": nil}
}

func addCopilotApproval(location, server string) common.EditFunc {
	return func(cfg map[string]any) (bool, string) {
		locations, ok := common.Table(cfg, "locations")
		if !ok {
			return false, "locations is not an object"
		}
		entry, ok := common.Table(locations, location)
		if !ok {
			return false, "locations." + location + " is not an object"
		}
		approvals, ok := common.TableList(entry, "tool_approvals")
		if !ok {
			return false, "locations." + location + ".tool_approvals is not a list"
		}
		for _, approval := range approvals {
			if isServerApproval(approval, server) {
				return false, ""
			}
		}
		entry["tool_approvals"] = append(approvals, copilotApproval(server))
		return true, ""
	}
}

// removeCopilotApprovals removes the server-wide approval from the named
// locations, or from every location when the server is being uninstalled.
func removeCopilotApprovals(names []string, opts common.Options) common.EditFunc {
	return func(cfg map[string]any) (bool, string) {
		locations, ok := common.LookupTable(cfg, "locations")
		if !ok {
			return false, "locations is not an object"
		}
		targets := names
		if opts.PurgeApprovals {
			targets = nil
			for name := range locations {
				targets = append(targets, name)
			}
			slices.Sort(targets)
		}
		changed := false
		for _, name := range targets {
			entry, ok := common.LookupTable(locations, name)
			if !ok {
				return false, "locations." + name + " is not an object"
			}
			removed, ok := common.RemoveEqual(entry, "tool_approvals", copilotApproval(opts.ServerName))
			if !ok {
				return false, "locations." + name + ".tool_approvals is not a list"
			}
			if !removed {
				continue
			}
			changed = true
			if len(entry) == 0 {
				delete(locations, name)
			}
		}
		if changed && len(locations) == 0 {
			delete(cfg, "locations")
		}
		return changed, ""
	}
}

func isServerApproval(value any, server string) bool {
	item, ok := value.(map[string]any)
	return ok && item["kind"] == "mcp" && item["serverName"] == server && item["toolName"] == nil
}

// editKimiRules returns the edit for permission.rules in Kimi's TOML table.
func editKimiRules(pattern string, removing bool) common.EditFunc {
	rule := map[string]any{"decision": "allow", "pattern": pattern}
	return func(cfg map[string]any) (bool, string) {
		perms, ok := common.LookupTable(cfg, "permission")
		if !ok {
			return false, "permission is not a table"
		}
		rules, ok := common.TableList(perms, "rules")
		if !ok {
			return false, "permission.rules is not a list"
		}
		if removing {
			changed, _ := common.RemoveEqual(perms, "rules", rule)
			if changed && len(perms) == 0 {
				delete(cfg, "permission")
			}
			return changed, ""
		}
		for _, existing := range rules {
			item, ok := existing.(map[string]any)
			if ok && item["decision"] == "allow" && item["pattern"] == pattern {
				return false, ""
			}
		}
		perms, _ = common.Table(cfg, "permission")
		perms["rules"] = append(rules, rule)
		return true, ""
	}
}

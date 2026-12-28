package opencode

import (
	"slices"
	"strings"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

const (
	trustLabel = "OpenCode permissions"
	v1Key      = "permission"
	v2Key      = "permissions"
)

func trustAction(server string) string {
	return common.SanitizeToolSegment(server) + "_*"
}

// Trust adds an allow rule for the server's tools to the V1 permission map. The
// last matching rule wins there, so a rule that a later one could override moves
// to the end.
func (Adapter) Trust(target platform.Target, opts common.Options) ([]string, []string, error) {
	path, err := ConfigPath(target)
	if err != nil {
		return nil, nil, err
	}
	action := trustAction(opts.ServerName)
	if overriddenV1(path, action) {
		// A new key is written last, so the rule is deleted before it is added
		// back. Until then the later rule applies, as it already did.
		changed, warning, dropErr := common.EditJSONObject(path, trustLabel, opts, func(cfg map[string]any) (bool, string) {
			delete(cfg[v1Key].(map[string]any), action)
			return true, ""
		})
		if dropErr != nil || opts.DryRun || warning != "" {
			return common.Paths(path, changed), common.Warnings(warning), dropErr
		}
	}
	changed, warning, err := common.EditJSONObject(path, trustLabel, opts, func(cfg map[string]any) (bool, string) {
		// The string form sets every permission at once. "allow" already
		// covers the server; "ask" and "deny" are the user's to change.
		if cfg[v1Key] == "allow" {
			return false, ""
		}
		permissions, ok := common.Table(cfg, v1Key)
		if !ok {
			return false, v1Key + " is not an object"
		}
		current := permissions[action]
		if current == "allow" {
			return false, ""
		}
		if _, isString := current.(string); current != nil && !isString {
			return false, v1Key + "." + action + " is not a string"
		}
		permissions[action] = "allow"
		return true, ""
	})
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// Untrust removes the server's allow rule from the V1 permission map of every
// existing configuration file. With opts.PurgeApprovals it removes the V2
// rule too, matching an uninstall that removes both entry shapes.
func (Adapter) Untrust(target platform.Target, opts common.Options) ([]string, []string, error) {
	edits := []common.EditFunc{removeV1(opts)}
	if opts.PurgeApprovals {
		edits = append(edits, removeV2(opts))
	}
	return editExisting(target, trustLabel, opts, edits)
}

// TrustInfo reports that OpenCode V1 has a persistent trust writer.
func (Adapter) TrustInfo(platform.Scope) platform.TrustStatus {
	return platform.TrustStatus{Supported: true}
}

// TrustV2 makes an allow rule for the server's tools the final word in the
// ordered V2 permissions list, where the last matching rule wins. The rule is
// appended when absent, and moved to the end when a later rule could override
// it.
func TrustV2(target platform.Target, label string, opts common.Options) ([]string, []string, error) {
	path, err := ConfigPath(target)
	if err != nil {
		return nil, nil, err
	}
	action := trustAction(opts.ServerName)
	changed, warning, err := common.EditJSONObject(path, label, opts, func(cfg map[string]any) (bool, string) {
		rules, ok := common.TableList(cfg, v2Key)
		if !ok {
			return false, v2Key + " is not a list"
		}
		ours := -1
		for index, rule := range rules {
			if isAllowRule(rule, action) {
				ours = index
			}
		}
		var rule any = allowRule(action)
		if ours >= 0 {
			if !slices.ContainsFunc(rules[ours+1:], func(later any) bool { return mayOverride(later, action) }) {
				return false, ""
			}
			rule = rules[ours]
			rules = slices.Delete(slices.Clone(rules), ours, ours+1)
		}
		cfg[v2Key] = append(rules, rule)
		return true, ""
	})
	if err != nil {
		return nil, nil, err
	}
	return common.Paths(path, changed), common.Warnings(warning), nil
}

// UntrustV2 removes the ordered allow rule TrustV2 added from every existing
// configuration file. With opts.PurgeApprovals it removes the V1 rule too.
func UntrustV2(target platform.Target, label string, opts common.Options) ([]string, []string, error) {
	edits := []common.EditFunc{removeV2(opts)}
	if opts.PurgeApprovals {
		edits = append(edits, removeV1(opts))
	}
	return editExisting(target, label, opts, edits)
}

// editExisting applies edits to every existing configuration file, writing a
// file only when all of them can work with it.
func editExisting(target platform.Target, label string, opts common.Options, edits []common.EditFunc) ([]string, []string, error) {
	configs, err := existingConfigs(target)
	if err != nil {
		return nil, nil, err
	}
	var paths, warnings []string
	for _, path := range configs {
		changed, warning, editErr := common.EditJSONObject(path, label, opts, func(cfg map[string]any) (bool, string) {
			changed := false
			for _, edit := range edits {
				edited, unusable := edit(cfg)
				if unusable != "" {
					return false, unusable
				}
				changed = changed || edited
			}
			return changed, ""
		})
		if editErr != nil {
			return nil, nil, editErr
		}
		paths = append(paths, common.Paths(path, changed)...)
		warnings = append(warnings, common.Warnings(warning)...)
	}
	return paths, warnings, nil
}

func removeV1(opts common.Options) common.EditFunc {
	action := trustAction(opts.ServerName)
	return func(cfg map[string]any) (bool, string) {
		if common.SharesToolRule(opts) {
			return false, ""
		}
		// A string form holds no per-server rule, so an uninstall has
		// nothing to say about it.
		if _, isString := cfg[v1Key].(string); isString && opts.PurgeApprovals {
			return false, ""
		}
		permissions, ok := common.LookupTable(cfg, v1Key)
		if !ok {
			return false, v1Key + " is not an object"
		}
		current := permissions[action]
		if _, isString := current.(string); current != nil && !isString {
			return false, v1Key + "." + action + " is not a string"
		}
		if current != "allow" {
			return false, ""
		}
		delete(permissions, action)
		if len(permissions) == 0 {
			delete(cfg, v1Key)
		}
		return true, ""
	}
}

func removeV2(opts common.Options) common.EditFunc {
	action := trustAction(opts.ServerName)
	return func(cfg map[string]any) (bool, string) {
		if common.SharesToolRule(opts) {
			return false, ""
		}
		changed, ok := common.RemoveEqual(cfg, v2Key, allowRule(action))
		if !ok {
			return false, v2Key + " is not a list"
		}
		return changed, ""
	}
}

func allowRule(action string) map[string]any {
	return map[string]any{"action": action, "resource": "*", "effect": "allow"}
}

func isAllowRule(rule any, action string) bool {
	item, ok := rule.(map[string]any)
	return ok && item["action"] == action && item["resource"] == "*" && item["effect"] == "allow"
}

// overriddenV1 reports whether the V1 map holds a rule for action, followed by
// one that could override it.
func overriddenV1(path, action string) bool {
	cfg, malformed, err := common.ReadJSONObject(path)
	if err != nil || malformed {
		return false
	}
	permissions, _ := cfg[v1Key].(map[string]any)
	if _, isString := permissions[action].(string); !isString {
		return false
	}
	names := common.JSONMemberNames(path, v1Key)
	return slices.ContainsFunc(names[slices.Index(names, action)+1:], func(name string) bool {
		return mayOverride(map[string]any{"action": name, "effect": permissions[name]}, action)
	})
}

// mayOverride reports whether rule is a non-allow rule whose action pattern
// could match one of the tools action covers. It errs towards true: any
// wildcard pattern whose literal prefix is compatible counts.
func mayOverride(rule any, action string) bool {
	item, ok := rule.(map[string]any)
	if !ok || item["effect"] == "allow" {
		return false
	}
	pattern, _ := item["action"].(string)
	tools := strings.TrimSuffix(action, "*")
	wildcard := strings.IndexAny(pattern, "*?")
	if wildcard < 0 {
		return strings.HasPrefix(pattern, tools)
	}
	literal := pattern[:wildcard]
	return strings.HasPrefix(literal, tools) || strings.HasPrefix(tools, literal)
}

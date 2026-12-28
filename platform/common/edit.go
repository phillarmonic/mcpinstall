package common

import "strings"

// EditFunc mutates a decoded configuration object. changed reports that cfg now
// differs from what was read. A non-empty unusable names the setting whose shape
// the edit cannot work with ("permissions.allow is not a list"): nothing is
// written then, whatever was already mutated.
type EditFunc func(cfg map[string]any) (changed bool, unusable string)

// EditJSONObject reads the JSON object at path, lets edit mutate it, and writes
// the result through the atomic writer when edit reports a change. A malformed
// file or an unusable setting is preserved untouched and reported as a warning.
// When an edit leaves the object empty, the file is removed instead of leaving
// an empty stub, unless it still holds comments.
func EditJSONObject(path, label string, opts Options, edit EditFunc) (bool, string, error) {
	cfg, malformed, err := ReadJSONObject(path)
	if err != nil {
		return false, "", err
	}
	if malformed {
		return false, PreservedWarning(label, path, "the file is not valid JSON"), nil
	}
	if cfg == nil { // the file holds a bare null
		cfg = map[string]any{}
	}
	changed, unusable := edit(cfg)
	if unusable != "" {
		return false, PreservedWarning(label, path, unusable), nil
	}
	if !changed {
		return false, "", nil
	}
	return WriteJSONRemoval(path, cfg, len(cfg) == 0, opts)
}

// EditTOMLObject is EditJSONObject for a TOML table.
func EditTOMLObject(path, label string, opts Options, edit EditFunc) (bool, string, error) {
	cfg, malformed, err := ReadTOMLObject(path)
	if err != nil {
		return false, "", err
	}
	if malformed {
		return false, PreservedWarning(label, path, "the file is not valid TOML"), nil
	}
	changed, unusable := edit(cfg)
	if unusable != "" {
		return false, PreservedWarning(label, path, unusable), nil
	}
	if !changed {
		return false, "", nil
	}
	if len(cfg) == 0 {
		removed, removeErr := RemoveFile(path, opts)
		return removed, "", removeErr
	}
	written, _, writeErr := WriteTOML(path, cfg, opts)
	return written, "", writeErr
}

// Table returns the nested table at key, creating it when absent or null. ok is
// false when the existing value is not a table, so callers can preserve a
// malformed shape instead of clobbering it.
func Table(parent map[string]any, key string) (table map[string]any, ok bool) {
	table, ok = LookupTable(parent, key)
	if ok && table == nil {
		table = map[string]any{}
		parent[key] = table
	}
	return table, ok
}

// LookupTable returns the nested table at key without creating it. An absent or
// null key yields a nil table and ok=true; ok is false when the existing value
// is not a table.
func LookupTable(parent map[string]any, key string) (table map[string]any, ok bool) {
	value := parent[key]
	if value == nil {
		return nil, true
	}
	table, ok = value.(map[string]any)
	return table, ok
}

// AddString appends value to the string list under key when it is not already
// present. It reports whether the list changed and ok=false when the existing
// value is not a list.
func AddString(parent map[string]any, key, value string) (changed, ok bool) {
	list, ok := stringList(parent, key)
	if !ok {
		return false, false
	}
	if containsString(list, value) {
		return false, true
	}
	parent[key] = append(list, value)
	return true, true
}

// RemoveString removes every occurrence of value from the string list under
// key, deleting the key when the list becomes empty. ok=false means the
// existing value is not a list.
func RemoveString(parent map[string]any, key, value string) (changed, ok bool) {
	list, ok := stringList(parent, key)
	if !ok {
		return false, false
	}
	out := make([]any, 0, len(list))
	for _, item := range list {
		if item == value {
			changed = true
			continue
		}
		out = append(out, item)
	}
	if !changed {
		return false, true
	}
	if len(out) == 0 {
		delete(parent, key)
	} else {
		parent[key] = out
	}
	return true, true
}

// EditListRule returns the edit that adds rule to, or removes it from, the
// string list cfg[table].allow. A table emptied by the removal is dropped.
func EditListRule(table, rule string, removing bool) EditFunc {
	return func(cfg map[string]any) (bool, string) {
		notTable := table + " is not an object"
		notList := table + ".allow is not a list"
		if removing {
			perms, ok := LookupTable(cfg, table)
			if !ok {
				return false, notTable
			}
			changed, ok := RemoveString(perms, "allow", rule)
			if !ok {
				return false, notList
			}
			if changed && len(perms) == 0 {
				delete(cfg, table)
			}
			return changed, ""
		}
		perms, ok := Table(cfg, table)
		if !ok {
			return false, notTable
		}
		changed, ok := AddString(perms, "allow", rule)
		if !ok {
			return false, notList
		}
		return changed, ""
	}
}

// TableList returns the list of tables under key, creating an empty list when
// the key is absent. ok=false means the existing value is not a list.
func TableList(parent map[string]any, key string) ([]any, bool) {
	raw, exists := parent[key]
	if !exists || raw == nil {
		return []any{}, true
	}
	switch typed := raw.(type) {
	case []any:
		return typed, true
	case []map[string]any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = item
		}
		return out, true
	default:
		return nil, false
	}
}

// RemoveEqual drops every element of the list under key that equals one of
// ours exactly, deleting the key when the list becomes empty. ok=false means
// the existing value is not a list.
func RemoveEqual(parent map[string]any, key string, ours any) (changed, ok bool) {
	list, ok := TableList(parent, key)
	if !ok {
		return false, false
	}
	out := make([]any, 0, len(list))
	for _, item := range list {
		if EqualValues(item, ours) {
			changed = true
			continue
		}
		out = append(out, item)
	}
	if !changed {
		return false, true
	}
	if len(out) == 0 {
		delete(parent, key)
	} else {
		parent[key] = out
	}
	return true, true
}

func stringList(parent map[string]any, key string) ([]any, bool) {
	raw, exists := parent[key]
	if !exists || raw == nil {
		return []any{}, true
	}
	return toStringSlice(raw)
}

func toStringSlice(raw any) ([]any, bool) {
	switch typed := raw.(type) {
	case []any:
		out := make([]any, len(typed))
		copy(out, typed)
		return out, true
	case []string:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = item
		}
		return out, true
	default:
		return nil, false
	}
}

func containsString(list []any, value string) bool {
	for _, item := range list {
		if text, ok := item.(string); ok && text == value {
			return true
		}
	}
	return false
}

// SharesToolRule reports whether a rule built with SanitizeToolSegment for
// opts.ServerName is also the rule of the server opts.KeepApprovalsOf names, so
// removing it would withdraw that server's approval.
func SharesToolRule(opts Options) bool {
	return opts.KeepApprovalsOf != "" &&
		SanitizeToolSegment(opts.ServerName) == SanitizeToolSegment(opts.KeepApprovalsOf)
}

// SanitizeToolSegment normalises a server name for hosts that spell MCP tools
// as <prefix><server><separator><tool>. Letters, digits, underscores and
// hyphens survive; every other character becomes an underscore.
func SanitizeToolSegment(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

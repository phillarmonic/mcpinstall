package common

import (
	"maps"
	"strings"
)

// keepFields returns desired with every dotted field in fields taken from
// existing instead: copied when existing has it, dropped when it does not. It
// makes those fields invisible to the entry comparison and carries them through
// a forced rewrite.
func keepFields(existing any, desired map[string]any, fields []string) map[string]any {
	old, ok := existing.(map[string]any)
	if !ok || len(fields) == 0 {
		return desired
	}
	out := maps.Clone(desired)
	for _, field := range fields {
		keepField(old, out, strings.Split(field, "."))
	}
	return out
}

func keepField(from, to map[string]any, keys []string) {
	key := keys[0]
	if len(keys) == 1 {
		if value, ok := from[key]; ok {
			to[key] = value
		} else {
			delete(to, key)
		}
		return
	}
	source, hasSource := from[key].(map[string]any)
	target, hasTarget := to[key].(map[string]any)
	if !hasSource && !hasTarget {
		return
	}
	// Clone so the caller's desired entry is never mutated.
	next := maps.Clone(target)
	if next == nil {
		next = map[string]any{}
	}
	keepField(source, next, keys[1:])
	if len(next) == 0 && !hasSource {
		delete(to, key)
		return
	}
	to[key] = next
}

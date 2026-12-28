package common

import (
	"fmt"
	"strings"
)

const (
	keptDifferentPrefix = "kept a different existing entry"
	preservedPrefix     = "preserved existing "
)

// PreservedWarning describes a file left untouched because reason made it
// unsafe to edit.
func PreservedWarning(label, path, reason string) string {
	return fmt.Sprintf("%s%s %s because %s", preservedPrefix, label, path, reason)
}

// IsPreservedWarning reports whether warning says a file was left untouched.
func IsPreservedWarning(warning string) bool {
	return strings.HasPrefix(warning, preservedPrefix)
}

// KeptDifferentWarning describes an existing entry that differs from the
// requested one without printing any of its fields, because headers can hold
// tokens. It tells the caller which label and file held the entry and how to
// overwrite it.
func KeptDifferentWarning(label, path string) string {
	return fmt.Sprintf("%s for %s in %s; pass --force to overwrite", keptDifferentPrefix, label, path)
}

// IsKeptDifferentWarning reports whether warning was produced because an
// existing entry differs from the requested one.
func IsKeptDifferentWarning(warning string) bool {
	return strings.HasPrefix(warning, keptDifferentPrefix)
}

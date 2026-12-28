// Package install runs the host adapters for a command-line request: it
// resolves the scope root, invokes one adapter per requested host, and collects
// the outcomes. It holds no host knowledge of its own, so a new host is picked
// up simply by appearing in the catalog.
package install

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// Request describes one install or uninstall run.
type Request struct {
	// Spec names the MCP server being installed and carries its guidance tree.
	Spec mcpinstall.Spec
	// Hosts are catalog names, already resolved from user input.
	Hosts []string
	// Scope selects project or global configuration.
	Scope platform.Scope
	// Root overrides the directory the scope resolves to. An empty value uses
	// the working directory for project scope and the home directory for
	// global scope.
	Root string
	// Options carries the command name, force and dry-run decisions. The
	// server identity fields are filled from Spec unless explicitly set.
	Options common.Options
}

// Result is the outcome of running one host adapter.
//
// The fields are ordered to keep the garbage collector's pointer scan tight,
// so do not regroup them for readability.
type Result struct {
	// Host is the catalog name of the adapter that ran.
	Host string `json:"host"`
	// Error is set when this host failed, leaving the other hosts unaffected.
	Error string `json:"error,omitempty"`
	// Paths are the configuration files this host created, changed or removed.
	// Under a dry run they are the files that would change.
	Paths []string `json:"paths,omitempty"`
	// Warnings describe anything preserved rather than rewritten.
	Warnings []string `json:"warnings,omitempty"`
	// Differing reports that an existing entry differs from the requested one
	// and was kept because Force was not set.
	Differing bool `json:"differing,omitempty"`
	// Skipped reports that the run wrote and removed nothing, and either had
	// nothing to configure for this request (a scope or transport the host does
	// not support, or a trust setting it cannot write) or left a file it could
	// not edit safely untouched. A result with any path is never skipped, so a
	// host that changed one file and preserved another counts as changed.
	Skipped bool `json:"skipped,omitempty"`
}

// SummaryCounts counts every host result in exactly one outcome group.
type SummaryCounts struct {
	Changed   int `json:"changed"`
	Differing int `json:"differing"`
	Unchanged int `json:"unchanged"`
	Skipped   int `json:"skipped"`
	Failed    int `json:"failed"`
}

// resolveOptions fills the server identity from the spec, letting an explicit
// request override the command or arguments.
func resolveOptions(req Request) common.Options {
	opts := common.Options{
		ServerName:  req.Spec.Name,
		Command:     req.Spec.Command,
		Args:        req.Spec.Args,
		Transport:   req.Spec.Transport,
		URL:         req.Spec.URL,
		TokenEnvVar: req.Spec.TokenEnvVar,
		Headers:     req.Spec.Headers,
		EntryName:   req.Options.EntryName,
		ToolMode:    req.Spec.ToolMode,
		Force:       req.Options.Force,
		DryRun:      req.Options.DryRun,
	}
	if req.Options.Command != "" {
		opts.Command = req.Options.Command
	}
	if len(req.Options.Args) > 0 {
		opts.Args = req.Options.Args
	}
	if req.Options.Transport != "" {
		opts.Transport = req.Options.Transport
	}
	if req.Options.URL != "" {
		opts.URL = req.Options.URL
	}
	if len(req.Options.Headers) > 0 {
		opts.Headers = mergeHeaders(opts.Headers, req.Options.Headers)
	}
	if req.Options.TokenEnvVar != "" {
		opts.TokenEnvVar = req.Options.TokenEnvVar
	}
	if req.Options.ToolMode != "" {
		opts.ToolMode = req.Options.ToolMode
	}
	return opts
}

// mergeHeaders overlays the caller's request headers on the Spec defaults, so
// a flag wins over the embedded identity without discarding its other headers.
func mergeHeaders(base, override map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(override))
	maps.Copy(merged, base)
	maps.Copy(merged, override)
	return merged
}

// Run executes the request against every requested host. It returns one result
// per host even when some fail, so a single bad host does not hide the rest;
// the returned error reports that at least one host failed.
func Run(req Request, removing bool) ([]Result, error) {
	root, err := ResolveRoot(req.Scope, req.Root)
	if err != nil {
		return nil, err
	}
	target := platform.Target{Scope: req.Scope, Root: root}
	opts := resolveOptions(req)
	if !removing {
		if err := common.Validate(opts); err != nil {
			return nil, err
		}
	}

	adapters := catalog.Adapters()
	results := make([]Result, 0, len(req.Hosts))
	failures := 0

	for _, host := range req.Hosts {
		adapter, ok := adapters[host]
		if !ok {
			results = append(results, Result{Host: host, Error: fmt.Sprintf("unsupported host %q", host)})
			failures++
			continue
		}
		if aware, ok := adapter.(platform.ScopeSupport); ok && !aware.SupportsScope(req.Scope) {
			result := Result{
				Host:     host,
				Warnings: []string{fmt.Sprintf("skipped: no %s-level configuration; pass --scope %s", req.Scope, otherScope(req.Scope))},
				Skipped:  true,
			}
			// Trust can support a scope the server entry does not. The server may
			// still be installed in the other scope, so only the approvals of
			// this target go.
			if removing {
				removeApprovals(adapter, target, opts, false, &result)
				if result.Error != "" {
					failures++
				}
			}
			results = append(results, result)
			continue
		}
		result := runOne(adapter, target, opts, removing)
		if removing && result.Error == "" {
			removeApprovals(adapter, target, opts, true, &result)
		}
		if result.Error != "" {
			failures++
		}
		results = append(results, result)
	}

	if failures > 0 {
		return results, fmt.Errorf("%d of %d hosts failed", failures, len(req.Hosts))
	}
	return results, nil
}

// otherScope names the scope a host has instead of the one it was asked for.
func otherScope(scope platform.Scope) platform.Scope {
	if scope == platform.ScopeGlobal {
		return platform.ScopeProject
	}
	return platform.ScopeGlobal
}

// runOne invokes a single adapter and normalises its outcome.
func runOne(adapter platform.Adapter, target platform.Target, opts common.Options, removing bool) Result {
	result := Result{Host: adapter.Name()}

	var (
		paths    []string
		warnings []string
		err      error
	)
	if removing {
		paths, warnings, err = adapter.Remove(target, opts)
	} else {
		paths, warnings, err = adapter.Install(target, opts)
	}
	if err != nil {
		result.Error = err.Error()
		return result
	}

	result.Paths = make([]string, 0, len(paths))
	for _, path := range paths {
		result.Paths = append(result.Paths, FormatPath(target.Root, path))
	}
	result.Warnings = warnings
	for _, warning := range warnings {
		if common.IsKeptDifferentWarning(warning) {
			result.Differing = true
		}
	}
	result.Skipped = skippedOnly(result.Paths, warnings)
	return result
}

// skippedOnly reports whether a run wrote or removed nothing and warned that it
// skipped something or preserved a file it could not edit. Such a result is
// skipped rather than unchanged, so it never reads as "already current" or
// "not installed" when the file was left alone.
func skippedOnly(paths, warnings []string) bool {
	return len(paths) == 0 && slices.ContainsFunc(warnings, func(warning string) bool {
		return strings.HasPrefix(warning, "skipped:") || common.IsPreservedWarning(warning)
	})
}

// ResolveRoot turns a scope into the root adapters resolve their paths against:
// the working directory for project configuration, the home directory for
// global configuration. An explicit override wins over both.
func ResolveRoot(scope platform.Scope, override string) (string, error) {
	if override != "" {
		return override, nil
	}
	if scope == platform.ScopeGlobal {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("locate home directory: %w", err)
		}
		return home, nil
	}

	root, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("locate working directory: %w", err)
	}
	return root, nil
}

// FormatPath renders a written path relative to the scope root, using a ~
// prefix when the resolved root is the home directory. Both sides are resolved
// to absolute paths first, so a relative root (such as --root .) and paths an
// adapter resolved absolutely, like swival and project hooks, follow the same
// rule.
func FormatPath(root, path string) string {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return path
	}
	absPath := path
	if !filepath.IsAbs(absPath) {
		absPath, err = filepath.Abs(absPath)
		if err != nil {
			return path
		}
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return path
	}
	if rel == "." {
		return path
	}
	if home := homeDir(); home != "" && absRoot == home {
		sep := string(filepath.Separator)
		// A path outside the home directory has no "~" form. A redirected
		// XDG_CONFIG_HOME reaches one, and abbreviating it would print a path
		// like "~/../../tmp/x", which the reader cannot paste back.
		if rel == ".." || strings.HasPrefix(rel, ".."+sep) {
			return path
		}
		return "~" + sep + rel
	}
	return rel
}

// homeDir returns the home directory, or an empty string when it cannot be
// determined. It only affects how a path is printed.
func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// UnchangedLabel describes a host that had nothing to do, in the direction it
// was asked to work.
//
// The two directions mean opposite things by "no change". An install whose
// entry is already in place has a configuration that is up to date, so it
// reports "already current". An uninstall that found no managed entry has
// nothing to take out, and calling that "already current" would assert a state
// the file does not hold: the entry it names is absent.
func UnchangedLabel(removing bool) string {
	if removing {
		return "not installed"
	}
	return "already current"
}

// CountResults classifies every result once into its summary group.
func CountResults(results []Result) SummaryCounts {
	var counts SummaryCounts
	for _, result := range results {
		switch {
		case result.Error != "":
			counts.Failed++
		case result.Skipped:
			counts.Skipped++
		case len(result.Paths) > 0:
			counts.Changed++
		case result.Differing:
			counts.Differing++
		default:
			counts.Unchanged++
		}
	}
	return counts
}

// Summary counts the hosts that changed something, for a closing line.
func Summary(results []Result, removing, dryRun bool) string {
	counts := CountResults(results)

	verb := "configured"
	switch {
	case dryRun:
		verb = "would change"
	case removing:
		verb = "removed"
	}
	parts := []string{fmt.Sprintf("%d %s", counts.Changed, verb)}
	if counts.Differing > 0 {
		parts = append(parts, fmt.Sprintf("%d with a differing entry", counts.Differing))
	}
	if counts.Unchanged > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", counts.Unchanged, UnchangedLabel(removing)))
	}
	if counts.Skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", counts.Skipped))
	}
	if counts.Failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", counts.Failed))
	}
	return strings.Join(parts, ", ")
}

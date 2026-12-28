package install

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// TrustRequest describes one trust or untrust run.
type TrustRequest struct {
	Scope  platform.Scope
	Root   string
	Spec   mcpinstall.Spec
	Hosts  []string
	DryRun bool
}

// RunTrust persists or removes server-wide MCP tool approvals for the requested
// hosts. A host that has no documented persistent approval file, or whose file
// holds a setting that cannot be edited safely, is skipped with a reason rather
// than treated as a failure.
func RunTrust(req TrustRequest, removing bool) ([]Result, error) {
	if strings.TrimSpace(req.Spec.Name) == "" {
		return nil, errors.New("server name is required")
	}
	root, err := ResolveRoot(req.Scope, req.Root)
	if err != nil {
		return nil, err
	}
	target := platform.Target{Scope: req.Scope, Root: root}
	opts := common.Options{
		ServerName: req.Spec.Name,
		DryRun:     req.DryRun,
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
		truster, reason := trusterFor(adapter, req.Scope)
		if truster == nil {
			results = append(results, Result{Host: host, Warnings: []string{"skipped: " + reason}, Skipped: true})
			continue
		}

		run := truster.Trust
		if removing {
			run = truster.Untrust
		}
		paths, warnings, runErr := run(target, opts)

		result := Result{Host: host}
		if runErr != nil {
			result.Error = runErr.Error()
			failures++
			results = append(results, result)
			continue
		}
		result.Paths = make([]string, 0, len(paths))
		for _, path := range paths {
			result.Paths = append(result.Paths, FormatPath(root, path))
		}
		result.Warnings = warnings
		result.Skipped = skippedOnly(result.Paths, warnings)
		results = append(results, result)
	}

	if failures > 0 {
		return results, fmt.Errorf("%d of %d hosts failed", failures, len(req.Hosts))
	}
	return results, nil
}

// trusterFor returns the adapter's trust writer for scope, or nil and the
// reason there is none.
func trusterFor(adapter platform.Adapter, scope platform.Scope) (platform.Truster, string) {
	const unsupported = "host has no persistent MCP tool approval configuration"
	if reporter, reports := adapter.(platform.TrustReporter); reports {
		if status := reporter.TrustInfo(scope); !status.Supported {
			if status.Reason == "" {
				return nil, unsupported
			}
			return nil, status.Reason
		}
	}
	supported := true
	if aware, ok := adapter.(platform.TrustScopeSupport); ok {
		supported = aware.SupportsTrustScope(scope)
	} else if aware, ok := adapter.(platform.ScopeSupport); ok {
		supported = aware.SupportsScope(scope)
	}
	if !supported {
		return nil, fmt.Sprintf("no %s-level trust configuration; pass --scope %s", scope, otherScope(scope))
	}
	truster, ok := adapter.(platform.Truster)
	if !ok {
		return nil, unsupported
	}
	return truster, ""
}

// removeApprovals clears what trust wrote for a server that has just been
// uninstalled, so it cannot pre-approve a later server of the same name, and
// merges the outcome into the uninstall result.
func removeApprovals(adapter platform.Adapter, target platform.Target, opts common.Options, result *Result) {
	truster, _ := trusterFor(adapter, target.Scope)
	if truster == nil {
		return
	}
	name := common.EntryName(opts)
	// A former name that spells its tools like the current one shares the
	// current server's approval rules, which must stay.
	if name != opts.ServerName && common.SanitizeToolSegment(name) == common.SanitizeToolSegment(opts.ServerName) {
		return
	}
	opts.ServerName = name
	opts.PurgeApprovals = true

	paths, warnings, err := truster.Untrust(target, opts)
	if err != nil {
		result.Error = fmt.Sprintf("remove tool approvals: %v", err)
		return
	}
	for _, path := range paths {
		if formatted := FormatPath(target.Root, path); !slices.Contains(result.Paths, formatted) {
			result.Paths = append(result.Paths, formatted)
		}
	}
	for _, warning := range warnings {
		// "not installed" is expected once the entry is gone.
		if !strings.HasPrefix(warning, "skipped:") {
			result.Warnings = append(result.Warnings, warning)
		}
	}
	// Removing an approval makes this a change. A preserved approval file keeps
	// the result skipped only while the run changed nothing else.
	result.Skipped = skippedOnly(result.Paths, result.Warnings)
}

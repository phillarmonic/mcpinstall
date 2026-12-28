package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
)

// runTrust handles the trust and untrust commands.
func runTrust(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer, removing bool) int {
	name := CommandTrust
	if removing {
		name = CommandUntrust
	}

	var (
		hosts  string
		scope  string
		root   string
		format string
		dryRun bool
	)

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&hosts, "host", "", "comma-separated hosts to act on, or "+catalog.All+" (required)")
	fs.StringVar(&scope, "scope", string(platform.ScopeProject), "configuration scope: project or global")
	fs.StringVar(&root, "root", "", "directory the scope resolves against (default: cwd, or home for global scope)")
	fs.StringVar(&format, "format", "text", "output format: text or json")
	fs.BoolVar(&dryRun, "dry-run", false, "report pending changes without writing")

	fs.Usage = func() {
		printf(stderr, "usage: %s %s --host <%s> [flags]\n\n", program(spec), name, strings.Join(catalog.Selectors(), "|"))
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(hosts) == "" {
		printf(stderr, "%s %s requires --host (supported: %s)\n\n", program(spec), name, strings.Join(catalog.Selectors(), ", "))
		fs.Usage()
		return 2
	}
	if format != "text" && format != "json" {
		printf(stderr, "unsupported format %q (supported: text, json)\n", format)
		return 2
	}

	resolvedHosts, err := catalog.ResolveList(hosts, "")
	if err != nil {
		printf(stderr, "%v\n", err)
		return 2
	}
	scopeValue, err := platform.ParseScope(scope)
	if err != nil {
		printf(stderr, "%v\n", err)
		return 2
	}
	resolvedRoot, err := install.ResolveRoot(scopeValue, root)
	if err != nil {
		printf(stderr, "%v\n", err)
		return 1
	}

	results, runErr := install.RunTrust(install.TrustRequest{
		Spec:   spec,
		Hosts:  resolvedHosts,
		Scope:  scopeValue,
		Root:   root,
		DryRun: dryRun,
	}, removing)

	if format == "json" {
		writeTrustJSON(stdout, scopeValue, resolvedRoot, results, dryRun, removing)
	} else {
		writeTrustText(stdout, scopeValue, resolvedRoot, results, removing, dryRun)
	}

	if runErr != nil {
		printf(stderr, "%v\n", runErr)
		return 1
	}
	return 0
}

func writeTrustText(w io.Writer, scope platform.Scope, root string, results []install.Result, removing, dryRun bool) {
	if dryRun {
		printf(w, "dry run: no files were written\n")
	}
	printf(w, "%s scope: %s\n\n", scope, root)

	verb := "trusted"
	switch {
	case dryRun && removing:
		verb = "would untrust"
	case dryRun:
		verb = "would trust"
	case removing:
		verb = "untrusted"
	}

	for _, result := range results {
		if result.Error != "" {
			printf(w, "%s: error: %s\n", result.Host, result.Error)
			continue
		}
		if result.Skipped {
			writeSkipped(w, result.Host, result.Warnings)
			continue
		}
		if len(result.Paths) == 0 {
			if removing {
				printf(w, "%s: not trusted\n", result.Host)
			} else {
				printf(w, "%s: already trusted\n", result.Host)
			}
		}
		for _, path := range result.Paths {
			printf(w, "%s: %s %s\n", result.Host, verb, path)
		}
		for _, warning := range result.Warnings {
			printf(w, "%s: warning: %s\n", result.Host, warning)
		}
	}

	printf(w, "\n%s\n", trustSummary(results, removing, dryRun))
}

func writeTrustJSON(w io.Writer, scope platform.Scope, root string, results []install.Result, dryRun, removing bool) {
	action := CommandTrust
	if removing {
		action = CommandUntrust
	}
	payload := map[string]any{
		"action":  action,
		"scope":   string(scope),
		"root":    root,
		"dry_run": dryRun,
		"summary": install.CountResults(results),
		"results": results,
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(payload)
}

func trustSummary(results []install.Result, removing, dryRun bool) string {
	counts := install.CountResults(results)
	verb := "trusted"
	switch {
	case dryRun:
		verb = "would change"
	case removing:
		verb = "untrusted"
	}
	unchanged := "already trusted"
	if removing {
		unchanged = "not trusted"
	}
	parts := []string{fmt.Sprintf("%d %s", counts.Changed, verb)}
	if counts.Unchanged > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", counts.Unchanged, unchanged))
	}
	if counts.Skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", counts.Skipped))
	}
	if counts.Failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", counts.Failed))
	}
	return strings.Join(parts, ", ")
}

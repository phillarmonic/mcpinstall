package cli

import (
	"encoding/json"
	"flag"
	"io"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/skills"
)

// runApplySkills handles install-skills and uninstall-skills.
func runApplySkills(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer, removing bool) int {
	name := CommandInstallSkills
	if removing {
		name = CommandUninstallSkills
	}

	var (
		agent  string
		scope  string
		root   string
		format string
		force  bool
		dryRun bool
	)

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&agent, "agent", "", "comma-separated skills hosts, or "+skills.All+" (required)")
	fs.StringVar(&scope, "scope", string(platform.ScopeProject), "skills scope: project or global")
	fs.StringVar(&root, "root", "", "directory the scope resolves against (default: cwd, or home for global scope)")
	fs.StringVar(&format, "format", "text", "output format: text or json")
	fs.BoolVar(&force, "force", false, "replace a same-named skill that is not managed")
	fs.BoolVar(&dryRun, "dry-run", false, "report pending changes without writing")

	fs.Usage = func() {
		printf(stderr, "usage: %s %s --agent <%s> [flags]\n\n", program(spec), name, strings.Join(append(skills.Names(), skills.Both, skills.All), "|"))
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(agent) == "" {
		printf(stderr, "%s %s requires --agent (supported: %s)\n\n", program(spec), name, strings.Join(append(skills.Names(), skills.Both, skills.All), ", "))
		fs.Usage()
		return 2
	}
	if format != "text" && format != "json" {
		printf(stderr, "unsupported format %q (supported: text, json)\n", format)
		return 2
	}

	agents, err := skills.ResolveList(agent)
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

	results, runErr := install.RunSkills(install.SkillRequest{
		Spec:   spec,
		Agents: agents,
		Scope:  scopeValue,
		Root:   root,
		Force:  force,
		DryRun: dryRun,
	}, removing)

	if format == "json" {
		writeSkillsJSON(stdout, scopeValue, resolvedRoot, results, dryRun, removing)
	} else {
		writeSkillsText(stdout, scopeValue, resolvedRoot, results, removing, dryRun)
	}

	if runErr != nil {
		printf(stderr, "%v\n", runErr)
		return 1
	}
	return 0
}

func writeSkillsText(w io.Writer, scope platform.Scope, root string, results []install.SkillResult, removing, dryRun bool) {
	if dryRun {
		printf(w, "dry run: no files were written\n")
	}
	printf(w, "%s scope: %s\n\n", scope, root)

	verb := "wrote"
	switch {
	case dryRun && removing:
		verb = "would remove"
	case dryRun:
		verb = "would write"
	case removing:
		verb = "removed"
	}

	for _, result := range results {
		if result.Error != "" {
			printf(w, "%s: error: %s\n", result.Agent, result.Error)
			continue
		}
		if result.Skipped {
			writeSkipped(w, result.Agent, result.Warnings)
			continue
		}
		if len(result.Paths) == 0 {
			printf(w, "%s: %s\n", result.Agent, install.UnchangedLabel(removing))
		}
		for _, path := range result.Paths {
			printf(w, "%s: %s %s\n", result.Agent, verb, path)
		}
		for _, warning := range result.Warnings {
			printf(w, "%s: warning: %s\n", result.Agent, warning)
		}
	}

	printf(w, "\n%s\n", install.SkillSummary(results, removing, dryRun))
}

func writeSkillsJSON(w io.Writer, scope platform.Scope, root string, results []install.SkillResult, dryRun, removing bool) {
	action := CommandInstallSkills
	if removing {
		action = CommandUninstallSkills
	}
	payload := map[string]any{
		"action":  action,
		"scope":   string(scope),
		"root":    root,
		"dry_run": dryRun,
		"summary": install.CountSkillResults(results),
		"results": results,
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(payload)
}

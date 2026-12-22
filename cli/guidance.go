package cli

import (
	"errors"
	"flag"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
)

func guidanceCommandName(req install.GuidanceRequest) string {
	switch {
	case req.Global && req.Removing:
		return CommandGlobalGuidance + " " + CommandUninstall
	case req.Global:
		return CommandGlobalGuidance + " " + CommandInstall
	case req.Removing:
		return CommandUninstallGuidance
	default:
		return CommandInstallGuidance
	}
}

// runApplyGuidance handles project and user-level guidance install and uninstall.
func runApplyGuidance(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer, req install.GuidanceRequest) int {
	name := guidanceCommandName(req)

	var root, harness string
	var force, dryRun bool

	rootHelp := "project root directory (default: current directory)"
	if req.Global {
		rootHelp = "directory to treat as home (default: the user home directory)"
	}

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&root, "root", "", rootHelp)
	fs.StringVar(&harness, "harness", "all", guidanceHarnessHelp(spec))
	fs.BoolVar(&force, "force", false, "overwrite existing guidance files")
	fs.BoolVar(&dryRun, "dry-run", false, "report pending changes without writing")

	fs.Usage = func() {
		if req.Global {
			printGlobalGuidanceUsage(spec, stderr)
			return
		}
		printf(stderr, "usage: %s %s [flags]\n\n", program(spec), name)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}

	if root == "" {
		if req.Global {
			home, err := os.UserHomeDir()
			if err != nil {
				printf(stderr, "locate home directory: %v\n", err)
				return 1
			}
			root = home
		} else {
			root = "."
		}
	}

	req.Root = root
	req.Harness = harness
	req.Force = force
	req.DryRun = dryRun

	reports, err := install.ApplyGuidanceReport(spec, req)
	if err != nil {
		printf(stderr, "error: %v\n", err)
		if errors.Is(err, install.ErrUnknownGuidanceHarness) || errors.Is(err, install.ErrInvalidGuidanceHarness) {
			return 2
		}
		return 1
	}

	changed := make([]install.GuidanceReport, 0, len(reports))
	kept := make([]install.GuidanceReport, 0)
	for _, report := range reports {
		switch {
		case len(report.KeptFor) > 0:
			kept = append(kept, report)
		case report.Changed:
			changed = append(changed, report)
		}
	}

	if len(changed) == 0 && len(kept) == 0 {
		if req.Removing {
			printf(stdout, "guidance not installed\n")
		} else {
			printf(stdout, "guidance already current\n")
		}
		return 0
	}

	verb := "wrote"
	pastVerb := "written"
	if req.Removing {
		verb = "removed"
		pastVerb = "removed"
	}
	if req.DryRun {
		verb = "would write"
		if req.Removing {
			verb = "would remove"
		}
	}

	if req.DryRun {
		printf(stdout, "dry run: no files were written\n")
	}

	sortReports := func(items []install.GuidanceReport) {
		slices.SortFunc(items, func(a, b install.GuidanceReport) int {
			return strings.Compare(guidanceReportLabel(a), guidanceReportLabel(b))
		})
	}
	sortReports(changed)
	for _, report := range changed {
		printf(stdout, "%s: %s %s\n", guidanceReportLabel(report), verb, install.FormatPath(root, report.Path))
	}
	sortReports(kept)
	for _, report := range kept {
		keptVerb := "kept"
		switch {
		case report.Changed && req.DryRun:
			keptVerb = "would update"
		case report.Changed:
			keptVerb = "updated"
		}
		printf(stdout, "%s: %s %s (still used by %s)\n", guidanceReportLabel(report), keptVerb, install.FormatPath(root, report.Path), strings.Join(report.KeptFor, ", "))
	}

	if len(changed) > 0 {
		summary := pastVerb
		if req.DryRun {
			if req.Removing {
				summary = "would be removed"
			} else {
				summary = "would be written"
			}
		}
		printf(stdout, "\n%d harness guidance file(s) %s to %s\n", len(changed), summary, root)
	}
	if len(kept) > 0 {
		printf(stdout, "\n%d shared guidance file(s) kept because another embedded harness uses them\n", len(kept))
	}

	return 0
}

func guidanceReportLabel(report install.GuidanceReport) string {
	return strings.Join(report.Harnesses, ", ")
}

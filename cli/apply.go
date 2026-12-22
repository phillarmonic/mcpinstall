package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"slices"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/install"
	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

// options are the flags shared by install and uninstall. Fields follow the
// fieldalignment layout (map, strings, booleans) to keep the garbage
// collector's pointer scan tight.
type options struct {
	headers     headerFlags
	hosts       string
	scope       string
	root        string
	command     string
	transport   string
	url         string
	tokenEnvVar string
	toolMode    string
	format      string
	force       bool
	dryRun      bool
}

// headerFlags collects repeatable --header name=value flags.
type headerFlags map[string]string

func (h *headerFlags) String() string {
	if h == nil || len(*h) == 0 {
		return ""
	}
	pairs := make([]string, 0, len(*h))
	for name, value := range *h {
		pairs = append(pairs, name+"="+value)
	}
	slices.Sort(pairs)
	return strings.Join(pairs, ",")
}

func (h *headerFlags) Set(value string) error {
	name, headerValue, ok := strings.Cut(value, "=")
	if !ok || strings.TrimSpace(name) == "" {
		return errors.New("header must be name=value")
	}
	if *h == nil {
		*h = headerFlags{}
	}
	(*h)[strings.TrimSpace(name)] = strings.TrimSpace(headerValue)
	return nil
}

// runApply handles install and uninstall, which differ only in direction.
func runApply(spec mcpinstall.Spec, args []string, stdout, stderr io.Writer, removing bool) int {
	name := CommandInstall
	if removing {
		name = CommandUninstall
	}

	opts, err := parseApplyFlags(spec, name, args, stderr)
	if err != nil {
		return 2
	}

	hosts, err := catalog.ResolveList(opts.hosts, "")
	if err != nil {
		printf(stderr, "%v\n", err)
		return 2
	}
	scope, err := platform.ParseScope(opts.scope)
	if err != nil {
		printf(stderr, "%v\n", err)
		return 2
	}

	request := install.Request{
		Spec:  spec,
		Hosts: hosts,
		Scope: scope,
		Root:  opts.root,
		Options: common.Options{
			Command:     opts.command,
			Transport:   opts.transport,
			URL:         opts.url,
			TokenEnvVar: opts.tokenEnvVar,
			ToolMode:    opts.toolMode,
			Headers:     map[string]string(opts.headers),
			Force:       opts.force,
			DryRun:      opts.dryRun,
		},
	}

	root, err := install.ResolveRoot(request.Scope, request.Root)
	if err != nil {
		printf(stderr, "%v\n", err)
		return 1
	}

	results, runErr := install.Run(request, removing)

	if opts.format == "json" {
		writeJSON(stdout, scope, root, request, results, removing)
	} else {
		writeText(stdout, scope, root, request, results, removing)
	}

	if runErr != nil {
		printf(stderr, "%v\n", runErr)
		return 1
	}
	return 0
}

// parseApplyFlags parses the shared install/uninstall flag set.
func parseApplyFlags(spec mcpinstall.Spec, name string, args []string, stderr io.Writer) (options, error) {
	var opts options

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.hosts, "host", "", "comma-separated hosts to act on, or "+catalog.All+" (required)")
	fs.StringVar(&opts.scope, "scope", string(platform.ScopeProject), "configuration scope: project or global")
	fs.StringVar(&opts.root, "root", "", "directory the scope resolves against (default: cwd, or home for global scope)")
	fs.StringVar(&opts.command, "command", "", "executable hosts should launch (default \""+spec.Command+"\")")
	fs.StringVar(&opts.transport, "transport", "", "entry transport: stdio or http (default: http when --url is set)")
	fs.StringVar(&opts.url, "url", "", "remote MCP endpoint for http transport")
	fs.StringVar(&opts.tokenEnvVar, "token-env-var", "", "environment variable holding the bearer token for hosts that support it")
	fs.StringVar(&opts.toolMode, "tool-mode", "", "tool surface for hosts that support it: code-mode or native")
	fs.Var(&opts.headers, "header", "http header as name=value (repeatable)")
	fs.StringVar(&opts.format, "format", "text", "output format: text or json")
	fs.BoolVar(&opts.force, "force", false, "overwrite an existing managed entry")
	fs.BoolVar(&opts.dryRun, "dry-run", false, "report pending changes without writing")

	fs.Usage = func() {
		printf(stderr, "usage: %s %s --host <%s> [flags]\n\n", program(spec), name, strings.Join(catalog.Selectors(), "|"))
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if strings.TrimSpace(opts.hosts) == "" {
		printf(stderr, "%s %s requires --host (supported: %s)\n\n", program(spec), name, strings.Join(catalog.Selectors(), ", "))
		fs.Usage()
		return options{}, errors.New("missing host")
	}
	if opts.format != "text" && opts.format != "json" {
		printf(stderr, "unsupported format %q (supported: text, json)\n", opts.format)
		return options{}, errors.New("unsupported format")
	}
	if err := common.ValidateToolMode(opts.toolMode); err != nil {
		printf(stderr, "%v\n", err)
		return options{}, err
	}
	switch strings.ToLower(strings.TrimSpace(opts.transport)) {
	case "", "auto", common.TransportStdio, common.TransportHTTP:
	default:
		printf(stderr, "unsupported transport %q (supported: stdio, http)\n", opts.transport)
		return options{}, errors.New("unsupported transport")
	}
	return opts, nil
}

// writeText renders a run as one line per host.
func writeText(w io.Writer, scope platform.Scope, root string, req install.Request, results []install.Result, removing bool) {
	if req.Options.DryRun {
		printf(w, "dry run: no files were written\n")
	}
	printf(w, "%s scope: %s\n\n", scope, root)

	var verb string
	switch {
	case req.Options.DryRun && removing:
		verb = "would remove"
	case req.Options.DryRun:
		verb = "would write"
	case removing:
		verb = "removed"
	default:
		verb = "wrote"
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
		if len(result.Paths) == 0 && !result.Differing {
			printf(w, "%s: %s\n", result.Host, install.UnchangedLabel(removing))
		}
		for _, path := range result.Paths {
			printf(w, "%s: %s %s\n", result.Host, verb, path)
		}
		for _, warning := range result.Warnings {
			if common.IsKeptDifferentWarning(warning) {
				printf(w, "%s: %s\n", result.Host, warning)
				continue
			}
			printf(w, "%s: warning: %s\n", result.Host, warning)
		}
	}

	printf(w, "\n%s\n", install.Summary(results, removing, req.Options.DryRun))
}

// writeJSON renders a run as a machine-readable envelope.
func writeJSON(w io.Writer, scope platform.Scope, root string, req install.Request, results []install.Result, removing bool) {
	action := "install"
	if removing {
		action = "uninstall"
	}
	payload := map[string]any{
		"action":  action,
		"scope":   string(scope),
		"root":    root,
		"dry_run": req.Options.DryRun,
		"summary": install.CountResults(results),
		"results": results,
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	// The envelope only holds strings, numbers and slices, so encoding cannot
	// fail for anything but a broken writer.
	_ = encoder.Encode(payload)
}

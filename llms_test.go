package mcpinstall_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/cli"
	"github.com/phillarmonic/mcpinstall/platform/catalog"
	"github.com/phillarmonic/mcpinstall/platform/hooks"
	"github.com/phillarmonic/mcpinstall/platform/skills"
)

var (
	flagToken      = regexp.MustCompile("--[a-z][a-z0-9-]*")
	backtickValue  = regexp.MustCompile("`([^`]+)`")
	hostFlagValue  = regexp.MustCompile(`--host\s+([A-Za-z0-9_,-]+)`)
	agentFlagValue = regexp.MustCompile(`--agent\s+([A-Za-z0-9_,-]+)`)
	cliInvocation  = regexp.MustCompile(`(?:^|[\s"'$()/])(?:\./)?(?:mytool|tiny-mcp)(?:["'])?\s+([a-z][a-z0-9-]*)`)
)

func TestLLMsTxtHostsExist(t *testing.T) {
	text := readLLMsTxt(t)

	hosts := lineValues(t, text, "Hosts for --host:")
	for _, host := range hosts {
		if _, err := catalog.ResolveList(host, ""); err != nil {
			t.Errorf("docs/llms.txt names host %q that does not exist: %v", host, err)
		}
	}

	for _, value := range flagValues(text, hostFlagValue) {
		for entry := range strings.SplitSeq(value, ",") {
			if _, err := catalog.ResolveList(entry, ""); err != nil {
				t.Errorf("docs/llms.txt uses --host value %q that does not exist: %v", entry, err)
			}
		}
	}

	skillAgents := lineValues(t, text, "Skills hosts for --agent:")
	for _, agent := range skillAgents {
		if _, err := skills.ResolveList(agent); err != nil {
			t.Errorf("docs/llms.txt names skills host %q that does not exist: %v", agent, err)
		}
	}

	hookHosts := lineValues(t, text, "Hooks hosts for --agent:")
	for _, host := range hookHosts {
		if _, err := hooks.ResolveList(host); err != nil {
			t.Errorf("docs/llms.txt names hooks host %q that does not exist: %v", host, err)
		}
	}

	for _, value := range flagValues(text, agentFlagValue) {
		for entry := range strings.SplitSeq(value, ",") {
			if _, err := skills.ResolveList(entry); err != nil {
				if _, hookErr := hooks.ResolveList(entry); hookErr != nil {
					t.Errorf("docs/llms.txt uses --agent value %q that does not exist: %v", entry, err)
				}
			}
		}
	}
}

func TestLLMsTxtCommandsExist(t *testing.T) {
	text := readLLMsTxt(t)
	known := map[string]bool{
		cli.CommandInstall:                                     true,
		cli.CommandUninstall:                                   true,
		cli.CommandTrust:                                       true,
		cli.CommandUntrust:                                     true,
		cli.CommandUninstallLegacy:                             true,
		cli.CommandInstallGuidance:                             true,
		cli.CommandUninstallGuidance:                           true,
		cli.CommandGlobalGuidance:                              true,
		cli.CommandGlobalGuidance + " " + cli.CommandInstall:   true,
		cli.CommandGlobalGuidance + " " + cli.CommandUninstall: true,
		cli.CommandInstallSkills:                               true,
		cli.CommandUninstallSkills:                             true,
		cli.CommandInstallHooks:                                true,
		cli.CommandUninstallHooks:                              true,
		cli.CommandHosts:                                       true,
		cli.CommandVersion:                                     true,
		cli.CommandHelp:                                        true,
	}

	for _, command := range lineValues(t, text, "CLI commands:") {
		if !known[command] {
			t.Errorf("docs/llms.txt names command %q that does not exist", command)
		}
	}

	for _, block := range shellBlocks(text) {
		for line := range strings.SplitSeq(block, "\n") {
			for _, match := range cliInvocation.FindAllStringSubmatch(line, -1) {
				if !known[match[1]] {
					t.Errorf("docs/llms.txt shell example invokes unknown command %q in line %q", match[1], line)
				}
			}
		}
	}
}

func TestLLMsTxtFlagsExist(t *testing.T) {
	text := readLLMsTxt(t)
	known := knownCLIFlags(t)

	for _, flag := range lineValues(t, text, "CLI flags:") {
		if !known[flag] {
			t.Errorf("docs/llms.txt names flag %q that does not exist", flag)
		}
	}

	for _, span := range inlineCodeSpans(text) {
		for _, flag := range flagToken.FindAllString(span, -1) {
			if !known[flag] {
				t.Errorf("docs/llms.txt names flag %q that does not exist", flag)
			}
		}
	}

	for _, block := range shellBlocks(text) {
		for _, flag := range flagToken.FindAllString(block, -1) {
			if !known[flag] {
				t.Errorf("docs/llms.txt shell example uses flag %q that does not exist", flag)
			}
		}
	}
}

func TestLLMsTxtGoSnippetMatchesTinyMCP(t *testing.T) {
	text := readLLMsTxt(t)
	blocks := fencedBlocks(text, "go")
	if len(blocks) != 1 {
		t.Fatalf("docs/llms.txt has %d go fences, want 1", len(blocks))
	}
	snippet := blocks[0]

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "llms.txt", snippet, parser.AllErrors)
	if err != nil {
		t.Fatalf("docs/llms.txt Go snippet does not parse: %v", err)
	}
	if !strings.Contains(snippet, "//go:embed guidance/*") {
		t.Error("docs/llms.txt Go snippet is missing //go:embed guidance/*")
	}

	exampleBytes, err := os.ReadFile("examples/tiny-mcp/main.go")
	if err != nil {
		t.Fatal(err)
	}
	example := string(exampleBytes)

	for _, name := range []string{"version", "guidanceFS", "tinySkill", "spec", "main", "run"} {
		decl := declarationSource(fset, file, snippet, name)
		if decl == "" {
			t.Fatalf("docs/llms.txt Go snippet has no declaration %q", name)
		}
		if !strings.Contains(example, decl) {
			t.Errorf("docs/llms.txt Go declaration %q does not match examples/tiny-mcp/main.go:\n%s", name, decl)
		}
	}
}

func readLLMsTxt(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("docs/llms.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func lineValues(t *testing.T, text, prefix string) []string {
	t.Helper()
	var (
		found  int
		values []string
	)
	for line := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		found++
		for _, match := range backtickValue.FindAllStringSubmatch(line, -1) {
			values = append(values, match[1])
		}
	}
	if found != 1 {
		t.Fatalf("docs/llms.txt has %d lines starting with %q, want 1", found, prefix)
	}
	if len(values) == 0 {
		t.Fatalf("docs/llms.txt line starting with %q names no backticked values", prefix)
	}
	return values
}

func fencedBlocks(text, language string) []string {
	var (
		blocks  []string
		current []string
		inFence bool
	)
	for line := range strings.SplitSeq(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !inFence {
			if trimmed == "```"+language {
				inFence = true
				current = nil
			}
			continue
		}
		if trimmed == "```" {
			blocks = append(blocks, strings.Join(current, "\n")+"\n")
			inFence = false
			continue
		}
		current = append(current, line)
	}
	return blocks
}

func shellBlocks(text string) []string {
	return append(fencedBlocks(text, "sh"), fencedBlocks(text, "bash")...)
}

func inlineCodeSpans(text string) []string {
	var spans []string
	inFence := false
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for {
			start := strings.IndexByte(line, '`')
			if start < 0 {
				break
			}
			line = line[start+1:]
			end := strings.IndexByte(line, '`')
			if end < 0 {
				break
			}
			spans = append(spans, line[:end])
			line = line[end+1:]
		}
	}
	return spans
}

func flagValues(text string, pattern *regexp.Regexp) []string {
	var values []string
	for _, block := range shellBlocks(text) {
		for _, match := range pattern.FindAllStringSubmatch(block, -1) {
			values = append(values, match[1])
		}
	}
	return values
}

func knownCLIFlags(t *testing.T) map[string]bool {
	t.Helper()
	var out bytes.Buffer
	spec := mcpinstall.Spec{
		Name:    "mytool",
		Command: "mytool-mcp",
		Program: "mytool",
		Marker:  "mytool",
	}
	if code := cli.Run(spec, []string{cli.CommandHelp}, &out, &out); code != 0 {
		t.Fatalf("cli help exited %d: %s", code, out.String())
	}
	known := map[string]bool{}
	for _, flag := range flagToken.FindAllString(out.String(), -1) {
		known[flag] = true
	}
	if len(known) == 0 {
		t.Fatal("cli help named no flags")
	}
	return known
}

func declarationSource(fset *token.FileSet, file *ast.File, src, name string) string {
	for _, decl := range file.Decls {
		switch typed := decl.(type) {
		case *ast.FuncDecl:
			if typed.Name.Name == name {
				return src[fset.Position(typed.Pos()).Offset:fset.Position(typed.End()).Offset]
			}
		case *ast.GenDecl:
			for _, spec := range typed.Specs {
				switch value := spec.(type) {
				case *ast.ValueSpec:
					for _, ident := range value.Names {
						if ident.Name == name {
							return src[fset.Position(typed.Pos()).Offset:fset.Position(typed.End()).Offset]
						}
					}
				case *ast.TypeSpec:
					if value.Name.Name == name {
						return src[fset.Position(typed.Pos()).Offset:fset.Position(typed.End()).Offset]
					}
				}
			}
		}
	}
	return ""
}

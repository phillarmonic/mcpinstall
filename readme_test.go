package mcpinstall_test

import (
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpinstall/platform/catalog"
)

var (
	readmeHostCounts = regexp.MustCompile("`catalog\\.Names\\(\\)` lists ([0-9]+) MCP host names: ([0-9]+) that `--host all` expands to")
	readmeHostRow    = regexp.MustCompile("^\\| `([^`]+)` \\|")
)

func TestREADMEHostTableMatchesCatalog(t *testing.T) {
	text := readREADME(t)
	got := readmeHostTable(t, text)
	want := catalog.Names()
	if !slices.Equal(got, want) {
		t.Fatalf("README host table = %v, want catalog.Names() = %v", got, want)
	}

	matches := readmeHostCounts.FindAllStringSubmatch(text, -1)
	if len(matches) != 1 {
		t.Fatalf("README must state the catalog.Names() and --host all counts once, found %d matches", len(matches))
	}
	namesCount, err := strconv.Atoi(matches[0][1])
	if err != nil {
		t.Fatalf("README catalog count %q: %v", matches[0][1], err)
	}
	allCount, err := strconv.Atoi(matches[0][2])
	if err != nil {
		t.Fatalf("README --host all count %q: %v", matches[0][2], err)
	}
	if namesCount != len(want) {
		t.Errorf("README says catalog.Names() lists %d hosts, catalog has %d", namesCount, len(want))
	}
	all, err := catalog.ResolveList("all", "")
	if err != nil {
		t.Fatalf("catalog.ResolveList(all): %v", err)
	}
	if allCount != len(all) {
		t.Errorf("README says --host all expands to %d hosts, catalog expands to %d", allCount, len(all))
	}
}

func TestREADMEQuickStartMatchesTinyMCP(t *testing.T) {
	text := readREADME(t)
	blocks := fencedBlocks(text, "go")
	if len(blocks) != 1 {
		t.Fatalf("README has %d go fences, want 1", len(blocks))
	}
	snippet := blocks[0]
	lineCount := strings.Count(strings.TrimSuffix(snippet, "\n"), "\n") + 1
	if lineCount >= 25 {
		t.Fatalf("README quick start has %d lines, want fewer than 25", lineCount)
	}

	source := snippet
	if !strings.HasPrefix(source, "package ") {
		source = "package main\n\n" + source
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "README.md", source, parser.AllErrors)
	if err != nil {
		t.Fatalf("README Go quick start does not parse: %v", err)
	}

	exampleBytes, err := os.ReadFile("examples/tiny-mcp/main.go")
	if err != nil {
		t.Fatal(err)
	}
	example := string(exampleBytes)
	for _, name := range []string{"guidanceFS", "spec", "main"} {
		decl := declarationSource(fset, file, source, name)
		if decl == "" {
			t.Fatalf("README quick start has no declaration %q", name)
		}
		if !strings.Contains(example, decl) {
			t.Errorf("README quick start declaration %q does not match examples/tiny-mcp/main.go:\n%s", name, decl)
		}
	}
	if !strings.Contains(snippet, "//go:embed guidance/*") {
		t.Error("README quick start is missing //go:embed guidance/*")
	}
}

func readREADME(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func readmeHostTable(t *testing.T, text string) []string {
	t.Helper()
	const header = "| Catalog name | Host | Scopes | Format |"
	lines := strings.Split(text, "\n")
	start := -1
	for i, line := range lines {
		if line == header {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("README has no host table header %q", header)
	}

	var names []string
	seen := make(map[string]bool)
	for _, line := range lines[start+2:] {
		if !strings.HasPrefix(line, "|") {
			break
		}
		match := readmeHostRow.FindStringSubmatch(line)
		if match == nil {
			t.Fatalf("README host table row has no backticked catalog name: %q", line)
		}
		name := match[1]
		if seen[name] {
			t.Fatalf("README host table names %q twice", name)
		}
		seen[name] = true
		names = append(names, name)
	}
	if len(names) == 0 {
		t.Fatal("README host table has no rows")
	}
	slices.Sort(names)
	return names
}

package catalog_test

import (
	"testing"

	"github.com/phillarmonic/mcpinstall/platform/catalog"
	"github.com/phillarmonic/mcpinstall/platform/hooks"
	"github.com/phillarmonic/mcpinstall/platform/skills"
)

// TestGrokAliasesAgreeAcrossHostsSkillsAndHooks pins the rename aliases on
// every surface so MCP hosts, Agent Skills and hooks cannot drift apart.
func TestGrokAliasesAgreeAcrossHostsSkillsAndHooks(t *testing.T) {
	aliases := map[string]string{
		"grok-build":         "grok",
		"grok-cli":           "grok",
		"grok-tui":           "grok",
		"grok-desktop":       "cursor",
		"grok-build-desktop": "cursor",
	}
	for alias, want := range aliases {
		t.Run(alias, func(t *testing.T) {
			hosts, err := catalog.ResolveList(alias, "")
			if err != nil || len(hosts) != 1 || hosts[0] != want {
				t.Fatalf("catalog.ResolveList(%q) = %v, %v; want [%s]", alias, hosts, err, want)
			}
			skill, ok := skills.Lookup(alias)
			if !ok || skill.Agent != want {
				t.Fatalf("skills.Lookup(%q) = %q, %v; want %q", alias, skill.Agent, ok, want)
			}
			hook, ok := hooks.Lookup(alias)
			if !ok || hook.Agent != want {
				t.Fatalf("hooks.Lookup(%q) = %q, %v; want %q", alias, hook.Agent, ok, want)
			}
		})
	}
}

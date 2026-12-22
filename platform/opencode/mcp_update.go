package opencode

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

const settingsLabel = "OpenCode MCP settings"

// serversKey is the server table OpenCode V1 reads directly under mcp. V2 uses
// mcp.servers; keeping that key strict leaves an unrelated mcpServers object
// untouched.
const serversKey = "mcp"

const (
	defaultProjectConfig = "opencode.json"
	defaultGlobalConfig  = "opencode.jsonc"
)

// projectCandidates and globalCandidates are ordered from highest to lowest
// precedence. OpenCode 2 merges every discovered configuration rather than
// reading only the first file: any .opencode/opencode.json(c) overrides a
// direct opencode.json(c), and opencode.jsonc overrides opencode.json in the
// same directory (observed with OpenCode 2.5.1 and documented at
// https://v2.opencode.ai/config#locations). Writing to the highest-precedence
// existing file keeps a lower-precedence file from overriding the managed entry.
//
// The V2 locations page lists only opencode.json(c) under the global directory,
// so config.json is not a V2 candidate.
var (
	projectCandidates = []string{
		filepath.Join(".opencode", "opencode.jsonc"),
		filepath.Join(".opencode", "opencode.json"),
		"opencode.jsonc",
		"opencode.json",
	}
	globalCandidates = []string{"opencode.jsonc", "opencode.json"}
)

// ConfigPath returns the OpenCode file holding MCP servers for the target scope.
// OpenCode V1 and V2 share these locations. Both scopes have a configuration
// file, so neither is refused.
func ConfigPath(target platform.Target) (string, error) {
	if target.Scope == platform.ScopeGlobal {
		return highestPrecedence(configDir(target.Root), globalCandidates, defaultGlobalConfig)
	}
	return highestPrecedence(target.Root, projectCandidates, defaultProjectConfig)
}

// highestPrecedence returns the first existing file candidate, or the host's
// default filename when none exists. A directory where a file is expected is
// skipped because OpenCode cannot load it as configuration.
func highestPrecedence(dir string, candidates []string, fallback string) (string, error) {
	for _, name := range candidates {
		candidate := filepath.Join(dir, name)
		info, err := os.Stat(candidate)
		switch {
		case err == nil && !info.IsDir():
			return candidate, nil
		case err == nil:
		case !errors.Is(err, os.ErrNotExist):
			return "", err
		}
	}
	return filepath.Join(dir, fallback), nil
}

// configDir returns the directory OpenCode keeps its user-level configuration
// in. It honours XDG_CONFIG_HOME, which OpenCode itself resolves against.
func configDir(home string) string {
	return configDirFor(home, os.Getenv)
}

// configDirFor is configDir with the environment supplied, so both branches
// stay testable from whichever machine runs the suite.
func configDirFor(home string, lookupEnv func(string) string) string {
	if configHome := lookupEnv("XDG_CONFIG_HOME"); configHome != "" {
		return filepath.Join(configHome, "opencode")
	}
	return filepath.Join(home, ".config", "opencode")
}

// serverEntry builds the V1 MCP entry OpenCode expects. Its shape differs from
// every other JSON host: the command and its arguments share one array, "type"
// distinguishes local from remote, and V1 carries enabled: true. V2 migration
// uses this exact shape to recognize an entry written by an earlier version.
func serverEntry(opts common.Options) map[string]any {
	if common.IsHTTP(opts) {
		entry := common.AddType(common.ManagedHTTP(opts, "url"), "remote")
		entry["enabled"] = true
		return entry
	}
	command := make([]any, 0, len(opts.Args)+1)
	command = append(command, opts.Command)
	for _, arg := range opts.Args {
		command = append(command, arg)
	}
	return map[string]any{
		"type":    "local",
		"command": command,
		"enabled": true,
	}
}

// upsertMCP merges the managed V1 entry into the OpenCode configuration.
func upsertMCP(path string, opts common.Options) (bool, string, error) {
	return common.UpsertMCPServerInKeyOnly(
		path,
		settingsLabel,
		serversKey,
		opts.ServerName,
		serverEntry(opts),
		opts,
	)
}

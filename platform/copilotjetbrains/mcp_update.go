package copilotjetbrains

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/phillarmonic/mcpinstall/platform"
	"github.com/phillarmonic/mcpinstall/platform/common"
)

const settingsLabel = "Copilot for JetBrains MCP settings"

// pluginDir is the directory the plugin uses below the platform configuration
// directory when XDG_CONFIG_HOME is not an absolute path.
//
// McpConfigurationService.getConfigPath and
// CopilotInstructionsConfigurationService in plugin 1.21.1-261 resolve:
//
//   - an absolute XDG_CONFIG_HOME -> $XDG_CONFIG_HOME/github-copilot/mcp.json,
//     with no "intellij" segment, on every OS;
//   - otherwise on Windows -> %LOCALAPPDATA%\github-copilot\intellij\mcp.json,
//     falling back to %USERPROFILE%\AppData\Local\github-copilot\intellij\mcp.json;
//   - otherwise -> ~/.config/github-copilot/intellij/mcp.json.
//
// The "intellij" segment is a fixed literal rather than the running product:
// com/github/copilot/util/PathKt in the plugin's core jar resolves both the
// fallback ".config/github-copilot/intellij" and the Windows
// "AppData/Local/github-copilot/intellij" as constant strings, so GoLand,
// PyCharm and IntelliJ IDEA all share one file when XDG_CONFIG_HOME is unset.
var pluginDir = filepath.Join("github-copilot", "intellij")

// mcpPath returns the file the JetBrains plugin reads its MCP servers from.
func mcpPath(target platform.Target) (string, error) {
	switch target.Scope {
	case platform.ScopeProject:
		return filepath.Join(target.Root, ".github", "mcp.json"), nil
	case platform.ScopeGlobal:
		return filepath.Join(ConfigDir(target.Root), "mcp.json"), nil
	default:
		return "", fmt.Errorf("unsupported scope %q", target.Scope)
	}
}

// ConfigDir returns the directory the plugin resolves its MCP file and
// global-copilot-instructions.md against for the current platform.
func ConfigDir(home string) string {
	return ConfigDirFor(runtime.GOOS, home, os.Getenv)
}

// ConfigDirFor is ConfigDir with the platform and environment supplied, so
// every branch stays testable from whichever machine runs the suite. home is
// the user's home directory, or the scope root standing in for it; on Windows
// it is the resolved USERPROFILE. A relative XDG_CONFIG_HOME is ignored.
func ConfigDirFor(goos, home string, lookupEnv func(string) string) string {
	if xdg := strings.TrimSpace(lookupEnv("XDG_CONFIG_HOME")); isAbsolutePath(goos, xdg) {
		return filepath.Join(xdg, "github-copilot")
	}
	if goos == "windows" {
		if local := strings.TrimSpace(lookupEnv("LOCALAPPDATA")); local != "" {
			return filepath.Join(local, pluginDir)
		}
		profile := home
		if profile == "" {
			profile = strings.TrimSpace(lookupEnv("USERPROFILE"))
		}
		return filepath.Join(profile, "AppData", "Local", pluginDir)
	}
	return filepath.Join(home, ".config", pluginDir)
}

// isAbsolutePath checks the platform's own absolute-path rules rather than the
// host's, so a test can exercise the Windows branch from another OS.
func isAbsolutePath(goos, path string) bool {
	if path == "" {
		return false
	}
	if goos == "windows" {
		if len(path) >= 3 &&
			(path[0] >= 'A' && path[0] <= 'Z' || path[0] >= 'a' && path[0] <= 'z') &&
			path[1] == ':' && (path[2] == '\\' || path[2] == '/') {
			return true
		}
		return len(path) >= 2 &&
			(path[0] == '\\' || path[0] == '/') &&
			(path[1] == '\\' || path[1] == '/')
	}
	return strings.HasPrefix(path, "/")
}

// staleConfigPath returns the old user-level file location this package wrote
// when XDG_CONFIG_HOME was set, so an install or uninstall can remove the
// managed entry left behind. It is empty when the current resolver does not
// select the XDG branch or when the path equals the current one.
func staleConfigPath(goos, home string, lookupEnv func(string) string) string {
	xdg := strings.TrimSpace(lookupEnv("XDG_CONFIG_HOME"))
	if !isAbsolutePath(goos, xdg) {
		return ""
	}
	stale := filepath.Join(xdg, "github-copilot", "intellij", "mcp.json")
	current := filepath.Join(ConfigDirFor(goos, home, lookupEnv), "mcp.json")
	if stale == current {
		return ""
	}
	return stale
}

func staleMCPPath(target platform.Target) string {
	if target.Scope != platform.ScopeGlobal {
		return ""
	}
	return staleConfigPath(runtime.GOOS, target.Root, os.Getenv)
}

// projectOverrideWarning reports when a project .mcp.json also defines the
// managed server. ProjectMcpConfigurationService reads .github/mcp.json first
// and .mcp.json after it, with the later entry winning.
func projectOverrideWarning(target platform.Target, name string) string {
	if target.Scope != platform.ScopeProject {
		return ""
	}
	// #nosec G304 -- path is under the project root the caller asked to change.
	cfg, malformed, err := common.ReadJSONObject(filepath.Join(target.Root, ".mcp.json"))
	if err != nil || malformed {
		return ""
	}
	servers, ok := cfg["mcpServers"].(map[string]any)
	if !ok {
		return ""
	}
	if _, exists := servers[name]; !exists {
		return ""
	}
	return fmt.Sprintf(".mcp.json also defines %s under mcpServers; the JetBrains plugin reads it after .github/mcp.json and that entry wins", name)
}

// serverEntry builds the JetBrains plugin's entry. It keeps the plain stdio
// shape it has always read and names the transport on a remote entry.
func serverEntry(opts common.Options) map[string]any {
	if common.IsHTTP(opts) {
		return common.AddType(common.ManagedHTTP(opts, "url"), common.TransportHTTP)
	}
	return common.ManagedServer(opts)
}

// upsertMCP merges the managed entry into the JetBrains configuration. The
// plugin names its server table "servers", the same key VS Code uses, and has
// never used the older "mcpServers" spelling. The strict writer is used so an
// unrelated "mcpServers" object is left as the user wrote it rather than being
// renamed onto a key that would make those servers live.
func upsertMCP(path string, opts common.Options) (bool, string, error) {
	return common.UpsertMCPServerInKeyOnly(
		path,
		settingsLabel,
		"servers",
		opts.ServerName,
		serverEntry(opts),
		opts,
	)
}

func removeMCP(path string, opts common.Options) (bool, string, error) {
	return common.RemoveMCPServerInKeyOnly(path, settingsLabel, "servers", common.EntryName(opts), opts)
}

func appendWarning(warnings []string, warning string) []string {
	if warning == "" {
		return warnings
	}
	return append(warnings, warning)
}

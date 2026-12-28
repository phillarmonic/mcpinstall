package hooks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHookUninstallKeepsAFileWithUserSettings(t *testing.T) {
	list := []Hook{{Event: "session-start", Command: "demo-server"}}
	opts := Options{Marker: "demo-server"}
	d := Descriptor{Label: "test", DeleteWhenEmpty: true, Events: zcodeEvents}
	writers := map[string]func(path string, removing bool) error{
		"zero": func(path string, removing bool) error {
			_, _, err := writeZero(d, path, list, opts, removing)
			return err
		},
		"kiro": func(path string, removing bool) error {
			_, _, err := writeKiro(d, path, list, opts, removing)
			return err
		},
	}
	for name, write := range writers {
		for _, content := range []string{"", "{\n  \"mine\": 1\n}\n"} {
			path := filepath.Join(t.TempDir(), "hooks.json")
			if content != "" {
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			for _, removing := range []bool{false, true} {
				if err := write(path, removing); err != nil {
					t.Fatalf("%s removing=%v: %v", name, removing, err)
				}
			}
			data, err := os.ReadFile(path)
			if content == "" {
				if !os.IsNotExist(err) {
					t.Errorf("%s left its own file behind: %v\n%s", name, err, data)
				}
				continue
			}
			if err != nil || !strings.Contains(string(data), `"mine": 1`) || strings.Contains(string(data), "demo-server") {
				t.Errorf("%s: err=%v\n%s", name, err, data)
			}
		}
	}
}

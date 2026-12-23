// Package gittest provides hermetic temporary git repositories for tests.
package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaatinga/commit/internal/settings"
)

// Isolate hides the developer's git configuration and any repository
// variables inherited from the environment (a git hook exports GIT_DIR, for
// example), so tests only ever touch their own temp repositories.
func Isolate(t *testing.T) {
	t.Helper()
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "GIT_") {
			t.Setenv(name, "") // registers the restore
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	t.Setenv("LC_ALL", "C")
}

// NewRepo creates an empty temp repository with an identity and points
// settings.RepositoryPath at it for the duration of the test.
func NewRepo(t *testing.T) string {
	t.Helper()
	Isolate(t)

	dir := t.TempDir()
	Git(t, dir, "init", "-q")
	Git(t, dir, "config", "user.name", "Test")
	Git(t, dir, "config", "user.email", "test@example.com")

	previous := settings.RepositoryPath
	settings.RepositoryPath = dir
	t.Cleanup(func() { settings.RepositoryPath = previous })

	return dir
}

// Git runs git in dir, fails the test on error and returns the trimmed output.
func Git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...) //nolint:gosec // G204: test helper, arguments come from the tests.
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// WriteFile creates or overwrites a file in dir.
func WriteFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

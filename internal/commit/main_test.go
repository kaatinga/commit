package commit

import (
	"context"
	"flag"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kaatinga/mistralai-go"
	"github.com/urfave/cli/v2"

	"github.com/kaatinga/commit/internal/gittest"
	"github.com/kaatinga/commit/internal/settings"
)

const fakeMessage = "Add a file"

// setup prepares a repository with one untracked file and replaces the model
// with a fake, so no test here can reach the real API.
func setup(t *testing.T) (repo string, cCtx *cli.Context) {
	t.Helper()
	repo = gittest.NewRepo(t)
	gittest.WriteFile(t, repo, "file.txt", "content\n")

	previousRequest, previousKey, previousDryRun := requestMessage, settings.APIKey, settings.DryRun
	t.Cleanup(func() {
		requestMessage, settings.APIKey, settings.DryRun = previousRequest, previousKey, previousDryRun
	})
	settings.APIKey = "fake"
	settings.DryRun = false
	requestMessage = func(context.Context, string, []mistralai.ChatMessage) (string, error) {
		return fakeMessage, nil
	}

	cCtx = cli.NewContext(cli.NewApp(), flag.NewFlagSet("", flag.ContinueOnError), nil)
	cCtx.Context = t.Context()
	return repo, cCtx
}

// captureStdout returns what fn prints. The output is small enough for the pipe buffer.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	previous := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = previous }()

	fn()

	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestGenerate_Commits(t *testing.T) {
	repo, cCtx := setup(t)

	var err error
	out := captureStdout(t, func() { err = Generate(cCtx) })
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if !strings.Contains(out, "Added commit") {
		t.Errorf("output lacks the confirmation: %q", out)
	}
	if got := gittest.Git(t, repo, "log", "-1", "--format=%s"); got != fakeMessage {
		t.Errorf("commit message = %q, want %q", got, fakeMessage)
	}
}

func TestGenerate_DryRunDoesNotCommit(t *testing.T) {
	repo, cCtx := setup(t)
	settings.DryRun = true

	var err error
	out := captureStdout(t, func() { err = Generate(cCtx) })
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if !strings.Contains(out, fakeMessage) {
		t.Errorf("output lacks the message: %q", out)
	}
	if status := gittest.Git(t, repo, "status", "--porcelain"); status != "?? file.txt" {
		t.Errorf("dry run changed the repository: %q", status)
	}
}

func TestGenerate_FailingHook(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell hook")
	}
	repo, cCtx := setup(t)
	hook := filepath.Join(repo, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o750); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho 'hook says no' >&2\nexit 1\n"
	if err := os.WriteFile(hook, []byte(script), 0o700); err != nil { //nolint:gosec // G306: a hook must be executable.
		t.Fatal(err)
	}

	var err error
	out := captureStdout(t, func() { err = Generate(cCtx) })
	if err == nil || !strings.Contains(err.Error(), "hook says no") {
		t.Errorf("Generate() error = %v, want the hook's message", err)
	}
	if strings.Contains(out, "Added commit") {
		t.Errorf("a failed commit was reported as added: %q", out)
	}
}

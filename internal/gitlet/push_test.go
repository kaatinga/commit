package gitlet

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaatinga/commit/internal/gittest"
	"github.com/kaatinga/commit/internal/settings"
)

// newRepoWithRemote returns a repository that is one commit ahead of a local
// bare remote, and the path of that remote.
func newRepoWithRemote(t *testing.T) (repo, remote string) {
	t.Helper()
	repo = gittest.NewRepo(t)
	remote = t.TempDir()
	gittest.Git(t, remote, "init", "-q", "--bare")
	gittest.Git(t, repo, "remote", "add", "origin", remote)
	gittest.Git(t, repo, "commit", "-q", "--allow-empty", "-m", "first")
	gittest.Git(t, repo, "push", "-q", "-u", "origin", "HEAD")
	gittest.Git(t, repo, "commit", "-q", "--allow-empty", "-m", "second")
	return repo, remote
}

func TestPush(t *testing.T) {
	repo, remote := newRepoWithRemote(t)

	if err := Push(nil); err != nil {
		t.Fatalf("Push() error = %v", err)
	}

	branch := gittest.Git(t, repo, "symbolic-ref", "HEAD")
	if got, want := gittest.Git(t, remote, "rev-parse", branch), gittest.Git(t, repo, "rev-parse", "HEAD"); got != want {
		t.Errorf("remote is at %s, want %s", got, want)
	}
}

func TestPush_DryRun(t *testing.T) {
	repo, remote := newRepoWithRemote(t)
	settings.DryRun = true
	t.Cleanup(func() { settings.DryRun = false })

	branch := gittest.Git(t, repo, "symbolic-ref", "HEAD")
	before := gittest.Git(t, remote, "rev-parse", branch)
	// A ref only the remote has: a fetch would bring it into the repository.
	gittest.Git(t, remote, "branch", "remote-only", branch)

	if err := Push(nil); err != nil {
		t.Fatalf("Push() error = %v", err)
	}

	if after := gittest.Git(t, remote, "rev-parse", branch); after != before {
		t.Errorf("dry run pushed: remote moved from %s to %s", before, after)
	}
	if refs := gittest.Git(t, repo, "for-each-ref", "refs/remotes/origin/remote-only"); refs != "" {
		t.Errorf("dry run fetched: %s", refs)
	}
}

func TestPush_ErrorIncludesGitOutput(t *testing.T) {
	t.Run("fetch", func(t *testing.T) {
		repo := gittest.NewRepo(t)
		gittest.Git(t, repo, "remote", "add", "origin", filepath.Join(t.TempDir(), "missing"))

		if err := Push(nil); err == nil || !strings.Contains(err.Error(), "does not appear to be a git repository") {
			t.Errorf("Push() error = %v, want git's message", err)
		}
	})

	t.Run("push", func(t *testing.T) {
		repo, _ := newRepoWithRemote(t)
		gittest.Git(t, repo, "checkout", "-q", "-b", "no-upstream")

		if err := Push(nil); err == nil || !strings.Contains(err.Error(), "has no upstream branch") {
			t.Errorf("Push() error = %v, want git's message", err)
		}
	})
}

func TestOpen(t *testing.T) {
	repo := gittest.NewRepo(t)
	if err := Open(repo); err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	if err := Open(t.TempDir()); err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("Open() error = %v, want git's message", err)
	}
}

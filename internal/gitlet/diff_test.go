package gitlet

import (
	"strings"
	"testing"

	"github.com/kaatinga/commit/internal/gittest"
)

func TestNewGitInfo(t *testing.T) {
	gittest.NewRepo(t)

	info, err := NewGitInfo("test")
	if err != nil {
		t.Fatalf("NewGitInfo() error = %v", err)
	}
	if info.Msg != "test" {
		t.Errorf("NewGitInfo().Msg = %q, want %q", info.Msg, "test")
	}
}

func TestNewGitInfo_MissingIdentity(t *testing.T) {
	for _, key := range []string{"user.name", "user.email"} {
		t.Run(key, func(t *testing.T) {
			dir := gittest.NewRepo(t)
			gittest.Git(t, dir, "config", "--unset", key)

			if _, err := NewGitInfo("test"); err == nil {
				t.Fatalf("NewGitInfo() succeeded without %s", key)
			}
		})
	}
}

func TestGetDiff(t *testing.T) {
	dir := gittest.NewRepo(t)
	gittest.WriteFile(t, dir, "tracked.txt", "old\n")

	// Without any commit yet, everything is untracked.
	diff, err := GetDiff(testLimit)
	if err != nil {
		t.Fatalf("GetDiff() before the first commit: %v", err)
	}
	if !strings.Contains(diff, "+old") {
		t.Errorf("diff before the first commit lacks the new file:\n%s", diff)
	}

	gittest.Git(t, dir, "add", "-A")
	gittest.Git(t, dir, "commit", "-q", "-m", "init")
	gittest.WriteFile(t, dir, "tracked.txt", "new\n")
	gittest.WriteFile(t, dir, "untracked.txt", "fresh\n")

	diff, err = GetDiff(testLimit)
	if err != nil {
		t.Fatalf("GetDiff() error = %v", err)
	}
	for _, want := range []string{"-old", "+new", "+fresh"} {
		if !strings.Contains(diff, want) {
			t.Errorf("diff lacks %q:\n%s", want, diff)
		}
	}

	files, err := GetFileList()
	if err != nil {
		t.Fatalf("GetFileList() error = %v", err)
	}
	if want := "tracked.txt\nuntracked.txt\n"; files != want {
		t.Errorf("GetFileList() = %q, want %q", files, want)
	}
}

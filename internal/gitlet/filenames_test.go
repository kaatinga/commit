package gitlet

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kaatinga/commit/internal/gittest"
)

func TestUnusualFilenames(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not allow these names")
	}

	names := []string{" leading", "trailing ", "файл.txt", "tab\there", `quo"te`, "-", "--output=x", "HEAD"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			dir := gittest.NewRepo(t)
			gittest.WriteFile(t, dir, name, "original content\n")

			check := func(state, wantLine string) {
				t.Helper()
				files, err := GetFileList()
				if err != nil {
					t.Fatalf("GetFileList() %s: %v", state, err)
				}
				if files != name+"\n" {
					t.Errorf("GetFileList() %s = %q, want %q", state, files, name+"\n")
				}
				diff, err := GetDiff(testLimit)
				if err != nil {
					t.Fatalf("GetDiff() %s: %v", state, err)
				}
				if !strings.Contains(diff, wantLine) {
					t.Errorf("GetDiff() %s lacks %q:\n%s", state, wantLine, diff)
				}
			}

			check("untracked", "+original content")

			gittest.Git(t, dir, "add", "-A")
			gittest.Git(t, dir, "commit", "-q", "-m", "init")
			gittest.WriteFile(t, dir, name, "changed content\n")
			check("tracked", "+changed content")
		})
	}
}

func TestGetDiff_EmptyUntrackedFile(t *testing.T) {
	dir := gittest.NewRepo(t)
	gittest.WriteFile(t, dir, "empty.txt", "")

	diff, err := GetDiff(testLimit)
	if err != nil {
		t.Fatalf("GetDiff() error = %v", err)
	}
	if !strings.Contains(diff, "empty.txt") {
		t.Errorf("diff does not mention the empty file:\n%s", diff)
	}
}

// git diff --no-index cannot compare these with /dev/null, but they must not
// block the commit.
func TestGetDiff_UntrackedDirectoryEntries(t *testing.T) {
	dir := gittest.NewRepo(t)
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	nested := filepath.Join(dir, "nested")
	if err := os.Mkdir(nested, 0o750); err != nil {
		t.Fatal(err)
	}
	gittest.Git(t, nested, "init", "-q")

	files, err := untrackedFiles()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"link", "nested/"}; !slices.Equal(files, want) {
		t.Fatalf("untrackedFiles() = %q, want %q", files, want)
	}

	diff, err := GetDiff(testLimit)
	if err != nil {
		t.Fatalf("GetDiff() error = %v", err)
	}
	for _, want := range []string{"New symbolic link: link -> ", "New nested repository: nested/"} {
		if !strings.Contains(diff, want) {
			t.Errorf("diff lacks %q:\n%s", want, diff)
		}
	}
	if strings.Contains(diff, "error:") {
		t.Errorf("git's error text leaked into the diff:\n%s", diff)
	}
}

func TestDiffUntracked_MissingFile(t *testing.T) {
	gittest.NewRepo(t)

	var out strings.Builder
	if err := diffUntracked(&out, "missing.txt"); err == nil {
		t.Fatalf("a missing file was accepted, diff = %q", out.String())
	}
}

// The file can vanish or become unreadable after it was listed; git reports
// that with exit code 1, the same as "files differ".
func TestDiffNoIndex_GitError(t *testing.T) {
	gittest.NewRepo(t)

	var out strings.Builder
	err := diffNoIndex(&out, "missing.txt")
	if err == nil {
		t.Fatalf("git's failure was taken for a diff: %q", out.String())
	}
	if !strings.Contains(err.Error(), "Could not access") {
		t.Errorf("error lacks git's message: %v", err)
	}
}

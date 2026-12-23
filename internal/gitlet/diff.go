package gitlet

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kaatinga/commit/internal/settings"
)

// GetDiff returns the diff of all changes, tracked and untracked, cut to about
// limit bytes. Output beyond the limit is never held in memory.
func GetDiff(limit int) (string, error) {
	// One byte over the limit is enough to know that the diff must be truncated.
	b := &limitedBuffer{limit: limit + 1}

	if hasHEAD() {
		if err := gitOutputTo(b, "diff", "HEAD", "--diff-algorithm=minimal", "--"); err != nil {
			return "", err
		}
	}

	untracked, err := untrackedFiles()
	if err != nil {
		return "", err
	}
	for _, f := range untracked {
		if b.buf.Len() > limit {
			break
		}
		if err := diffUntracked(b, f); err != nil {
			return "", err
		}
	}

	return Truncate(b.buf.String(), limit), nil
}

func GetFileList() (string, error) {
	var b strings.Builder

	if hasHEAD() {
		tracked, err := gitOutput("diff", "HEAD", "--name-only", "-z", "--diff-algorithm=minimal", "--")
		if err != nil {
			return "", err
		}
		for _, f := range splitNUL(tracked) {
			b.WriteString(f)
			b.WriteByte('\n')
		}
	}

	untracked, err := untrackedFiles()
	if err != nil {
		return b.String(), err
	}
	for _, f := range untracked {
		b.WriteString(f)
		b.WriteByte('\n')
	}

	return b.String(), nil
}

func hasHEAD() bool {
	_, err := RunCommand(settings.RepositoryPath, "git", "rev-parse", "--verify", "HEAD")
	return err == nil
}

// untrackedFiles lists untracked paths relative to the repository root, exactly
// as they are named on disk. A nested repository is listed with a trailing slash.
func untrackedFiles() ([]string, error) {
	out, err := gitOutput("ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, fmt.Errorf("failed to list untracked files: %w", err)
	}

	return splitNUL(out), nil
}

// splitNUL splits the output of a git command run with -z. Without -z git
// quotes non-ASCII and special characters, so names would not match the disk.
func splitNUL(out string) []string {
	var names []string
	for name := range strings.SplitSeq(out, "\x00") {
		if name != "" {
			names = append(names, name)
		}
	}
	return names
}

// diffUntracked writes a description of a new path to w: a diff for regular
// text files, and words for everything else. Large and binary files are not
// worth sending; symlinks and nested repositories cannot be compared with the
// null device by git diff --no-index when they lead to a directory.
func diffUntracked(w io.Writer, path string) error {
	fullPath := filepath.Join(settings.RepositoryPath, path)
	info, err := os.Lstat(fullPath)
	if err != nil {
		return fmt.Errorf("failed to read untracked file: %w", err)
	}

	switch {
	case info.IsDir():
		_, err = fmt.Fprintf(w, "New nested repository: %s\n", path)
		return err
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(fullPath)
		if err != nil {
			return fmt.Errorf("failed to read untracked symbolic link: %w", err)
		}
		_, err = fmt.Fprintf(w, "New symbolic link: %s -> %s\n", path, target)
		return err
	}

	binary, err := isBinary(fullPath)
	if err != nil {
		return fmt.Errorf("failed to read untracked file: %w", err)
	}
	switch {
	case binary:
		_, err = fmt.Fprintf(w, "New binary file: %s (%d bytes)\n", path, info.Size())
		return err
	case info.Size() > maxUntrackedFileSize:
		_, err = fmt.Fprintf(w, "New large file, content omitted: %s (%d bytes)\n", path, info.Size())
		return err
	default:
		return diffNoIndex(w, path)
	}
}

func diffNoIndex(w io.Writer, path string) error {
	if path == "-" {
		path = "./-" // a bare "-" means stdin, even after "--"
	}

	//nolint:gosec // G204: no shell is involved, and "--" keeps path from being read as an option.
	c := exec.Command("git", "diff", "--no-index", "--diff-algorithm=minimal", "--", os.DevNull, path)
	c.Dir = settings.RepositoryPath
	stdout := &countingWriter{w: w}
	var stderr bytes.Buffer
	c.Stdout, c.Stderr = stdout, &stderr

	err := c.Run()
	// Exit code 1 means both "files differ" and "could not read the file"; only
	// the former prints a diff.
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok && exitErr.ExitCode() == 1 &&
		stdout.n > 0 && !hasErrorLine(stderr.String()) {
		err = nil
	}
	if err != nil {
		return withOutput(fmt.Errorf("failed to diff untracked file %q: %w", path, err), stderr.String())
	}

	return nil
}

func hasErrorLine(stderr string) bool {
	for line := range strings.Lines(stderr) {
		if strings.HasPrefix(line, "error:") {
			return true
		}
	}
	return false
}

type Message struct {
	Msg string
}

// configValue returns the effective value of a git config key, resolving
// local, included and global config the same way git itself does. A missing
// key yields an empty string rather than an error.
func configValue(key string) (string, error) {
	value, err := gitOutput("config", "--get", key)
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok && exitErr.ExitCode() == 1 {
			return "", nil
		}
		return "", err
	}

	return strings.TrimSpace(value), nil
}

func NewGitInfo(msg string) (*Message, error) {
	name, err := configValue("user.name")
	if err != nil {
		return nil, fmt.Errorf("unable to get git config: %w", err)
	}
	if name == "" {
		return nil, errors.New("user name is not set")
	}

	email, err := configValue("user.email")
	if err != nil {
		return nil, fmt.Errorf("unable to get git config: %w", err)
	}
	if email == "" {
		return nil, errors.New("user email is not set")
	}

	return &Message{Msg: msg}, nil
}

// RunCommand runs a command and returns its combined output. On failure the
// error includes that output, because it holds the actual reason: a hook's
// message, a conflict, an authentication problem.
func RunCommand(dir, name string, args ...string) (string, error) {
	//nolint:gosec // G204: no shell is involved; callers pass "git" and constant arguments, except the
	// commit message, which is the value of -m and so cannot be read as an option.
	c := exec.Command(name, args...)
	if dir != "" {
		c.Dir = dir
	}

	output, err := c.CombinedOutput()
	if err != nil {
		return string(output), withOutput(fmt.Errorf("failed to run %s: %w", name, err), string(output))
	}

	return string(output), nil
}

// gitOutput runs git in the repository and returns only its standard output, so
// that warnings cannot end up in data that is parsed or sent to the model.
func gitOutput(args ...string) (string, error) {
	var stdout strings.Builder
	if err := gitOutputTo(&stdout, args...); err != nil {
		return "", err
	}

	return stdout.String(), nil
}

// gitOutputTo is gitOutput that writes to w instead of collecting the output.
func gitOutputTo(w io.Writer, args ...string) error {
	c := exec.Command("git", args...) //nolint:gosec // G204: no shell is involved, and callers pass constant arguments.
	c.Dir = settings.RepositoryPath
	var stderr bytes.Buffer
	c.Stdout, c.Stderr = w, &stderr

	if err := c.Run(); err != nil {
		return withOutput(fmt.Errorf("failed to run git %s: %w", args[0], err), stderr.String())
	}

	return nil
}

// withOutput appends what the command printed, if anything, to its error.
func withOutput(err error, output string) error {
	output = strings.TrimSpace(output)
	if output == "" {
		return err
	}
	return fmt.Errorf("%w\n%s", err, output)
}

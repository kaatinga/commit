package gitlet

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kaatinga/commit/internal/settings"
)

func GetDiff() (string, error) {
	var b strings.Builder

	if hasHEAD() {
		tracked, err := RunCommand(settings.RepositoryPath, "git", "diff", "HEAD", "--diff-algorithm=minimal")
		if err != nil {
			return tracked, err
		}
		b.WriteString(tracked)
	}

	untracked, err := untrackedFiles()
	if err != nil {
		return b.String(), err
	}
	for _, f := range untracked {
		diff, err := diffNoIndex(f)
		if err != nil {
			return b.String(), err
		}
		b.WriteString(diff)
	}

	return b.String(), nil
}

func GetFileList() (string, error) {
	var b strings.Builder

	if hasHEAD() {
		tracked, err := RunCommand(settings.RepositoryPath, "git", "diff", "HEAD", "--name-only", "--diff-algorithm=minimal")
		if err != nil {
			return tracked, err
		}
		b.WriteString(tracked)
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

func untrackedFiles() ([]string, error) {
	out, err := RunCommand(settings.RepositoryPath, "git", "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, fmt.Errorf("failed to list untracked files: %w", err)
	}

	var files []string
	for line := range strings.SplitSeq(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

func diffNoIndex(path string) (string, error) {
	//nolint:gosec // G204: no shell is involved, and "--" keeps path from being read as an option.
	c := exec.Command("git", "diff", "--no-index", "--diff-algorithm=minimal", "--", os.DevNull, path)
	if settings.RepositoryPath != "" {
		c.Dir = settings.RepositoryPath
	}

	output, err := c.CombinedOutput()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok && exitErr.ExitCode() == 1 {
			return string(output), nil
		}
		return string(output), fmt.Errorf("failed to diff untracked file %q: %w", path, err)
	}

	return string(output), nil
}

type Message struct {
	Msg string
}

// configValue returns the effective value of a git config key, resolving
// local, included and global config the same way git itself does. A missing
// key yields an empty string rather than an error.
func configValue(key string) (string, error) {
	c := exec.Command("git", "config", "--get", key) //nolint:gosec // G204: no shell is involved, and callers pass constant keys.
	if settings.RepositoryPath != "" {
		c.Dir = settings.RepositoryPath
	}

	output, err := c.CombinedOutput()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok && exitErr.ExitCode() == 1 {
			return "", nil
		}
		return "", fmt.Errorf("failed to run git config --get %s: %w", key, err)
	}

	return strings.TrimSpace(string(output)), nil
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

func RunCommand(dir, name string, args ...string) (string, error) {
	//nolint:gosec // G204: no shell is involved; callers pass "git" and constant arguments, except the
	// commit message, which is the value of -m and so cannot be read as an option.
	c := exec.Command(name, args...)
	if dir != "" {
		c.Dir = dir
	}

	output, err := c.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("failed to run %s: %w", name, err)
	}

	return string(output), nil
}

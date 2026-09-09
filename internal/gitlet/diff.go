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

type Scope string

const (
	LocalScope  Scope = "--local"
	GlobalScope Scope = "--global"
)

func NewGitInfo(msg string, scope Scope) (*Message, error) {
	gitInfo := &Message{Msg: msg}

	// get user info
	name, err := RunCommand(settings.RepositoryPath, "git", "config", string(scope), "--get", "user.name")
	if err != nil {
		return nil, fmt.Errorf("unable to get git config: %w", err)
	}

	if strings.TrimSpace(name) == "" {
		if scope == GlobalScope {
			return nil, errors.New("user name is not set")
		}

		return NewGitInfo(msg, GlobalScope)
	}

	email, err := RunCommand(settings.RepositoryPath, "git", "config", string(scope), "--get", "user.email")
	if err != nil || strings.TrimSpace(email) == "" {
		if scope == GlobalScope {
			return nil, errors.New("user email is not set")
		}

		return NewGitInfo(msg, GlobalScope)
	}

	return gitInfo, nil
}

func RunCommand(dir, name string, args ...string) (string, error) {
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

package gitlet

import (
	"fmt"

	"github.com/kaatinga/commit/internal/settings"
)

func (gi *Message) Commit() error {
	if err := AddAll(settings.RepositoryPath); err != nil {
		return fmt.Errorf("failed to add files: %w", err)
	}

	if _, err := RunCommand(settings.RepositoryPath, "git", "commit", "-m", gi.Msg); err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}
	return nil
}

func AddAll(dir string) error {
	_, err := RunCommand(dir, "git", "add", "-A")
	// seems to never return output
	return err
}

package gitlet

import (
	"fmt"

	"path/filepath"
	"strings"

	"github.com/kaatinga/commit/internal/settings"
)

func Open(path string) error {
	root, err := RunCommand(path, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("unable to open git repository in %s: %w", path, err)
	}

	settings.RepositoryPath = filepath.Clean(strings.TrimSpace(root))

	return nil
}

package gitlet

import (
	"fmt"

	"github.com/kaatinga/commit/internal/settings"

	"github.com/urfave/cli/v2"
)

// Push fetches and pushes the current branch. It does neither in dry-run mode.
func Push(_ *cli.Context) error {
	if settings.DryRun {
		fmt.Println("Dryrun: nothing is fetched or pushed")
		return nil
	}

	output, err := RunCommand(settings.RepositoryPath, "git", "fetch")
	if output != "" {
		fmt.Println(output)
	}
	if err != nil {
		return fmt.Errorf("git fetch failed: %w", err)
	}

	output, err = RunCommand(settings.RepositoryPath, "git", "push")
	if output != "" {
		fmt.Println(output)
	}

	return err
}

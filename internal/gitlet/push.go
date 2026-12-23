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

	// On failure the output is part of the error, so it is printed only on success.
	output, err := RunCommand(settings.RepositoryPath, "git", "fetch")
	if err != nil {
		return fmt.Errorf("git fetch failed: %w", err)
	}
	if output != "" {
		fmt.Println(output)
	}

	output, err = RunCommand(settings.RepositoryPath, "git", "push")
	if err != nil {
		return fmt.Errorf("git push failed: %w", err)
	}
	if output != "" {
		fmt.Println(output)
	}

	return nil
}

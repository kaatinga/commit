package commit

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kaatinga/mistralai-go"
	"github.com/urfave/cli/v2"

	"github.com/kaatinga/commit/internal/gitlet"
	"github.com/kaatinga/commit/internal/mistralx"
	"github.com/kaatinga/commit/internal/settings"
)

const (
	colorCyan       = "\033[36m"
	colorGreen      = "\033[32m"
	colorReset      = "\033[0m"
	requestTemplate = `
Prepare a commit message for the following changes:

Files:
%s
----------------
Code diff:
%s
`

	apiContext = `System Instruction:

You are the "commit API" with the specific task of generating commit messages for code changes.

For each request, always generate a COMMIT MESSAGE.

COMMIT MESSAGE MUST precisely reflects the provided in the request code diff. Response JSON format and examples:

{
	"message": "Update git pull function to handle the case when a reference is not found"
}

{
	"message": "Add a new function to calculate the sum of two numbers"
}

The response must contain only one field "message" with the commit message.

Required commit message style:
	- commit message must be brief
	- do not praise the changes, we just state what was changed, not why
	- do not put dot in the end of the last sentence

Files are provided by 'git diff --name-only --diff-algorithm=minimal' command.
Code diff is provided by 'git diff --diff-algorithm=minimal' command.
`

	requestTimeout = 25 * time.Second
	maxDiffBytes   = 48 * 1024
)

// requestMessage asks the model for a commit message; tests replace it with a fake.
var requestMessage = mistralx.NewRequest

func Generate(cCtx *cli.Context) error {
	if settings.APIKey == "" {
		return cli.Exit("Mistral API key is not specified", 1)
	}

	ctx, cancelFunc := context.WithTimeout(cCtx.Context, requestTimeout)
	defer cancelFunc()

	gptRequest, err := prepareRequest()
	if err != nil {
		if errors.Is(err, errNoChanges) {
			return nil
		}
		return err
	}

	commitMessage, err := requestMessage(ctx, settings.APIKey, gptRequest)
	if err != nil {
		return err
	}

	if settings.DryRun {
		fmt.Printf("Dryrun: commit message:\n%s\n", commitMessage)
		return nil
	}

	gitInfo, err := gitlet.NewGitInfo(commitMessage)
	if err != nil {
		return err
	}

	if err = gitInfo.Commit(); err != nil {
		return err
	}

	fmt.Printf("💪 Added commit:\n%s%s%s\n", colorCyan, commitMessage, colorReset)
	return nil
}

var errNoChanges = errors.New("nothing to commit")

func prepareRequest() ([]mistralai.ChatMessage, error) {
	files, err := gitlet.GetFileList()
	if err != nil {
		return nil, fmt.Errorf("failed to get file list: %w", err)
	}

	if files == "" {
		fmt.Printf("%sNothing is changed, no commit is needed.%s\n", colorGreen, colorReset)
		return nil, errNoChanges
	}

	var diff string
	diff, err = gitlet.GetDiff()
	if err != nil {
		return nil, fmt.Errorf("failed to get diff: %w", err)
	}

	if len(diff) > maxDiffBytes {
		diff = diff[:maxDiffBytes] + "\n... diff truncated ..."
	}

	messages := []mistralai.ChatMessage{
		{
			Role:    "system",
			Content: apiContext,
		},
		{
			Role:    "user",
			Content: fmt.Sprintf(requestTemplate, files, diff),
		},
	}

	return messages, nil
}

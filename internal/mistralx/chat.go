package mistralx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/kaatinga/mistralai-go"
)

const (
	// model is the Mistral chat model used to generate commit messages.
	model = mistralai.ChatModelMistralSmallLatest
	// maxTokens caps the response; a commit message is a single short line.
	maxTokens = 135
)

// NewRequest returns a commit message generated from the provided chat messages.
func NewRequest(ctx context.Context, apiKey string, messages []mistralai.ChatMessage) (string, error) {
	client, err := mistralai.NewClient(apiKey, mistralai.WithRejectedPostRetries())
	if err != nil {
		return "", err
	}
	return doRequest(ctx, client, messages, 5)
}

type CommitOutput struct {
	Message string `json:"message"`
}

// doRequest calls the Mistral chat completions API and parses the commit message
// out of the JSON response. Requests the API turns away (429/503) are repeated by
// the client itself; attempts here covers the rare case of an empty model response.
func doRequest(ctx context.Context, client mistralai.ChatCompleter, messages []mistralai.ChatMessage, attempts byte) (string, error) {
	resp, err := client.ChatCompletion(ctx, mistralai.ChatCompletionRequest{
		Model:     model,
		Messages:  messages,
		MaxTokens: maxTokens,
		ResponseFormat: &mistralai.ResponseFormat{
			Type: "json_object",
		},
	})
	if err != nil {
		return "", err
	}

	content, err := resp.FirstText()
	if err != nil {
		return "", fmt.Errorf("no usable response from AI 😢: %w", err)
	}

	var result CommitOutput
	if err = json.Unmarshal([]byte(content), &result); err != nil {
		return "", err
	}

	result.Message = strings.TrimSpace(result.Message)
	if result.Message == "" {
		if attempts > 0 {
			fmt.Println("🐌 The model returned an empty message, retrying...")
			return doRequest(ctx, client, messages, attempts-1)
		}

		return "", errors.New("no response from AI 😢")
	}

	return result.Message, nil
}

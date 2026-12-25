package mistralx

import (
	"context"
	"errors"
	"testing"

	"github.com/kaatinga/mistralai-go"
)

type fakeCompleter struct{ text, finishReason string }

func (f fakeCompleter) ChatCompletion(context.Context, mistralai.ChatCompletionRequest) (mistralai.ChatCompletionResponse, error) {
	return mistralai.ChatCompletionResponse{Choices: []mistralai.ChatCompletionResponseChoice{{
		Message:      mistralai.TextMessage(mistralai.RoleAssistant, f.text),
		FinishReason: f.finishReason,
	}}}, nil
}

func TestDoRequest(t *testing.T) {
	got, err := doRequest(t.Context(), fakeCompleter{`{"message":" Add a file "}`, mistralai.FinishReasonStop}, nil, 0)
	if err != nil || got != "Add a file" {
		t.Fatalf("message = %q, err = %v", got, err)
	}
}

func TestDoRequest_CutResponse(t *testing.T) {
	_, err := doRequest(t.Context(), fakeCompleter{`{"message":"Add a`, mistralai.FinishReasonLength}, nil, 0)
	if !errors.Is(err, mistralai.ErrIncompleteCompletion) {
		t.Fatalf("err = %v, want ErrIncompleteCompletion", err)
	}
}

package services

import (
	"context"
	"errors"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

type OpenAIClient struct {
	client openai.Client
}

func NewOpenAIClient() (*OpenAIClient, error) {
	apiKey := os.Getenv("OPEN_AI_API")
	if apiKey == "" {
		return nil, errors.New("Open AI API is not configured in environment")
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)

	return &OpenAIClient{client: client}, nil
}

func (c *OpenAIClient) GetSuggestions(ctx context.Context, prompt string) (string, error) {

	resp, err := c.client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(prompt)},
		Model: openai.ChatModelGPT5_5,
	})

	if err != nil {
		return "", err
	}

	output := resp.OutputText()
	return output, nil
}

func (c *OpenAIClient) GetSuggestionsFromTasks(ctx context.Context, tasks []any) ([]string, error) {
	_ = ctx
	_ = tasks
	return nil, nil
}

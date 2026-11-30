package services

import "context"

type AnthropicClient struct {
	apiKey string
}

func (c *AnthropicClient) GetSuggestions(ctx context.Context, prompt string) ([]string, error) {
	return nil, nil
}

func (c *AnthropicClient) GetSuggestionsFromTasks(ctx context.Context, tasks []any) ([]string, error) {
	return nil, nil
}

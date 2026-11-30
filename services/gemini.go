package services

import "context"

type GeminiClient struct {
	apiKey string
}

func (c *GeminiClient) GetSuggestions(ctx context.Context, prompt string) ([]string, error) {
	return nil, nil
}

func (c *GeminiClient) GetSuggestionsFromTasks(ctx context.Context, tasks []any) ([]string, error) {
	return nil, nil
}

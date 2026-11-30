package services

import "context"

type Provider int

const (
	OpenAI Provider = iota
	Anthropic
	Gemini
)

func (p Provider) String() string {
	switch p {
	case OpenAI:
		return "OpenAI"
	case Anthropic:
		return "Anthropic"
	case Gemini:
		return "Gemini"
	default:
		return "Unknown"
	}
}

type ModelService interface {
	GetSuggestions(ctx context.Context, prompt string) ([]string, error)
	GetSuggestionsFromTasks(ctx context.Context, tasks []any) ([]string, error)
}

func NewModelService(provider Provider, apiKey string) (ModelService, error) {
	switch provider {
	case OpenAI:
		return &OpenAIClient{apiKey: apiKey}, nil
	case Anthropic:
		return &AnthropicClient{apiKey: apiKey}, nil
	case Gemini:
		return &GeminiClient{apiKey: apiKey}, nil
	default:
		return nil, nil
	}
}

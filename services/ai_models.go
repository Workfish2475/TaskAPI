package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/invopop/jsonschema"
)

type Provider int

const (
	OpenAI Provider = iota
	Anthropic
	Gemini
)

type suggestionPayload struct {
	Suggestions []string `json:"suggestions"`
}

func GenerateSchema[T any]() (map[string]any, error) {
	reflector := jsonschema.Reflector{
		AllowAdditionalProperties: false,
		DoNotReference:            true,
	}
	var v T
	schema := reflector.Reflect(v)

	data, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}

	var rawSchema map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawSchema); err != nil {
		return nil, err
	}
	result := make(map[string]any, len(rawSchema))
	for key, value := range rawSchema {
		result[key] = value
	}
	return result, nil
}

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
		newClient, err := NewOpenAIClient()
		if err != nil {
			return nil, errors.New("Open AI API is not configured in environment")
		}

		return newClient, nil

	case Anthropic:
		newClient, err := NewClaudeClient()
		if err != nil {
			return nil, errors.New("Anthropic API is not configured in environment")
		}

		return newClient, nil

	case Gemini:
		return &GeminiClient{apiKey: apiKey}, nil
	default:
		return nil, nil
	}
}

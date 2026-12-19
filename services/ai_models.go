package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"todoAPI/models"

	"github.com/invopop/jsonschema"
)

type Provider int

const (
	OpenAI Provider = iota
	Anthropic
	Gemini
)

type suggestionPayload struct {
	Suggestions []string `json:"suggestions" jsonschema_description:"Actionable follow-up task titles"`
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

func buildTaskSuggestionsRequest(tasks []models.Task) (prompt string, schema map[string]any, err error) {
	schema, err = GenerateSchema[suggestionPayload]()
	if err != nil {
		return "", nil, fmt.Errorf("generate task suggestions schema: %w", err)
	}

	tasksJSON, err := json.Marshal(tasks)
	if err != nil {
		return "", nil, fmt.Errorf("marshal tasks: %w", err)
	}

	prompt = "Suggest actionable follow-up tasks based on these existing tasks:\n" + string(tasksJSON)
	return prompt, schema, nil
}

func parseSuggestions(text string) ([]string, error) {
	var payload suggestionPayload
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		return nil, fmt.Errorf("unmarshal suggestions: %w", err)
	}
	return payload.Suggestions, nil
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
	GetSuggestions(ctx context.Context, prompt string) (string, error)
	GetSuggestionsFromTasks(ctx context.Context, tasks []models.Task) ([]string, error)
}

func ParseProvider(s string) (Provider, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "openai", "chatgpt":
		return OpenAI, nil
	case "anthropic", "claude":
		return Anthropic, nil
	case "gemini":
		return Gemini, nil
	default:
		return 0, fmt.Errorf("unknown provider %q", s)
	}
}

func NewModelService(provider Provider) (ModelService, error) {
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
		newClient, err := NewGeminiClient()
		if err != nil {
			return nil, errors.New("Gemini API is not configured in environment")
		}

		return newClient, nil

	default:
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
}

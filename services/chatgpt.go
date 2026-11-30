package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

type suggestionPayload struct {
	Suggestions []string `json:"suggestions"`
}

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

func (c *OpenAIClient) GetSuggestions(ctx context.Context, prompt string) ([]string, error) {
	resp, err := c.client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(prompt)},
		Model: openai.ChatModelGPT5_5,
	})
	if err != nil {
		return nil, err
	}

	var parsed suggestionPayload
	if err := json.Unmarshal([]byte(resp.OutputText()), &parsed); err != nil {
		return nil, fmt.Errorf("parse suggestions: %w", err)
	}

	return parsed.Suggestions, nil
}

func (c *OpenAIClient) GetSuggestionsFromTasks(ctx context.Context, tasks []any) ([]string, error) {
	schema, err := GenerateSchema[suggestionPayload]()
	if err != nil {
		return nil, fmt.Errorf("generate task suggestions schema: %w", err)
	}

	tasksJSON, err := json.Marshal(tasks)
	if err != nil {
		return nil, fmt.Errorf("marshal tasks: %w", err)
	}

	prompt := "Suggest actionable follow-up tasks based on these existing tasks:\n" + string(tasksJSON)

	resp, err := c.client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(prompt)},
		Model: openai.ChatModelGPT5_5,
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigUnionParam{
				OfJSONSchema: &responses.ResponseFormatTextJSONSchemaConfigParam{
					Name:   "task_suggestions",
					Schema: schema,
					Strict: openai.Bool(true),
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("openai responses request: %w", err)
	}

	var payload suggestionPayload
	if err := json.Unmarshal([]byte(resp.OutputText()), &payload); err != nil {
		return nil, fmt.Errorf("unmarshal suggestions: %w", err)
	}

	return payload.Suggestions, nil
}

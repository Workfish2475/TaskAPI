package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

type AnthropicClient struct {
	client anthropic.Client
}

func NewClaudeClient() (*AnthropicClient, error) {
	apiKey := os.Getenv("OPEN_AI_API")
	if apiKey == "" {
		return nil, errors.New("Anthopic API is not configured in environment")
	}

	client := anthropic.NewClient(
		option.WithAPIKey(apiKey),
	)

	return &AnthropicClient{client: client}, nil
}

func (c *AnthropicClient) GetSuggestions(ctx context.Context, prompt string) ([]string, error) {
	msgs, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if err != nil {
		return nil, fmt.Errorf("fetch suggestions from anthropic: %w", err)
	}

	var suggestions []string
	for _, block := range msgs.Content {
		if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
			suggestions = append(suggestions, textBlock.Text)
		}
	}

	return suggestions, nil
}

func (c *AnthropicClient) GetSuggestionsFromTasks(ctx context.Context, tasks []any) ([]string, error) {
	schema, err := GenerateSchema[suggestionPayload]()
	if err != nil {
		return nil, fmt.Errorf("generate task suggestions schema: %w", err)
	}

	tasksJSON, err := json.Marshal(tasks)
	if err != nil {
		return nil, fmt.Errorf("marshal tasks: %w", err)
	}

	prompt := "Suggest actionable follow-up tasks based on these existing tasks:\n" + string(tasksJSON)

	msgs, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
		Model: anthropic.ModelClaudeOpus5_5,
		OutputConfig: anthropic.OutputConfigParam{
			Format: anthropic.JSONOutputFormatParam{
				Schema: schema,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("anthropic messages request: %w", err)
	}

	var combined strings.Builder
	for _, block := range msgs.Content {
		if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
			combined.WriteString(textBlock.Text)
		}
	}

	var payload suggestionPayload
	if err := json.Unmarshal([]byte(combined.String()), &payload); err != nil {
		return nil, fmt.Errorf("unmarshal suggestions: %w", err)
	}

	return payload.Suggestions, nil
}

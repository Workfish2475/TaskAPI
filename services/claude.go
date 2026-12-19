package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"todoAPI/models"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

type AnthropicClient struct {
	client anthropic.Client
}

func NewClaudeClient() (*AnthropicClient, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return nil, errors.New("Anthropic API is not configured in environment")
	}

	client := anthropic.NewClient(
		option.WithAPIKey(apiKey),
	)

	return &AnthropicClient{client: client}, nil
}

// messageText concatenates all text blocks of a message into a single string.
func messageText(msg *anthropic.Message) string {
	var text strings.Builder
	for _, block := range msg.Content {
		if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(textBlock.Text)
		}
	}
	return text.String()
}

func (c *AnthropicClient) GetSuggestions(ctx context.Context, prompt string) (string, error) {
	msg, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if err != nil {
		return "", fmt.Errorf("anthropic messages request: %w", err)
	}

	return messageText(msg), nil
}

func (c *AnthropicClient) GetSuggestionsFromTasks(ctx context.Context, tasks []models.Task) ([]string, error) {
	prompt, schema, err := buildTaskSuggestionsRequest(tasks)
	if err != nil {
		return nil, err
	}

	msg, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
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

	return parseSuggestions(messageText(msg))
}

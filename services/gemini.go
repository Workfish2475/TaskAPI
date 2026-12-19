package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"todoAPI/models"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
)

const geminiModel = "gemini-4-carbon"

type GeminiClient struct {
	client *genai.Client
}

func NewGeminiClient() (*GeminiClient, error) {
	apiKey := os.Getenv("GEMINI_AI_API")
	if apiKey == "" {
		return nil, errors.New("Gemini AI API is not configured in the environment")
	}

	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})

	if err != nil {
		return nil, fmt.Errorf("create gemini client: %w", err)
	}

	return &GeminiClient{client: client}, nil
}

func (c *GeminiClient) generate(ctx context.Context, interaction interactions.CreateModelInteraction) (string, error) {
	res, err := c.client.Interactions.Create(ctx, operations.CreateInteractionRequest{
		Body: operations.NewCreateInteractionRequestBody(interaction),
	})
	if err != nil {
		return "", fmt.Errorf("gemini interactions request: %w", err)
	}
	if res.Interaction == nil || res.Interaction.OutputText == nil {
		return "", errors.New("gemini returned no text output")
	}

	return *res.Interaction.OutputText, nil
}

func (c *GeminiClient) GetSuggestions(ctx context.Context, prompt string) (string, error) {
	return c.generate(ctx, interactions.CreateModelInteraction{
		Model: interactions.Model(geminiModel),
		Input: genai.Ptr(interactions.NewInteractionsInput(prompt)),
	})
}

func (c *GeminiClient) GetSuggestionsFromTasks(ctx context.Context, tasks []models.Task) ([]string, error) {
	prompt, schema, err := buildTaskSuggestionsRequest(tasks)
	if err != nil {
		return nil, err
	}

	mimeType := interactions.TextResponseFormatMimeTypeApplicationJSON
	responseFormat := interactions.NewCreateModelInteractionResponseFormat(
		interactions.NewResponseFormat(interactions.TextResponseFormat{
			MimeType: &mimeType,
			Schema:   schema,
		}),
	)

	text, err := c.generate(ctx, interactions.CreateModelInteraction{
		Model:          interactions.Model(geminiModel),
		Input:          genai.Ptr(interactions.NewInteractionsInput(prompt)),
		ResponseFormat: &responseFormat,
	})
	if err != nil {
		return nil, err
	}

	return parseSuggestions(text)
}

package tests

// import (
// 	"context"
// 	"testing"
// 	"todoAPI/services"
// )
//
// func TestChatGPT(t *testing.T) {
// 	client, err := services.NewOpenAIClient()
// 	if err != nil {
// 		t.Fatalf("failed when initing new chatGPT client: %s", err)
// 	}
//
// 	ctx := context.Background()
//
// 	prompt := ""
// 	suggestions, err := client.GetSuggestions(ctx, prompt)
// 	if err != nil {
// 		t.Fatalf("failed when fetching suggestions from prompt: %s", err)
// 	}
//
// 	if suggestions == "" {
// 		t.Fatal("failed since suggestions call returned nothing")
// 	}
// }

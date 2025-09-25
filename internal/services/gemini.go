package services

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/genai"
)

// GeminiService is an interface for the Gemini service

type GeminiService interface {
	Summarize(text string) (string, error)
}

// geminiService is the implementation of the GeminiService

type geminiService struct {
	client *genai.Client
}

// NewGeminiService creates a new GeminiService

func NewGeminiService() (GeminiService, error) {
	ctx := context.Background()
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY environment variable is required")
	}

	config := &genai.ClientConfig{
		APIKey: apiKey,
	}

	client, err := genai.NewClient(ctx, config)
	if err != nil {
		return nil, err
	}

	return &geminiService{client: client}, nil
}

// Summarize summarizes the given text using the Gemini API

func (s *geminiService) Summarize(text string) (string, error) {
	ctx := context.Background()
	model := "gemini-1.5-flash-latest"

	// Create content for the prompt using the helper function
	contents := genai.Text(fmt.Sprintf("Summarize the following text: %s", text))

	resp, err := s.client.Models.GenerateContent(ctx, model, contents, nil)
	if err != nil {
		return "", err
	}

	return s.sprintResponse(resp), nil
}

func (s *geminiService) sprintResponse(resp *genai.GenerateContentResponse) string {
	var ret string
	for _, cand := range resp.Candidates {
		if cand.Content != nil {
			for _, part := range cand.Content.Parts {
				if part.Text != "" {
					ret += part.Text
				}
			}
		}
	}
	return ret
}

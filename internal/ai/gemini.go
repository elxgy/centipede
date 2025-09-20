package ai

import (
	"context"
	"fmt"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/sirupsen/logrus"
	"google.golang.org/genai"
)

type GeminiClient struct {
	client *genai.Client
	model  string
	config config.AIConfig
}

func CreateGeminiClient(ctx context.Context, aiConfig config.AIConfig) (*GeminiClient, error) {
	if aiConfig.APIKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY not set in config")
	}

	clientConfig := &genai.ClientConfig{
		Backend: genai.BackendGeminiAPI,
		APIKey:  aiConfig.APIKey,
	}

	client, err := genai.NewClient(ctx, clientConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create genai client: %w", err)
	}

	return &GeminiClient{
		client: client,
		model:  aiConfig.Model,
		config: aiConfig,
	}, nil
}

// GenerateContent generates content with optimized thinking mode configuration.
func (c *GeminiClient) GenerateContent(ctx context.Context, prompt string) (string, error) {
	content := genai.Text(prompt)

	config := &genai.GenerateContentConfig{
		Temperature:     &c.config.Temperature,
		MaxOutputTokens: int32(c.config.MaxTokens),
	}

	// Configure thinking mode: 0 = disabled, -1 = dynamic, >0 = specific token count
	logrus.Debugf("Configuring thinking mode with budget: %d", c.config.ThinkingBudget)
	if c.config.ThinkingBudget <= 0 {
		config.ThinkingConfig = &genai.ThinkingConfig{
			IncludeThoughts: false,
			ThinkingBudget:  genai.Ptr(int32(0)),
		}
	} else {
		config.ThinkingConfig = &genai.ThinkingConfig{
			IncludeThoughts: false,
			ThinkingBudget:  genai.Ptr(int32(c.config.ThinkingBudget)),
		}
	}

	resp, err := c.client.Models.GenerateContent(ctx, c.model, content, config)
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no content generated")
	}

	candidate := resp.Candidates[0]
	if candidate.Content == nil || len(candidate.Content.Parts) == 0 {
		return "", fmt.Errorf("no content parts in response")
	}

	textContent := candidate.Content.Parts[0].Text
	if textContent == "" {
		return "", fmt.Errorf("unexpected response format: no text content")
	}

	return textContent, nil
}

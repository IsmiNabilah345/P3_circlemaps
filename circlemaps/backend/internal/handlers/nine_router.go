package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultNineRouterBaseURL = "https://9router.com/v1"

type openAIMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type openAIRequest struct {
	Model          string            `json:"model"`
	Messages       []openAIMessage   `json:"messages"`
	Temperature    *float64          `json:"temperature,omitempty"`
	ResponseFormat map[string]string `json:"response_format,omitempty"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func sendNineRouterRequest(ctx context.Context, apiKey string, source geminiGenerateRequest, jsonOnly bool) (string, error) {
	model := strings.TrimSpace(os.Getenv("NINEROUTER_MODEL"))
	if model == "" {
		return "", fmt.Errorf("NINEROUTER_MODEL is not configured")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("NINEROUTER_BASE_URL")), "/")
	if baseURL == "" {
		baseURL = defaultNineRouterBaseURL
	}
	if !strings.HasSuffix(baseURL, "/v1") {
		baseURL += "/v1"
	}
	endpoint := baseURL + "/chat/completions"

	messages := make([]openAIMessage, 0, len(source.Contents)+1)
	var system strings.Builder
	for _, part := range source.SystemInstruction.Parts {
		system.WriteString(part.Text)
	}
	if system.Len() > 0 {
		messages = append(messages, openAIMessage{Role: "system", Content: system.String()})
	}
	for _, content := range source.Contents {
		role := content.Role
		if role == "model" {
			role = "assistant"
		}
		parts := make([]map[string]any, 0, len(content.Parts))
		for _, part := range content.Parts {
			if part.Text != "" {
				parts = append(parts, map[string]any{"type": "text", "text": part.Text})
			}
			if part.InlineData != nil {
				parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]string{"url": "data:" + part.InlineData.MIMEType + ";base64," + part.InlineData.Data}})
			}
		}
		var messageContent any
		if len(parts) == 1 && parts[0]["type"] == "text" {
			messageContent = parts[0]["text"]
		} else {
			messageContent = parts
		}
		messages = append(messages, openAIMessage{Role: role, Content: messageContent})
	}
	requestBody := openAIRequest{Model: model, Messages: messages}
	if source.GenerationConfig != nil {
		requestBody.Temperature = &source.GenerationConfig.Temperature
	}
	if jsonOnly {
		requestBody.ResponseFormat = map[string]string{"type": "json_object"}
	}
	body, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("could not encode 9Router request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	response, err := (&http.Client{Timeout: 45 * time.Second}).Do(request)
	if err != nil {
		return "", fmt.Errorf("9Router transport error: %s", strings.ReplaceAll(err.Error(), apiKey, "[redacted]"))
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, (2<<20)+1))
	if err != nil {
		return "", fmt.Errorf("could not read 9Router response: %w", err)
	}
	if len(data) > 2<<20 {
		return "", fmt.Errorf("9Router response exceeded the 2 MB limit")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("9Router API returned HTTP %d: %s", response.StatusCode, strings.ReplaceAll(strings.TrimSpace(string(data)), apiKey, "[redacted]"))
	}
	var result openAIResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("could not decode 9Router response: %w", err)
	}
	if len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("9Router returned an empty response")
	}
	return result.Choices[0].Message.Content, nil
}

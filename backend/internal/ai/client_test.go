package ai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"whiz/backend/internal/messages"
)

func TestNewGeminiClientReturnsNilWithoutAPIKey(t *testing.T) {
	if client := NewGeminiClient("", "https://example.test", "gemini-test", "gemini-embedding-2", 768); client != nil {
		t.Fatal("expected nil client without API key")
	}
}

func TestGeminiClientSummarize(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models/gemini-test:generateContent" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("x-goog-api-key") != "test-key" {
			t.Fatalf("missing Gemini API key header")
		}

		var req geminiRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.GenerationConfig.ResponseMimeType != "application/json" {
			t.Fatalf("unexpected response mime type: %s", req.GenerationConfig.ResponseMimeType)
		}
		if len(req.Contents) != 1 || len(req.Contents[0].Parts) != 1 {
			t.Fatalf("unexpected content shape: %#v", req.Contents)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"candidates": [
				{
					"content": {
						"parts": [
							{"text": "{\"body\":\"Rahul asked about the Wednesday meeting.\"}"}
						]
					}
				}
			]
		}`))
	}))
	defer server.Close()

	client := &GeminiClient{
		apiKey:              "test-key",
		baseURL:             server.URL,
		model:               "gemini-test",
		embeddingModel:      "gemini-embedding-2",
		embeddingDimensions: 768,
		httpClient:          server.Client(),
	}

	summary, err := client.Summarize(t.Context(), []messages.Message{
		{
			ID:        "message-1",
			ChannelID: "channel-1",
			UserName:  "Rahul",
			Body:      "Should I schedule a full team meeting this Wednesday?",
			CreatedAt: time.Now(),
		},
	})
	if err != nil {
		t.Fatalf("Summarize returned error: %v", err)
	}
	if summary.Body != "Rahul asked about the Wednesday meeting." {
		t.Fatalf("unexpected summary body: %s", summary.Body)
	}
}

func TestGeminiClientEmbedDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models/gemini-embedding-2:embedContent" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("x-goog-api-key") != "test-key" {
			t.Fatalf("missing Gemini API key header")
		}

		var req geminiEmbeddingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.Model != "models/gemini-embedding-2" {
			t.Fatalf("unexpected model: %s", req.Model)
		}
		if req.TaskType != "" {
			t.Fatalf("embedding-2 request should not send taskType, got %s", req.TaskType)
		}
		if req.OutputDimensionality != 768 {
			t.Fatalf("unexpected output dimensionality: %d", req.OutputDimensionality)
		}
		if len(req.Content.Parts) != 1 || req.Content.Parts[0].Text == "" {
			t.Fatalf("unexpected embedding content: %#v", req.Content.Parts)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"embedding": {
				"values": [3, 4]
			}
		}`))
	}))
	defer server.Close()

	client := &GeminiClient{
		apiKey:              "test-key",
		baseURL:             server.URL,
		model:               "gemini-test",
		embeddingModel:      "gemini-embedding-2",
		embeddingDimensions: 768,
		httpClient:          server.Client(),
	}

	result, err := client.EmbedDocument(t.Context(), messages.Message{
		ID:        "message-1",
		ChannelID: "channel-1",
		UserName:  "Mohit",
		Body:      "I am going on vacation from Monday to Friday.",
		CreatedAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("EmbedDocument returned error: %v", err)
	}
	if result.Model != "gemini-embedding-2" {
		t.Fatalf("unexpected result model: %s", result.Model)
	}
	if result.Dimensions != 2 || len(result.Values) != 2 {
		t.Fatalf("unexpected dimensions: %d / %d", result.Dimensions, len(result.Values))
	}
	if result.Values[0] != 0.6 || result.Values[1] != 0.8 {
		t.Fatalf("expected normalized embedding [0.6 0.8], got %#v", result.Values)
	}
}

package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"whiz/backend/internal/messages"
)

type GeminiClient struct {
	apiKey              string
	baseURL             string
	model               string
	embeddingModel      string
	embeddingDimensions int
	httpClient          *http.Client
}

func NewGeminiClient(apiKey, baseURL, model, embeddingModel string, embeddingDimensions int) Client {
	if strings.TrimSpace(apiKey) == "" {
		return nil
	}
	return &GeminiClient{
		apiKey:              strings.TrimSpace(apiKey),
		baseURL:             strings.TrimRight(baseURL, "/"),
		model:               normalizeModelName(model),
		embeddingModel:      normalizeModelName(embeddingModel),
		embeddingDimensions: embeddingDimensions,
		httpClient: &http.Client{
			Timeout: 25 * time.Second,
		},
	}
}

func (c *GeminiClient) Suggest(ctx context.Context, trigger messages.Message, candidates []messages.Message) (SuggestionDecision, error) {
	input := map[string]any{
		"trigger":    compactMessage(trigger),
		"candidates": compactMessages(candidates),
	}
	inputJSON, _ := json.Marshal(input)

	content, err := c.generateJSON(ctx, suggestionSystemPrompt, string(inputJSON))
	if err != nil {
		return SuggestionDecision{}, err
	}

	var decision SuggestionDecision
	if err := json.Unmarshal([]byte(content), &decision); err != nil {
		return SuggestionDecision{}, fmt.Errorf("failed to parse Gemini suggestion decision: %w", err)
	}
	return decision, nil
}

func (c *GeminiClient) EmbedDocument(ctx context.Context, message messages.Message) (EmbeddingResult, error) {
	text := strings.TrimSpace(message.Body)
	if usesEmbedding2(c.embeddingModel) {
		title := "channel " + message.ChannelID
		text = fmt.Sprintf("title: %s | text: %s: %s", title, message.UserName, message.Body)
	}
	return c.embed(ctx, text, "RETRIEVAL_DOCUMENT")
}

func (c *GeminiClient) EmbedQuery(ctx context.Context, message messages.Message) (EmbeddingResult, error) {
	text := strings.TrimSpace(message.Body)
	if usesEmbedding2(c.embeddingModel) {
		text = "task: question answering | query: " + text
	}
	return c.embed(ctx, text, "QUESTION_ANSWERING")
}

func (c *GeminiClient) Summarize(ctx context.Context, unread []messages.Message) (SummaryDecision, error) {
	inputJSON, _ := json.Marshal(compactMessages(unread))
	content, err := c.generateJSON(ctx, summarySystemPrompt, string(inputJSON))
	if err != nil {
		return SummaryDecision{}, err
	}

	var decision SummaryDecision
	if err := json.Unmarshal([]byte(content), &decision); err != nil {
		return SummaryDecision{}, fmt.Errorf("failed to parse Gemini summary decision: %w", err)
	}
	return decision, nil
}

type geminiRequest struct {
	SystemInstruction geminiContent    `json:"systemInstruction"`
	Contents          []geminiContent  `json:"contents"`
	GenerationConfig  geminiGeneration `json:"generationConfig"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGeneration struct {
	Temperature      float64 `json:"temperature"`
	ResponseMimeType string  `json:"responseMimeType"`
}

type geminiEmbeddingRequest struct {
	Model                string        `json:"model,omitempty"`
	Content              geminiContent `json:"content"`
	TaskType             string        `json:"taskType,omitempty"`
	OutputDimensionality int           `json:"output_dimensionality,omitempty"`
}

type geminiEmbeddingResponse struct {
	Embedding  *geminiEmbedding  `json:"embedding,omitempty"`
	Embeddings []geminiEmbedding `json:"embeddings,omitempty"`
}

type geminiEmbedding struct {
	Values []float64 `json:"values"`
}

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback,omitempty"`
}

func (c *GeminiClient) embed(ctx context.Context, text, taskType string) (EmbeddingResult, error) {
	if strings.TrimSpace(text) == "" {
		return EmbeddingResult{}, fmt.Errorf("cannot embed empty text")
	}

	requestBody := geminiEmbeddingRequest{
		Model: modelResourceName(c.embeddingModel),
		Content: geminiContent{
			Parts: []geminiPart{{Text: text}},
		},
		OutputDimensionality: c.embeddingDimensions,
	}
	if !usesEmbedding2(c.embeddingModel) {
		requestBody.TaskType = taskType
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return EmbeddingResult{}, err
	}

	url := fmt.Sprintf("%s/models/%s:embedContent", c.baseURL, c.embeddingModel)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return EmbeddingResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return EmbeddingResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return EmbeddingResult{}, fmt.Errorf("Gemini embedding API returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(errorBody)))
	}

	var decoded geminiEmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return EmbeddingResult{}, err
	}

	values := []float64{}
	if decoded.Embedding != nil {
		values = decoded.Embedding.Values
	} else if len(decoded.Embeddings) > 0 {
		values = decoded.Embeddings[0].Values
	}
	values = normalizeEmbedding(values)
	if len(values) == 0 {
		return EmbeddingResult{}, fmt.Errorf("Gemini returned empty embedding")
	}

	return EmbeddingResult{
		Model:      c.embeddingModel,
		Values:     values,
		Dimensions: len(values),
	}, nil
}

func (c *GeminiClient) generateJSON(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	body, err := json.Marshal(geminiRequest{
		SystemInstruction: geminiContent{
			Parts: []geminiPart{{Text: systemPrompt}},
		},
		Contents: []geminiContent{
			{
				Role:  "user",
				Parts: []geminiPart{{Text: userPrompt}},
			},
		},
		GenerationConfig: geminiGeneration{
			Temperature:      0.1,
			ResponseMimeType: "application/json",
		},
	})
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/models/%s:generateContent", c.baseURL, c.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return "", fmt.Errorf("Gemini API returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(errorBody)))
	}

	var decoded geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", err
	}
	if decoded.PromptFeedback != nil && decoded.PromptFeedback.BlockReason != "" {
		return "", fmt.Errorf("Gemini blocked prompt: %s", decoded.PromptFeedback.BlockReason)
	}
	if len(decoded.Candidates) == 0 || len(decoded.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("Gemini returned no content")
	}

	text := strings.TrimSpace(decoded.Candidates[0].Content.Parts[0].Text)
	if text == "" {
		return "", fmt.Errorf("Gemini returned empty content")
	}
	return text, nil
}

func normalizeModelName(model string) string {
	model = strings.TrimSpace(model)
	if model == "" {
		return ""
	}
	return strings.TrimPrefix(model, "models/")
}

func modelResourceName(model string) string {
	model = normalizeModelName(model)
	if model == "" {
		return ""
	}
	return "models/" + model
}

func usesEmbedding2(model string) bool {
	return strings.Contains(normalizeModelName(model), "embedding-2")
}

func normalizeEmbedding(values []float64) []float64 {
	if len(values) == 0 {
		return values
	}
	magnitude := 0.0
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil
		}
		magnitude += value * value
	}
	if magnitude == 0 {
		return values
	}
	scale := math.Sqrt(magnitude)
	normalized := make([]float64, len(values))
	for i, value := range values {
		normalized[i] = value / scale
	}
	return normalized
}

func compactMessages(input []messages.Message) []map[string]any {
	result := make([]map[string]any, 0, len(input))
	for _, msg := range input {
		result = append(result, compactMessage(msg))
	}
	return result
}

func compactMessage(msg messages.Message) map[string]any {
	return map[string]any{
		"id":         msg.ID,
		"channel_id": msg.ChannelID,
		"user_name":  msg.UserName,
		"body":       msg.Body,
		"created_at": msg.CreatedAt.Format(time.RFC3339),
	}
}

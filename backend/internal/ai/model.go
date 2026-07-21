package ai

type SuggestionDecision struct {
	ShouldSuggest   bool    `json:"should_suggest"`
	Body            string  `json:"body"`
	Confidence      float64 `json:"confidence"`
	SourceMessageID string  `json:"source_message_id"`
}

type SummaryDecision struct {
	Body string `json:"body"`
}

type EmbeddingResult struct {
	Model      string
	Values     []float64
	Dimensions int
}

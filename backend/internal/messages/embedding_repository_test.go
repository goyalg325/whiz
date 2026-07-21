package messages

import (
	"math"
	"testing"
)

func TestCosineSimilarityRanksRelatedVectors(t *testing.T) {
	query := []float64{1, 0}
	related := []float64{0.9, 0.1}
	unrelated := []float64{0, 1}

	if cosineSimilarity(query, related) <= cosineSimilarity(query, unrelated) {
		t.Fatal("expected related vector to score higher than unrelated vector")
	}
}

func TestVectorLiteralRejectsInvalidValues(t *testing.T) {
	if _, err := vectorLiteral([]float64{1, 2}); err != nil {
		t.Fatalf("expected valid vector literal, got error: %v", err)
	}
	if _, err := vectorLiteral([]float64{math.NaN()}); err == nil {
		t.Fatal("expected NaN vector literal to fail")
	}
}

package ai

import (
	"testing"
	"time"

	"whiz/backend/internal/messages"
)

func TestLooksContextSensitiveForSchedulingMessage(t *testing.T) {
	if !looksContextSensitive("Should I schedule a full team meeting this Wednesday?") {
		t.Fatal("expected scheduling question to be context sensitive")
	}
}

func TestCandidateSetKeepsSemanticStatusEvidenceForLLM(t *testing.T) {
	trigger := messages.Message{
		ID:        "trigger",
		ChannelID: "team",
		UserName:  "Rahul",
		Body:      "Should I schedule a full team meeting this Wednesday?",
		CreatedAt: time.Now(),
	}
	candidates := []messages.Message{
		{
			ID:        "source",
			ChannelID: "team",
			UserName:  "Mohit",
			Body:      "I am going on vacation from Monday to Friday.",
			CreatedAt: time.Now().Add(-time.Hour),
		},
	}

	ranked := buildCandidateSet(trigger, candidates, candidates, 3)
	if len(ranked) != 1 {
		t.Fatalf("expected one ranked candidate, got %d", len(ranked))
	}
	if ranked[0].ID != "source" {
		t.Fatalf("expected status evidence to be kept for Gemini, got %s", ranked[0].ID)
	}
}

func TestLooksContextSensitiveIgnoresUnrelatedMessage(t *testing.T) {
	if looksContextSensitive("Lunch was good today") {
		t.Fatal("did not expect unrelated statement to request AI context")
	}
}

func TestEvidenceCandidatesRemoveRepeatedQuestions(t *testing.T) {
	trigger := messages.Message{
		ID:        "trigger",
		ChannelID: "engineering",
		UserName:  "Sumit",
		Body:      "Can I verify the Razorpay webhook by checking a token in the URL?",
		CreatedAt: time.Now(),
	}
	candidates := []messages.Message{
		{
			ID:        "same-question",
			ChannelID: "engineering",
			UserName:  "Mohit",
			Body:      "Can I verify the Razorpay webhook by checking a token in the URL?",
			CreatedAt: time.Now().Add(-time.Minute),
		},
		{
			ID:        "answer",
			ChannelID: "payments",
			UserName:  "Mohit",
			Body:      "For Razorpay webhooks, validate the X-Razorpay-Signature header using WEBHOOK_SECRET. Do not accept callback authenticity from query params or request body fields.",
			CreatedAt: time.Now().Add(-time.Hour),
		},
	}

	filtered := selectEvidenceCandidates(trigger, candidates, 5)
	if len(filtered) != 1 {
		t.Fatalf("expected one evidence candidate, got %d", len(filtered))
	}
	if filtered[0].ID != "answer" {
		t.Fatalf("expected webhook answer to remain, got %s", filtered[0].ID)
	}
}

func TestEvidenceCandidatesDoNotSurfaceRepeatedQuestion(t *testing.T) {
	trigger := messages.Message{
		ID:        "trigger",
		ChannelID: "engineering",
		UserName:  "Sumit",
		Body:      "Can I verify the Razorpay webhook by checking a token in the URL?",
		CreatedAt: time.Now(),
	}
	candidates := []messages.Message{
		{
			ID:        "same-question",
			ChannelID: "engineering",
			UserName:  "Mohit",
			Body:      "Can I verify the Razorpay webhook by checking a token in the URL?",
			CreatedAt: time.Now().Add(-time.Minute),
		},
	}

	filtered := selectEvidenceCandidates(trigger, candidates, 5)
	if len(filtered) != 0 {
		t.Fatalf("did not expect repeated prior question to be selected, got %d", len(filtered))
	}
}

func TestEvidenceCandidatesKeepStrongGenericEvidence(t *testing.T) {
	trigger := messages.Message{
		ID:        "trigger",
		ChannelID: "demo",
		UserName:  "Sumit",
		Body:      "Can I use the production credentials for the demo run?",
		CreatedAt: time.Now(),
	}
	candidates := []messages.Message{
		{
			ID:        "answer",
			ChannelID: "demo",
			UserName:  "Mohit",
			Body:      "Final decision: use test credentials only for every demo run. Do not use production credentials.",
			CreatedAt: time.Now().Add(-time.Hour),
		},
	}

	filtered := selectEvidenceCandidates(trigger, candidates, 5)
	if len(filtered) != 1 {
		t.Fatalf("expected strong evidence to be selected, got %d", len(filtered))
	}
	if filtered[0].ID != "answer" {
		t.Fatalf("expected answer source, got %s", filtered[0].ID)
	}
}

func TestEvidenceRankingPrefersReleasePolicyOverLeaveContext(t *testing.T) {
	trigger := messages.Message{
		ID:        "trigger",
		ChannelID: "release-room",
		UserName:  "Sumit",
		Body:      "Can we push the production release this Friday evening if the demo bug is fixed?",
		CreatedAt: time.Now(),
	}
	candidates := []messages.Message{
		{
			ID:        "leave",
			ChannelID: "engineering",
			UserName:  "Mohit",
			Body:      "I will be offline next Monday and Tuesday for personal leave. Architecture review meetings should be moved to Wednesday or later.",
			CreatedAt: time.Now().Add(-time.Hour),
		},
		{
			ID:        "release-policy",
			ChannelID: "release-room",
			UserName:  "Mohit",
			Body:      "New release rule: no production deployments after 4 PM on Friday. If something is urgent, create a rollback plan and wait for Monday morning approval.",
			CreatedAt: time.Now().Add(-2 * time.Hour),
		},
	}

	selected := selectEvidenceCandidates(trigger, candidates, 5)
	if len(selected) == 0 {
		t.Fatal("expected evidence candidates")
	}
	if selected[0].ID != "release-policy" {
		t.Fatalf("expected release policy first, got %s", selected[0].ID)
	}
}

func TestCandidateSetPrefersAnswerOverSemanticallySimilarQuestion(t *testing.T) {
	trigger := messages.Message{
		ID:        "trigger",
		ChannelID: "engineering",
		UserName:  "Sumit",
		Body:      "Should I run the migration before launching the demo?",
		CreatedAt: time.Now(),
	}
	semantic := []messages.Message{
		{
			ID:        "same-question",
			ChannelID: "engineering",
			UserName:  "Rahul",
			Body:      "Should I run the migration before launching the demo?",
			CreatedAt: time.Now().Add(-time.Minute),
		},
		{
			ID:        "answer",
			ChannelID: "engineering",
			UserName:  "Mohit",
			Body:      "Final decision: run the database migration first, then launch the demo after the migration completes.",
			CreatedAt: time.Now().Add(-2 * time.Minute),
		},
	}

	selected := buildCandidateSet(trigger, semantic, semantic, 5)
	if len(selected) == 0 {
		t.Fatal("expected answer evidence")
	}
	if selected[0].ID != "answer" {
		t.Fatalf("expected answer to outrank repeated question, got %s", selected[0].ID)
	}
}

func TestCandidateSetPrefersLatestExplicitCorrection(t *testing.T) {
	trigger := messages.Message{
		ID:        "trigger",
		ChannelID: "payments",
		UserName:  "Sumit",
		Body:      "Can I use live keys for the payment demo?",
		CreatedAt: time.Now(),
	}
	candidates := []messages.Message{
		{
			ID:        "old-plan",
			ChannelID: "payments",
			UserName:  "Mohit",
			Body:      "Earlier plan: we might use live keys for the demo.",
			CreatedAt: time.Now().Add(-2 * time.Hour),
		},
		{
			ID:        "final-decision",
			ChannelID: "payments",
			UserName:  "Mohit",
			Body:      "Correction: the live-key plan is cancelled. Final decision: use test mode only for every demo run.",
			CreatedAt: time.Now().Add(-time.Hour),
		},
	}

	selected := buildCandidateSet(trigger, candidates, candidates, 5)
	if len(selected) == 0 {
		t.Fatal("expected selected evidence")
	}
	if selected[0].ID != "final-decision" {
		t.Fatalf("expected latest explicit correction first, got %s", selected[0].ID)
	}
}

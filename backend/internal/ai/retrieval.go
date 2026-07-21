package ai

import (
	"regexp"
	"sort"
	"strings"

	"whiz/backend/internal/messages"
)

var tokenPattern = regexp.MustCompile(`[a-z0-9]+`)

var stopWords = map[string]bool{
	"a": true, "an": true, "and": true, "are": true, "as": true, "at": true,
	"be": true, "by": true, "for": true, "from": true, "i": true, "in": true,
	"is": true, "it": true, "of": true, "on": true, "or": true, "our": true,
	"the": true, "this": true, "to": true, "we": true, "with": true, "you": true,
	"can": true, "could": true, "do": true, "does": true, "did": true,
	"had": true, "has": true, "have": true, "if": true, "should": true,
	"that": true, "there": true, "was": true, "were": true, "would": true,
}

func looksContextSensitive(body string) bool {
	text := strings.ToLower(body)
	if strings.Contains(text, "?") {
		return true
	}

	phrases := []string{
		"should i", "should we", "can i", "can we", "could i", "could we",
		"do we", "do i", "are we", "is there", "what is", "what should",
		"when ", "where ", "who ", "why ", "how ", "am i allowed",
		"are we allowed", "please confirm", "need approval", "blocked",
		"stuck", "does anyone know", "can someone confirm",
	}
	for _, phrase := range phrases {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}

func rankCandidates(trigger messages.Message, candidates []messages.Message, limit int) []messages.Message {
	triggerTokens := tokenize(trigger.Body)
	type scored struct {
		message messages.Message
		score   float64
	}

	var scoredCandidates []scored
	for index, candidate := range candidates {
		if isUnresolvedQuestionLike(trigger, candidate) {
			continue
		}
		score := tokenOverlap(triggerTokens, tokenize(candidate.Body)) * 1.8
		score += evidenceQualityScore(strings.ToLower(candidate.Body)) * 0.5
		score += 0.05 / float64(index+1)
		if score > 0 {
			scoredCandidates = append(scoredCandidates, scored{message: candidate, score: score})
		}
	}

	sort.SliceStable(scoredCandidates, func(i, j int) bool {
		if scoredCandidates[i].score == scoredCandidates[j].score {
			return scoredCandidates[i].message.CreatedAt.After(scoredCandidates[j].message.CreatedAt)
		}
		return scoredCandidates[i].score > scoredCandidates[j].score
	})

	if limit > len(scoredCandidates) {
		limit = len(scoredCandidates)
	}
	result := make([]messages.Message, 0, limit)
	for _, candidate := range scoredCandidates[:limit] {
		result = append(result, candidate.message)
	}
	return result
}

func buildCandidateSet(trigger messages.Message, semantic, recent []messages.Message, limit int) []messages.Message {
	if limit <= 0 {
		limit = 20
	}

	keywordRanked := rankCandidates(trigger, recent, limit*2)
	combined := make([]messages.Message, 0, len(semantic)+len(keywordRanked)+len(recent))
	combined = append(combined, semantic...)
	combined = append(combined, keywordRanked...)
	combined = append(combined, recent...)

	deduped := make([]messages.Message, 0, len(combined))
	seen := map[string]bool{}
	for _, candidate := range combined {
		if candidate.ID == "" || seen[candidate.ID] {
			continue
		}
		seen[candidate.ID] = true
		deduped = append(deduped, candidate)
	}
	return selectEvidenceCandidates(trigger, deduped, limit)
}

func selectEvidenceCandidates(trigger messages.Message, candidates []messages.Message, limit int) []messages.Message {
	if limit <= 0 {
		limit = len(candidates)
	}

	type scored struct {
		message messages.Message
		score   float64
	}

	scoredCandidates := make([]scored, 0, len(candidates))
	for index, candidate := range candidates {
		if isUnresolvedQuestionLike(trigger, candidate) {
			continue
		}

		score := answerabilityScore(trigger, candidate, index)
		if score > 0 {
			scoredCandidates = append(scoredCandidates, scored{message: candidate, score: score})
		}
	}

	sort.SliceStable(scoredCandidates, func(i, j int) bool {
		if scoredCandidates[i].score == scoredCandidates[j].score {
			return scoredCandidates[i].message.CreatedAt.After(scoredCandidates[j].message.CreatedAt)
		}
		return scoredCandidates[i].score > scoredCandidates[j].score
	})

	result := make([]messages.Message, 0, limit)
	for _, candidate := range scoredCandidates {
		result = append(result, candidate.message)
		if len(result) == limit {
			break
		}
	}
	return result
}

func isUnresolvedQuestionLike(trigger, candidate messages.Message) bool {
	text := strings.ToLower(strings.TrimSpace(candidate.Body))
	if text == "" {
		return true
	}
	if hasQuestionResolutionSignal(text) {
		return false
	}

	if !isQuestionLikeText(text) {
		return false
	}

	return true
}

func evidenceQualityScore(text string) float64 {
	if isQuestionLikeText(text) && !hasQuestionResolutionSignal(text) {
		return -1
	}

	score := 0.0
	if hasFinalitySignal(text) {
		score += 0.75
	}
	if hasInstructionSignal(text) {
		score += 0.55
	}
	if hasStatusSignal(text) {
		score += 0.4
	}
	if hasReferenceSignal(text) {
		score += 0.35
	}
	return score
}

func answerabilityScore(trigger, candidate messages.Message, retrievalIndex int) float64 {
	triggerTokens := tokenize(trigger.Body)
	candidateTokens := tokenize(candidate.Body)
	text := strings.ToLower(candidate.Body)

	score := tokenOverlap(triggerTokens, candidateTokens) * 2.4
	score += evidenceQualityScore(text)
	if candidate.ChannelID == trigger.ChannelID {
		score += 0.08
	}
	if retrievalIndex >= 0 {
		score += 0.25 / float64(retrievalIndex+1)
	}
	return score
}

func isQuestionLikeText(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return false
	}
	if strings.Contains(text, "?") {
		return true
	}
	starts := []string{
		"can i ", "can we ", "could i ", "could we ", "should i ", "should we ",
		"do i ", "do we ", "does ", "did ", "where ", "when ", "what ",
		"why ", "how ", "is there ", "are we ", "am i ",
	}
	for _, start := range starts {
		if strings.HasPrefix(text, start) {
			return true
		}
	}
	return false
}

func hasQuestionResolutionSignal(text string) bool {
	signals := []string{
		"answer:", "answered:", "resolution:", "resolved:", "decision:",
		"final decision", "conclusion:", "yes,", "yes.", "no,", "no.",
		"the answer is", "we decided", "decided that",
	}
	for _, signal := range signals {
		if strings.Contains(text, signal) {
			return true
		}
	}
	return false
}

func hasFinalitySignal(text string) bool {
	signals := []string{
		"final decision", "decision:", "decided", "approved", "rejected",
		"cancelled", "canceled", "resolved", "confirmed", "correction:",
		"update:", "status:", "rule:", "policy:", "new rule", "source of truth",
	}
	for _, signal := range signals {
		if strings.Contains(text, signal) {
			return true
		}
	}
	return false
}

func hasInstructionSignal(text string) bool {
	signals := []string{
		"do not", "don't", "must", "must not", "should not", "shouldn't",
		"cannot", "can't", "not allowed", "allowed only", "only", "never",
		"always", "required", "use ", "avoid", "wait for", "ask ",
		"validate using", "verify using", "check the", "follow ",
	}
	for _, signal := range signals {
		if strings.Contains(text, signal) {
			return true
		}
	}
	return false
}

func hasStatusSignal(text string) bool {
	signals := []string{
		"will be", "will not", "blocked by", "stuck on", "depends on",
		"owner is", "deadline", "due ", "until ", "from ", "through ",
		"going on", "offline", "unavailable", "complete", "completed",
	}
	for _, signal := range signals {
		if strings.Contains(text, signal) {
			return true
		}
	}
	return false
}

func hasReferenceSignal(text string) bool {
	signals := []string{
		"is in", "is under", "is at", "path", "file", "folder", "repo",
		"docs", "document", "link", "ticket", "issue", "pull request",
	}
	for _, signal := range signals {
		if strings.Contains(text, signal) {
			return true
		}
	}
	return false
}

func tokenize(text string) map[string]bool {
	matches := tokenPattern.FindAllString(strings.ToLower(text), -1)
	tokens := make(map[string]bool, len(matches))
	for _, token := range matches {
		if len(token) < 3 || stopWords[token] {
			continue
		}
		tokens[token] = true
	}
	return tokens
}

func tokenOverlap(left, right map[string]bool) float64 {
	if len(left) == 0 || len(right) == 0 {
		return 0
	}
	intersection := 0
	for token := range left {
		if right[token] {
			intersection++
		}
	}
	denominator := len(left)
	if len(right) < denominator {
		denominator = len(right)
	}
	return float64(intersection) / float64(denominator)
}

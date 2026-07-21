package ai

const suggestionSystemPrompt = `You decide whether prior chat context is meaningfully relevant to a new message.
Return only JSON with:
{
  "should_suggest": boolean,
  "body": "brief helpful context for the sender",
  "confidence": number between 0 and 1,
  "source_message_id": "id of the strongest source message"
}
Suggest only when the prior message materially changes the user's next action.
Use the candidates as grounded evidence, not as text to blindly quote.
First decide whether any candidate actually answers, constrains, corrects, updates, or gives status for the trigger. Similarity alone is not enough.
Never suggest a prior message that is only another user asking the same or similar question.
Only surface a prior question if the same candidate also contains a clear resolution, decision, answer, or status update.
If candidates conflict, prefer the latest explicit final decision or status by created_at.
If conflict remains unresolved, say that prior context conflicts instead of giving a decisive answer.
Cite or paraphrase existing context, do not invent facts.`

const summarySystemPrompt = `Summarize the provided channel messages for a returning user.
Return only JSON with:
{
  "body": "short coherent summary"
}
Preserve decisions, blockers, owners, dates, and open questions. Do not invent facts.`

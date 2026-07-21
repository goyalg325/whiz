import { MessageInput } from "./MessageInput";

export function ThreadPanel({
  message,
  replies,
  suggestionsByMessage,
  contextStatusByMessage,
  onClose,
  onSendReply,
  onFetchSuggestions,
  loading
}) {
  if (!message) return null;

  return (
    <aside className="flex h-full min-h-0 flex-col border-l border-line bg-panel">
      <div className="flex items-center justify-between border-b border-line p-4">
        <div>
          <div className="text-sm font-semibold text-ink">Thread</div>
          <div className="mt-1 text-xs text-ink/50">{message.user_name}</div>
        </div>
        <button
          type="button"
          onClick={onClose}
          className="h-9 rounded-md border border-line bg-white px-3 text-sm font-semibold text-ink/70 hover:border-moss"
        >
          Close
        </button>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto p-4 scrollbar-thin">
        <div className="rounded-md border border-line bg-cloud p-3">
          <div className="text-sm font-semibold">{message.user_name}</div>
          <p className="mt-1 whitespace-pre-wrap break-words text-sm leading-6">{message.body}</p>
          <ContextBlock
            message={message}
            suggestions={suggestionsByMessage?.[message.id] || []}
            status={contextStatusByMessage?.[message.id]}
            onFetchSuggestions={onFetchSuggestions}
          />
        </div>

        <div className="mt-4 space-y-3">
          {loading && <div className="text-sm text-ink/50">Loading...</div>}
          {replies.map((reply) => (
            <div key={reply.id} className="rounded-md border border-line bg-white p-3">
              <div className="text-sm font-semibold">{reply.user_name}</div>
              <p className="mt-1 whitespace-pre-wrap break-words text-sm leading-6 text-ink/90">
                {reply.body}
              </p>
              <ContextBlock
                message={reply}
                suggestions={suggestionsByMessage?.[reply.id] || []}
                status={contextStatusByMessage?.[reply.id]}
                onFetchSuggestions={onFetchSuggestions}
              />
            </div>
          ))}
        </div>
      </div>

      <div className="border-t border-line p-3">
        <MessageInput compact onSend={onSendReply} disabled={loading} />
      </div>
    </aside>
  );
}

function ContextBlock({ message, suggestions, status, onFetchSuggestions }) {
  const uniqueSuggestions = dedupeSuggestions(suggestions);

  return (
    <div className="mt-3">
      {uniqueSuggestions.length > 0 && (
        <div className="mb-2 space-y-2">
          {uniqueSuggestions.map((suggestion) => (
            <div
              key={suggestion.id}
              className="rounded-md border border-amberline/40 bg-amberline/10 px-3 py-2 text-sm text-ink"
            >
              {suggestion.body}
            </div>
          ))}
        </div>
      )}

      {status === "checking" && (
        <div className="mb-2 rounded-md border border-line bg-cloud px-3 py-2 text-sm text-ink/70">
          Checking channel history for useful context...
        </div>
      )}

      {status === "none" && uniqueSuggestions.length === 0 && (
        <div className="mb-2 rounded-md border border-line bg-cloud px-3 py-2 text-sm text-ink/60">
          No useful prior context found for this message.
        </div>
      )}

      <button
        type="button"
        onClick={() => onFetchSuggestions?.(message)}
        disabled={status === "checking"}
        className="h-8 rounded border border-line bg-white px-3 text-xs font-semibold text-ink/70 hover:border-moss disabled:opacity-50"
      >
        {status === "checking" ? "Checking" : "Context"}
      </button>
    </div>
  );
}

function dedupeSuggestions(suggestions) {
  const seen = new Set();
  return suggestions.filter((suggestion) => {
    const key = suggestion.source_message_id
      ? `source:${suggestion.source_message_id}`
      : `body:${normalizeText(suggestion.body)}`;
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

function normalizeText(value) {
  return String(value || "")
    .trim()
    .replace(/\s+/g, " ")
    .toLowerCase();
}

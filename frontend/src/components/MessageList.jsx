export function MessageList({
  messages,
  suggestionsByMessage,
  contextStatusByMessage,
  onOpenThread,
  onFetchSuggestions
}) {
  if (!messages.length) {
    return (
      <div className="flex h-full items-center justify-center text-sm text-ink/50">
        No messages yet.
      </div>
    );
  }

  return (
    <div className="space-y-3 p-4">
      {messages.map((message) => {
        const suggestions = uniqueSuggestions(suggestionsByMessage[message.id] || []);
        const contextStatus = contextStatusByMessage[message.id];
        return (
          <article key={message.id} className="rounded-md border border-line bg-panel p-3">
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <span className="font-semibold text-ink">{message.user_name}</span>
                  <span className="text-xs text-ink/50">{formatTime(message.created_at)}</span>
                </div>
                <p className="mt-1 whitespace-pre-wrap break-words text-sm leading-6 text-ink/90">
                  {message.body}
                </p>
              </div>
            </div>

            {suggestions.length > 0 && (
              <div className="mt-3 space-y-2">
                {suggestions.map((suggestion) => (
                  <div
                    key={suggestion.id}
                    className="rounded-md border border-amberline/40 bg-amberline/10 px-3 py-2 text-sm text-ink"
                  >
                    {suggestion.body}
                  </div>
                ))}
              </div>
            )}

            {contextStatus === "checking" && (
              <div className="mt-3 rounded-md border border-line bg-cloud px-3 py-2 text-sm text-ink/70">
                Checking channel history for useful context...
              </div>
            )}

            {contextStatus === "none" && suggestions.length === 0 && (
              <div className="mt-3 rounded-md border border-line bg-cloud px-3 py-2 text-sm text-ink/60">
                No useful prior context found for this message.
              </div>
            )}

            <div className="mt-3 flex flex-wrap gap-2">
              <button
                type="button"
                onClick={() => onOpenThread(message)}
                className="h-8 rounded border border-line bg-white px-3 text-xs font-semibold text-ink/70 hover:border-moss"
              >
                Thread {message.reply_count > 0 ? `(${message.reply_count})` : ""}
              </button>
              <button
                type="button"
                onClick={() => onFetchSuggestions(message)}
                disabled={contextStatus === "checking"}
                className="h-8 rounded border border-line bg-white px-3 text-xs font-semibold text-ink/70 hover:border-moss"
              >
                {contextStatus === "checking" ? "Checking" : "Context"}
              </button>
            </div>
          </article>
        );
      })}
    </div>
  );
}

function formatTime(value) {
  if (!value) return "";
  return new Intl.DateTimeFormat(undefined, {
    hour: "2-digit",
    minute: "2-digit",
    month: "short",
    day: "numeric"
  }).format(new Date(value));
}

function uniqueSuggestions(suggestions) {
  const seen = new Set();
  return suggestions.filter((suggestion) => {
    const sourceKey = suggestion.source_message_id
      ? `source:${suggestion.source_message_id}`
      : `body:${normalizeText(suggestion.body)}`;
    if (seen.has(sourceKey)) return false;
    seen.add(sourceKey);
    return true;
  });
}

function normalizeText(value) {
  return String(value || "")
    .trim()
    .replace(/\s+/g, " ")
    .toLowerCase();
}

import { useState } from "react";

export function SummaryBar({ summary, onRequest, busy }) {
  const [expanded, setExpanded] = useState(false);
  const hasSummary = Boolean(summary?.body);

  return (
    <div className="border-b border-line bg-panel px-4 py-3">
      <div className="flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
        <div className="min-w-0">
          <div className="text-xs font-semibold uppercase tracking-[0.14em] text-ink/50">
            Summary
          </div>
          <div className={`mt-1 text-sm leading-6 text-ink/80 ${expanded ? "" : "line-clamp-2"}`}>
            {summary?.body || "No summary yet."}
          </div>
          {hasSummary && (
            <button
              type="button"
              onClick={() => setExpanded((current) => !current)}
              className="mt-1 text-xs font-semibold text-moss hover:text-ink"
            >
              {expanded ? "Show less" : "Show more"}
            </button>
          )}
        </div>
        <button
          type="button"
          onClick={onRequest}
          disabled={busy}
          className="h-9 shrink-0 rounded-md border border-line bg-white px-3 text-sm font-semibold text-ink/70 hover:border-moss disabled:opacity-50"
        >
          {busy ? "Queued" : "Summarize"}
        </button>
      </div>
    </div>
  );
}

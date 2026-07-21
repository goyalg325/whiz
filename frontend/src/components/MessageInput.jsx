import { useState } from "react";

export function MessageInput({ onSend, disabled, compact = false }) {
  const [body, setBody] = useState("");

  function submit(event) {
    event.preventDefault();
    if (!body.trim()) return;
    onSend(body);
    setBody("");
  }

  return (
    <form onSubmit={submit} className={compact ? "" : "border-t border-line bg-panel p-4"}>
      <div className="grid grid-cols-[1fr_auto] gap-2">
        <textarea
          value={body}
          onChange={(event) => setBody(event.target.value)}
          placeholder={compact ? "Reply" : "Message"}
          rows={compact ? 2 : 3}
          disabled={disabled}
          className="max-h-36 min-h-11 w-full resize-y rounded-md border border-line bg-white px-3 py-2 text-sm outline-none focus:border-moss disabled:bg-cloud"
          onKeyDown={(event) => {
            if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
              submit(event);
            }
          }}
        />
        <button
          type="submit"
          disabled={disabled || !body.trim()}
          className="h-11 rounded-md bg-moss px-4 text-sm font-semibold text-white hover:bg-ink disabled:cursor-not-allowed disabled:opacity-50"
        >
          Send
        </button>
      </div>
    </form>
  );
}

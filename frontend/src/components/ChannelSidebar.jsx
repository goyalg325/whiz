import { useState } from "react";

export function ChannelSidebar({
  channels,
  activeChannelId,
  onSelect,
  onJoin,
  onCreate,
  onLogout,
  user,
  connected
}) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");

  function submit(event) {
    event.preventDefault();
    if (!name.trim()) return;
    onCreate({ name, description });
    setName("");
    setDescription("");
  }

  return (
    <aside className="flex h-full min-h-0 flex-col border-r border-line bg-panel">
      <div className="border-b border-line p-4">
        <div className="flex items-center justify-between">
          <div>
            <div className="text-xl font-semibold text-ink">Whiz</div>
            <div className="mt-1 text-xs text-ink/60">{user?.name}</div>
          </div>
          <div
            className={`h-2.5 w-2.5 rounded-full ${connected ? "bg-fern" : "bg-amberline"}`}
            title={connected ? "Realtime connected" : "Realtime disconnected"}
          />
        </div>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto p-3 scrollbar-thin">
        <div className="mb-2 px-2 text-xs font-semibold uppercase tracking-[0.14em] text-ink/50">
          Channels
        </div>
        <div className="space-y-1">
          {channels.map((channel) => (
            <div
              key={channel.id}
              className={`rounded-md border px-2 py-2 ${
                activeChannelId === channel.id
                  ? "border-moss bg-moss/10"
                  : "border-transparent hover:bg-cloud"
              }`}
            >
              <button
                type="button"
                onClick={() => onSelect(channel)}
                className="flex w-full items-center justify-between gap-2 text-left"
              >
                <span className="min-w-0 truncate text-sm font-medium text-ink"># {channel.name}</span>
                <span className="shrink-0 text-xs text-ink/50">{channel.member_count}</span>
              </button>
              {!channel.joined && (
                <button
                  type="button"
                  onClick={() => onJoin(channel.id)}
                  className="mt-2 h-8 w-full rounded border border-line bg-white text-xs font-semibold text-moss hover:border-moss"
                >
                  Join
                </button>
              )}
            </div>
          ))}
        </div>
      </div>

      <form onSubmit={submit} className="border-t border-line p-3">
        <input
          value={name}
          onChange={(event) => setName(event.target.value)}
          placeholder="new-channel"
          className="mb-2 h-10 w-full rounded-md border border-line bg-white px-3 text-sm outline-none focus:border-moss"
        />
        <input
          value={description}
          onChange={(event) => setDescription(event.target.value)}
          placeholder="Description"
          className="mb-2 h-10 w-full rounded-md border border-line bg-white px-3 text-sm outline-none focus:border-moss"
        />
        <div className="grid grid-cols-[1fr_auto] gap-2">
          <button
            type="submit"
            className="h-10 rounded-md bg-moss px-3 text-sm font-semibold text-white hover:bg-ink"
          >
            Create
          </button>
          <button
            type="button"
            onClick={onLogout}
            className="h-10 rounded-md border border-line bg-white px-3 text-sm font-semibold text-ink/70 hover:border-moss"
          >
            Logout
          </button>
        </div>
      </form>
    </aside>
  );
}

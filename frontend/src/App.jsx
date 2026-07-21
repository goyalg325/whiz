import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "./api/http";
import { createWhizSocket } from "./api/websocket";
import { AuthPanel } from "./components/AuthPanel";
import { ChannelSidebar } from "./components/ChannelSidebar";
import { MessageInput } from "./components/MessageInput";
import { MessageList } from "./components/MessageList";
import { SummaryBar } from "./components/SummaryBar";
import { ThreadPanel } from "./components/ThreadPanel";

export default function App() {
  const [token, setToken] = useState(() => localStorage.getItem("whiz_token") || "");
  const [user, setUser] = useState(null);
  const [channels, setChannels] = useState([]);
  const [activeChannel, setActiveChannel] = useState(null);
  const [messages, setMessages] = useState([]);
  const [suggestionsByMessage, setSuggestionsByMessage] = useState({});
  const [contextStatusByMessage, setContextStatusByMessage] = useState({});
  const [summary, setSummary] = useState(null);
  const [threadMessage, setThreadMessage] = useState(null);
  const [threadReplies, setThreadReplies] = useState([]);
  const [connected, setConnected] = useState(false);
  const [authBusy, setAuthBusy] = useState(false);
  const [messagesBusy, setMessagesBusy] = useState(false);
  const [threadBusy, setThreadBusy] = useState(false);
  const [summaryBusy, setSummaryBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const socketRef = useRef(null);
  const activeChannelRef = useRef(null);
  const threadMessageRef = useRef(null);

  useEffect(() => {
    activeChannelRef.current = activeChannel;
  }, [activeChannel]);

  useEffect(() => {
    threadMessageRef.current = threadMessage;
  }, [threadMessage]);

  const loadChannels = useCallback(async () => {
    const data = await api.channels();
    const list = data.channels || [];
    setChannels(list);
    setActiveChannel((current) => {
      if (!current) return list.find((channel) => channel.joined) || list[0] || null;
      return list.find((channel) => channel.id === current.id) || current;
    });
  }, []);

  useEffect(() => {
    if (!token) return;

    let cancelled = false;
    api
      .me()
      .then((data) => {
        if (cancelled) return;
        setUser(data.user);
        return loadChannels();
      })
      .catch(() => {
        if (cancelled) return;
        localStorage.removeItem("whiz_token");
        setToken("");
        setUser(null);
      });

    return () => {
      cancelled = true;
    };
  }, [token, loadChannels]);

  useEffect(() => {
    if (!token || !user) return;

    const socket = createWhizSocket(token, {
      open() {
        setConnected(true);
        setNotice((current) => (current === "Realtime connection failed." ? "" : current));
        const channel = activeChannelRef.current;
        if (channel?.joined) socket.subscribe(channel.id);
      },
      close() {
        setConnected(false);
      },
      error(message) {
        setNotice(message);
      },
      message(event) {
        handleRealtimeEvent(event);
      }
    });

    socketRef.current = socket;
    return () => {
      socket.close();
      socketRef.current = null;
      setConnected(false);
    };
  }, [token, user]);

  useEffect(() => {
    if (!activeChannel?.id || !activeChannel.joined) {
      setMessages([]);
      setSuggestionsByMessage({});
      setContextStatusByMessage({});
      setSummary(null);
      return;
    }

    let cancelled = false;
    setMessagesBusy(true);
    setThreadMessage(null);
    setThreadReplies([]);
    setSuggestionsByMessage({});
    setContextStatusByMessage({});

    api
      .messages(activeChannel.id)
      .then((data) => {
        if (!cancelled) setMessages(data.messages || []);
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      })
      .finally(() => {
        if (!cancelled) setMessagesBusy(false);
      });

    api
      .latestSummary(activeChannel.id)
      .then((data) => {
        if (!cancelled) setSummary(data);
      })
      .catch(() => {
        if (!cancelled) setSummary(null);
      });

    return () => {
      cancelled = true;
    };
  }, [activeChannel?.id, activeChannel?.joined]);

  useEffect(() => {
    if (!connected || !activeChannel?.joined) return;
    socketRef.current?.subscribe(activeChannel.id);
    return () => {
      socketRef.current?.unsubscribe(activeChannel.id);
    };
  }, [connected, activeChannel?.id, activeChannel?.joined]);

  function handleRealtimeEvent(event) {
    if (event.type === "channel.created") {
      const channel = event.payload;
      if (!channel?.id) return;
      setChannels((current) => appendUnique(current, channel));
      setNotice(`New channel created: #${channel.name}`);
      return;
    }

    if (event.type === "message.created") {
      const incoming = event.payload;
      const current = activeChannelRef.current;
      if (!incoming || incoming.channel_id !== current?.id) return;

      if (incoming.parent_message_id) {
        setMessages((currentMessages) =>
          currentMessages.map((message) =>
            message.id === incoming.parent_message_id
              ? { ...message, reply_count: (message.reply_count || 0) + 1 }
              : message
          )
        );
        setThreadReplies((currentReplies) =>
          threadMessageRef.current?.id === incoming.parent_message_id
            ? appendUnique(currentReplies, incoming)
            : currentReplies
        );
        return;
      }

      setMessages((currentMessages) => appendUnique(currentMessages, incoming));
    }

    if (event.type === "ai.suggestion.created") {
      const suggestion = event.payload;
      if (!suggestion?.trigger_message_id) return;
      setSuggestionsByMessage((current) => ({
        ...current,
        [suggestion.trigger_message_id]: appendUnique(
          current[suggestion.trigger_message_id] || [],
          suggestion
        )
      }));
      setContextStatusByMessage((current) => ({
        ...current,
        [suggestion.trigger_message_id]: "ready"
      }));
    }

    if (event.type === "summary.ready") {
      const incoming = event.payload;
      const current = activeChannelRef.current;
      if (incoming?.channel_id === current?.id) {
        setSummary(incoming);
      }
    }

    if (event.type === "error") {
      setNotice(event.payload?.message || "Realtime error.");
    }
  }

  async function handleAuth(mode, payload) {
    setAuthBusy(true);
    setError("");
    try {
      const result = mode === "login" ? await api.login(payload) : await api.register(payload);
      localStorage.setItem("whiz_token", result.access_token);
      setToken(result.access_token);
      setUser(result.user);
    } catch (err) {
      setError(err.message);
    } finally {
      setAuthBusy(false);
    }
  }

  async function handleCreateChannel(payload) {
    setError("");
    try {
      const channel = await api.createChannel(payload);
      setChannels((current) => upsertByID(current, channel));
      setActiveChannel(channel);
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleJoinChannel(channelId) {
    setError("");
    try {
      const joined = await api.joinChannel(channelId);
      setChannels((current) => current.map((channel) => (channel.id === channelId ? joined : channel)));
      setActiveChannel(joined);
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleSendMessage(body) {
    if (!activeChannel?.joined) return;
    setError("");
    try {
      const message = await api.sendMessage(activeChannel.id, { body });
      setMessages((current) => appendUnique(current, message));
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleOpenThread(message) {
    if (!activeChannel) return;
    setThreadMessage(message);
    setThreadBusy(true);
    try {
      const data = await api.replies(activeChannel.id, message.id);
      setThreadReplies(data.messages || []);
    } catch (err) {
      setError(err.message);
    } finally {
      setThreadBusy(false);
    }
  }

  async function handleSendReply(body) {
    if (!activeChannel || !threadMessage) return;
    setThreadBusy(true);
    try {
      const reply = await api.sendMessage(activeChannel.id, {
        body,
        parent_message_id: threadMessage.id
      });
      setThreadReplies((current) => appendUnique(current, reply));
      setMessages((current) =>
        current.map((message) =>
          message.id === threadMessage.id
            ? { ...message, reply_count: (message.reply_count || 0) + 1 }
            : message
        )
      );
    } catch (err) {
      setError(err.message);
    } finally {
      setThreadBusy(false);
    }
  }

  async function handleFetchSuggestions(message) {
    if (!activeChannel) return;
    setContextStatusByMessage((current) => ({
      ...current,
      [message.id]: "checking"
    }));

    try {
      let data = await api.suggestions(activeChannel.id, message.id);
      let suggestions = data.suggestions || [];
      const hadOnlyUnavailable =
        suggestions.length > 0 && suggestions.every(isUnavailableSuggestion);

      if (suggestions.length === 0 || hadOnlyUnavailable) {
        await api.requestSuggestion(activeChannel.id, message.id);
        for (let index = 0; index < 8; index += 1) {
          await wait(1500);
          data = await api.suggestions(activeChannel.id, message.id);
          suggestions = data.suggestions || [];
          const hasUsefulSuggestion = suggestions.some((suggestion) => !isUnavailableSuggestion(suggestion));
          const hasNewUnavailableResult = !hadOnlyUnavailable && suggestions.some(isUnavailableSuggestion);
          if (hasUsefulSuggestion || hasNewUnavailableResult) break;
        }
      }

      setSuggestionsByMessage((current) => ({ ...current, [message.id]: suggestions }));
      setContextStatusByMessage((current) => ({
        ...current,
        [message.id]: suggestions.length > 0 ? "ready" : "none"
      }));
    } catch (err) {
      setContextStatusByMessage((current) => ({
        ...current,
        [message.id]: "none"
      }));
      setError(err.message);
    }
  }

  async function handleRequestSummary() {
    if (!activeChannel) return;
    setSummaryBusy(true);
    try {
      await api.requestSummary(activeChannel.id);
      setNotice("Summary queued.");
      for (let index = 0; index < 20; index += 1) {
        await wait(1500);
        try {
          const data = await api.latestSummary(activeChannel.id);
          setSummary(data);
          break;
        } catch {
          continue;
        }
      }
    } catch (err) {
      setError(err.message);
    } finally {
      setSummaryBusy(false);
    }
  }

  function handleLogout() {
    localStorage.removeItem("whiz_token");
    setToken("");
    setUser(null);
    setChannels([]);
    setActiveChannel(null);
    setMessages([]);
    setSuggestionsByMessage({});
    setContextStatusByMessage({});
    setSummary(null);
    setThreadMessage(null);
  }

  if (!token || !user) {
    return <AuthPanel onSubmit={handleAuth} busy={authBusy} error={error} />;
  }

  return (
    <main className="h-screen overflow-hidden bg-cloud text-ink">
      <div className="grid h-full grid-cols-1 md:grid-cols-[280px_1fr] xl:grid-cols-[300px_1fr_380px]">
        <ChannelSidebar
          channels={channels}
          activeChannelId={activeChannel?.id}
          onSelect={setActiveChannel}
          onJoin={handleJoinChannel}
          onCreate={handleCreateChannel}
          onLogout={handleLogout}
          user={user}
          connected={connected}
        />

        <section className="flex min-h-0 flex-col">
          <header className="border-b border-line bg-panel px-4 py-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="min-w-0">
                <h1 className="truncate text-lg font-semibold">
                  {activeChannel ? `# ${activeChannel.name}` : "Channels"}
                </h1>
                <p className="mt-1 truncate text-sm text-ink/60">
                  {activeChannel?.description || "Public workspace"}
                </p>
              </div>
              {activeChannel && !activeChannel.joined && (
                <button
                  type="button"
                  onClick={() => handleJoinChannel(activeChannel.id)}
                  className="h-10 rounded-md bg-moss px-4 text-sm font-semibold text-white hover:bg-ink"
                >
                  Join
                </button>
              )}
            </div>
          </header>

          {activeChannel?.joined && (
            <SummaryBar summary={summary} onRequest={handleRequestSummary} busy={summaryBusy} />
          )}

          {(error || notice) && (
            <div className="border-b border-line bg-white px-4 py-2 text-sm">
              {error && <span className="text-red-700">{error}</span>}
              {!error && notice && <span className="text-moss">{notice}</span>}
              <button
                type="button"
                onClick={() => {
                  setError("");
                  setNotice("");
                }}
                className="ml-3 font-semibold text-ink/60"
              >
                Dismiss
              </button>
            </div>
          )}

          <div className="min-h-0 flex-1 overflow-y-auto scrollbar-thin">
            {!activeChannel && (
              <div className="flex h-full items-center justify-center text-sm text-ink/50">
                Select a channel.
              </div>
            )}

            {activeChannel && !activeChannel.joined && (
              <div className="flex h-full items-center justify-center px-4 text-center text-sm text-ink/60">
                Join #{activeChannel.name} to read and send messages.
              </div>
            )}

            {activeChannel?.joined &&
              (messagesBusy ? (
                <div className="flex h-full items-center justify-center text-sm text-ink/50">
                  Loading messages...
                </div>
              ) : (
                <MessageList
                  messages={messages}
                  suggestionsByMessage={suggestionsByMessage}
                  contextStatusByMessage={contextStatusByMessage}
                  onOpenThread={handleOpenThread}
                  onFetchSuggestions={handleFetchSuggestions}
                />
              ))}
          </div>

          {activeChannel?.joined && <MessageInput onSend={handleSendMessage} disabled={messagesBusy} />}
        </section>

        <div className="hidden min-h-0 xl:block">
          <ThreadPanel
            message={threadMessage}
            replies={threadReplies}
            suggestionsByMessage={suggestionsByMessage}
            contextStatusByMessage={contextStatusByMessage}
            onClose={() => {
              setThreadMessage(null);
              setThreadReplies([]);
            }}
            onSendReply={handleSendReply}
            onFetchSuggestions={handleFetchSuggestions}
            loading={threadBusy}
          />
        </div>
      </div>

      {threadMessage && (
        <div className="fixed inset-0 z-20 bg-black/40 xl:hidden">
          <div className="ml-auto h-full w-full max-w-md">
            <ThreadPanel
              message={threadMessage}
              replies={threadReplies}
              suggestionsByMessage={suggestionsByMessage}
              contextStatusByMessage={contextStatusByMessage}
              onClose={() => {
                setThreadMessage(null);
                setThreadReplies([]);
              }}
              onSendReply={handleSendReply}
              onFetchSuggestions={handleFetchSuggestions}
              loading={threadBusy}
            />
          </div>
        </div>
      )}
    </main>
  );
}

function appendUnique(items, item) {
  if (!item?.id) return items;
  if (items.some((existing) => existing.id === item.id)) return items;
  return [...items, item];
}

function upsertByID(items, item) {
  if (!item?.id) return items;
  if (!items.some((existing) => existing.id === item.id)) return [...items, item];
  return items.map((existing) => (existing.id === item.id ? item : existing));
}

function wait(ms) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

function isUnavailableSuggestion(suggestion) {
  return (
    !suggestion?.source_message_id &&
    Number(suggestion?.confidence || 0) === 0 &&
    String(suggestion?.body || "").toLowerCase().includes("ai context is unavailable")
  );
}

const WS_URL = import.meta.env.VITE_WS_URL || "ws://localhost:8080/ws";

export function createWhizSocket(token, handlers) {
  let ws = null;
  let manualClose = false;
  let reconnectTimer = null;

  function connect() {
    ws = new WebSocket(`${WS_URL}?token=${encodeURIComponent(token)}`);

    ws.addEventListener("open", () => {
      handlers?.open?.();
    });

    ws.addEventListener("message", (event) => {
      try {
        handlers?.message?.(JSON.parse(event.data));
      } catch {
        handlers?.error?.("Could not read realtime event.");
      }
    });

    ws.addEventListener("close", () => {
      handlers?.close?.();
      if (!manualClose) {
        reconnectTimer = window.setTimeout(connect, 2000);
      }
    });

    ws.addEventListener("error", () => {
      handlers?.socketError?.();
    });
  }

  connect();

  return {
    subscribe(channelId) {
      if (ws?.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: "channel.subscribe", channel_id: channelId }));
      }
    },

    unsubscribe(channelId) {
      if (ws?.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: "channel.unsubscribe", channel_id: channelId }));
      }
    },

    close() {
      manualClose = true;
      if (reconnectTimer) {
        window.clearTimeout(reconnectTimer);
      }
      ws?.close();
    },

    raw() {
      return ws;
    }
  };
}

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

async function request(path, options = {}) {
  const token = localStorage.getItem("whiz_token");
  const headers = {
    "Content-Type": "application/json",
    ...(options.headers || {})
  };

  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const response = await fetch(`${API_URL}${path}`, {
    ...options,
    headers
  });

  const hasBody = response.headers.get("content-type")?.includes("application/json");
  const data = hasBody ? await response.json() : null;

  if (!response.ok) {
    const message = data?.error?.message || `Request failed with ${response.status}`;
    throw new Error(message);
  }

  return data;
}

export const api = {
  register(payload) {
    return request("/auth/register", {
      method: "POST",
      body: JSON.stringify(payload)
    });
  },

  login(payload) {
    return request("/auth/login", {
      method: "POST",
      body: JSON.stringify(payload)
    });
  },

  me() {
    return request("/me");
  },

  channels() {
    return request("/channels");
  },

  createChannel(payload) {
    return request("/channels", {
      method: "POST",
      body: JSON.stringify(payload)
    });
  },

  joinChannel(channelId) {
    return request(`/channels/${channelId}/join`, {
      method: "POST"
    });
  },

  messages(channelId) {
    return request(`/channels/${channelId}/messages`);
  },

  sendMessage(channelId, payload) {
    return request(`/channels/${channelId}/messages`, {
      method: "POST",
      body: JSON.stringify(payload)
    });
  },

  replies(channelId, messageId) {
    return request(`/channels/${channelId}/messages/${messageId}/replies`);
  },

  suggestions(channelId, messageId) {
    return request(`/channels/${channelId}/messages/${messageId}/suggestions`);
  },

  requestSuggestion(channelId, messageId) {
    return request(`/channels/${channelId}/messages/${messageId}/suggestions`, {
      method: "POST"
    });
  },

  requestSummary(channelId) {
    return request(`/channels/${channelId}/summaries`, {
      method: "POST"
    });
  },

  latestSummary(channelId) {
    return request(`/channels/${channelId}/summaries/latest`);
  }
};

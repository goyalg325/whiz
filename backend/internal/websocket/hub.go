package websocket

import (
	"sync"

	"whiz/backend/internal/events"
)

type Hub struct {
	mu       sync.RWMutex
	users    map[string]map[*Client]bool
	channels map[string]map[*Client]bool
}

func NewHub() *Hub {
	return &Hub{
		users:    map[string]map[*Client]bool{},
		channels: map[string]map[*Client]bool{},
	}
}

func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.users[client.userID] == nil {
		h.users[client.userID] = map[*Client]bool{}
	}
	h.users[client.userID][client] = true
}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if clients := h.users[client.userID]; clients != nil {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.users, client.userID)
		}
	}

	for channelID := range client.channels {
		if clients := h.channels[channelID]; clients != nil {
			delete(clients, client)
			if len(clients) == 0 {
				delete(h.channels, channelID)
			}
		}
	}
}

func (h *Hub) Subscribe(client *Client, channelID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.channels[channelID] == nil {
		h.channels[channelID] = map[*Client]bool{}
	}
	h.channels[channelID][client] = true
	client.channels[channelID] = true
}

func (h *Hub) Unsubscribe(client *Client, channelID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if clients := h.channels[channelID]; clients != nil {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.channels, channelID)
		}
	}
	delete(client.channels, channelID)
}

func (h *Hub) PublishChannel(channelID string, event events.Event) {
	h.mu.RLock()
	var clients []*Client
	for client := range h.channels[channelID] {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	for _, client := range clients {
		client.Send(event)
	}
}

func (h *Hub) PublishUser(userID string, event events.Event) {
	h.mu.RLock()
	var clients []*Client
	for client := range h.users[userID] {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	for _, client := range clients {
		client.Send(event)
	}
}

func (h *Hub) PublishAll(event events.Event) {
	h.mu.RLock()
	var clients []*Client
	for _, userClients := range h.users {
		for client := range userClients {
			clients = append(clients, client)
		}
	}
	h.mu.RUnlock()

	for _, client := range clients {
		client.Send(event)
	}
}

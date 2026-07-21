package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/auth"
	"whiz/backend/internal/events"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

type ChannelGuard interface {
	EnsureMember(ctx context.Context, channelID, userID string) error
}

type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan events.Event
	userID   string
	channels map[string]bool
}

func newClient(hub *Hub, conn *websocket.Conn, userID string) *Client {
	return &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan events.Event, 64),
		userID:   userID,
		channels: map[string]bool{},
	}
}

func (c *Client) Send(event events.Event) {
	select {
	case c.send <- event:
	default:
		log.Printf("dropping websocket event for user %s: send buffer full", c.userID)
	}
}

func (c *Client) readLoop(handler *Handler) {
	defer func() {
		c.hub.Unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		var msg incomingMessage
		if err := c.conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("websocket read error: %v", err)
			}
			return
		}
		handler.handleIncoming(c, msg)
	}
}

func (c *Client) writeLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case event, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteJSON(event); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

type Handler struct {
	hub      *Hub
	auth     *auth.Middleware
	channels ChannelGuard
	upgrader websocket.Upgrader
}

type incomingMessage struct {
	Type      string `json:"type"`
	ChannelID string `json:"channel_id"`
}

func NewHandler(hub *Hub, authMiddleware *auth.Middleware, channels ChannelGuard) *Handler {
	return &Handler{
		hub:      hub,
		auth:     authMiddleware,
		channels: channels,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (h *Handler) Serve(w http.ResponseWriter, r *http.Request) {
	claims, err := h.auth.AuthenticateWebSocket(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := newClient(h.hub, conn, claims.Subject)
	h.hub.Register(client)
	client.Send(events.New("connection.ready", map[string]string{"user_id": claims.Subject}))

	go client.writeLoop()
	client.readLoop(h)
}

func (h *Handler) handleIncoming(client *Client, msg incomingMessage) {
	switch msg.Type {
	case "channel.subscribe":
		if err := h.channels.EnsureMember(context.Background(), msg.ChannelID, client.userID); err != nil {
			client.Send(errorEvent(err))
			return
		}
		h.hub.Subscribe(client, msg.ChannelID)
		event := events.New("channel.subscribed", map[string]string{"channel_id": msg.ChannelID})
		event.ChannelID = msg.ChannelID
		client.Send(event)
	case "channel.unsubscribe":
		h.hub.Unsubscribe(client, msg.ChannelID)
		event := events.New("channel.unsubscribed", map[string]string{"channel_id": msg.ChannelID})
		event.ChannelID = msg.ChannelID
		client.Send(event)
	default:
		client.Send(errorEvent(apperrors.BadRequest("unknown websocket message type")))
	}
}

func errorEvent(err error) events.Event {
	message := "websocket error"
	if appErr, ok := apperrors.As(err); ok {
		message = appErr.Message
	} else if err != nil {
		message = err.Error()
	}
	return events.New(events.Error, map[string]string{"message": message})
}

func mustJSON(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

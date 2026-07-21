package api

import (
	"bufio"
	"errors"
	"log"
	"net"
	"net/http"
	"time"

	"whiz/backend/internal/auth"
	"whiz/backend/internal/channels"
	"whiz/backend/internal/httpx"
	"whiz/backend/internal/messages"
	"whiz/backend/internal/websocket"
)

type RouterDeps struct {
	AuthMiddleware   *auth.Middleware
	AuthHandler      *auth.Handler
	ChannelsHandler  *channels.Handler
	MessagesHandler  *messages.Handler
	WebSocketHandler *websocket.Handler
}

func NewRouter(deps RouterDeps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"time":   time.Now().UTC(),
		})
	})

	mux.HandleFunc("POST /auth/register", deps.AuthHandler.Register)
	mux.HandleFunc("POST /auth/login", deps.AuthHandler.Login)

	withAuth := deps.AuthMiddleware.RequireAuth
	mux.Handle("GET /me", withAuth(http.HandlerFunc(auth.Me)))
	mux.Handle("GET /channels", withAuth(http.HandlerFunc(deps.ChannelsHandler.List)))
	mux.Handle("POST /channels", withAuth(http.HandlerFunc(deps.ChannelsHandler.Create)))
	mux.Handle("POST /channels/{channelID}/join", withAuth(http.HandlerFunc(deps.ChannelsHandler.Join)))

	mux.Handle("GET /channels/{channelID}/messages", withAuth(http.HandlerFunc(deps.MessagesHandler.List)))
	mux.Handle("POST /channels/{channelID}/messages", withAuth(http.HandlerFunc(deps.MessagesHandler.Send)))
	mux.Handle("GET /channels/{channelID}/messages/{messageID}/replies", withAuth(http.HandlerFunc(deps.MessagesHandler.ListReplies)))
	mux.Handle("GET /channels/{channelID}/messages/{messageID}/suggestions", withAuth(http.HandlerFunc(deps.MessagesHandler.ListSuggestions)))
	mux.Handle("POST /channels/{channelID}/messages/{messageID}/suggestions", withAuth(http.HandlerFunc(deps.MessagesHandler.RequestSuggestion)))
	mux.Handle("POST /channels/{channelID}/summaries", withAuth(http.HandlerFunc(deps.MessagesHandler.RequestSummary)))
	mux.Handle("GET /channels/{channelID}/summaries/latest", withAuth(http.HandlerFunc(deps.MessagesHandler.LatestSummary)))

	mux.HandleFunc("GET /ws", deps.WebSocketHandler.Serve)

	return cors(logging(mux))
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, recorder.status, time.Since(start).Round(time.Millisecond))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("response writer does not support hijacking")
	}
	return hijacker.Hijack()
}

func (r *statusRecorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

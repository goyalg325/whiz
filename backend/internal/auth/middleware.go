package auth

import (
	"net/http"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/httpx"
)

type Middleware struct {
	tokens *TokenManager
}

func NewMiddleware(tokens *TokenManager) *Middleware {
	return &Middleware{tokens: tokens}
}

func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := m.AuthenticateRequest(r)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(ContextWithClaims(r.Context(), claims)))
	})
}

func (m *Middleware) AuthenticateRequest(r *http.Request) (Claims, error) {
	token, err := TokenFromBearer(r.Header.Get("Authorization"))
	if err != nil {
		return Claims{}, apperrors.Unauthorized("missing or invalid authorization token")
	}
	claims, err := m.tokens.Verify(token)
	if err != nil {
		return Claims{}, apperrors.Unauthorized("missing or invalid authorization token")
	}
	return claims, nil
}

func (m *Middleware) AuthenticateWebSocket(r *http.Request) (Claims, error) {
	token := r.URL.Query().Get("token")
	if token == "" {
		var err error
		token, err = TokenFromBearer(r.Header.Get("Authorization"))
		if err != nil {
			return Claims{}, apperrors.Unauthorized("missing websocket token")
		}
	}
	claims, err := m.tokens.Verify(token)
	if err != nil {
		return Claims{}, apperrors.Unauthorized("invalid websocket token")
	}
	return claims, nil
}

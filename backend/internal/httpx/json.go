package httpx

import (
	"encoding/json"
	"errors"
	"net/http"

	"whiz/backend/internal/apperrors"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func ReadJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return apperrors.BadRequest("invalid JSON request body")
	}
	return nil
}

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if value != nil {
		_ = json.NewEncoder(w).Encode(value)
	}
}

func WriteError(w http.ResponseWriter, err error) {
	appErr, ok := apperrors.As(err)
	if !ok {
		appErr = apperrors.Internal("something went wrong", err)
	}

	message := appErr.Message
	if appErr.Status >= http.StatusInternalServerError && appErr.Err != nil {
		message = "something went wrong"
	}

	WriteJSON(w, appErr.Status, ErrorResponse{
		Error: ErrorBody{
			Code:    appErr.Code,
			Message: message,
		},
	})
}

func MethodNotAllowed(w http.ResponseWriter) {
	WriteError(w, apperrors.New("method_not_allowed", http.StatusMethodNotAllowed, "method not allowed"))
}

func IsClientDisconnect(err error) bool {
	return errors.Is(err, http.ErrAbortHandler)
}

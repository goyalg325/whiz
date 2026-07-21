package apperrors

import (
	"errors"
	"fmt"
	"net/http"
)

type Error struct {
	Code    string
	Message string
	Status  int
	Err     error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Message
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Err)
}

func (e *Error) Unwrap() error {
	return e.Err
}

func New(code string, status int, message string) *Error {
	return &Error{Code: code, Status: status, Message: message}
}

func Wrap(code string, status int, message string, err error) *Error {
	return &Error{Code: code, Status: status, Message: message, Err: err}
}

func BadRequest(message string) *Error {
	return New("bad_request", http.StatusBadRequest, message)
}

func Unauthorized(message string) *Error {
	return New("unauthorized", http.StatusUnauthorized, message)
}

func Forbidden(message string) *Error {
	return New("forbidden", http.StatusForbidden, message)
}

func NotFound(message string) *Error {
	return New("not_found", http.StatusNotFound, message)
}

func Conflict(message string) *Error {
	return New("conflict", http.StatusConflict, message)
}

func Internal(message string, err error) *Error {
	return Wrap("internal_error", http.StatusInternalServerError, message, err)
}

func As(err error) (*Error, bool) {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

package render

import (
	"fmt"
	"net/http"
)

// Code is a stable, machine-readable error identifier returned in the error
// envelope. Each Code maps to exactly one HTTP status (see statusByCode).
type Code string

// Supported error codes. These are the only values that appear in the "code"
// field of the error envelope (Req 17.1).
const (
	CodeValidation       Code = "VALIDATION_ERROR"
	CodeUnauthorized     Code = "UNAUTHORIZED"
	CodeNotFound         Code = "NOT_FOUND"
	CodeConflict         Code = "CONFLICT"
	CodeUnsupportedMedia Code = "UNSUPPORTED_MEDIA_TYPE"
	CodePayloadTooLarge  Code = "PAYLOAD_TOO_LARGE"
	CodeRateLimited      Code = "RATE_LIMITED"
	CodeInternal         Code = "INTERNAL"
)

// statusByCode is the single source of truth mapping each error Code to its
// HTTP status. Codes that are not present here are treated as INTERNAL (500).
var statusByCode = map[Code]int{
	CodeValidation:       http.StatusBadRequest,            // 400
	CodeUnauthorized:     http.StatusUnauthorized,          // 401
	CodeNotFound:         http.StatusNotFound,              // 404
	CodeConflict:         http.StatusConflict,              // 409
	CodePayloadTooLarge:  http.StatusRequestEntityTooLarge, // 413
	CodeUnsupportedMedia: http.StatusUnsupportedMediaType,  // 415
	CodeRateLimited:      http.StatusTooManyRequests,       // 429
	CodeInternal:         http.StatusInternalServerError,   // 500
}

// genericInternalMessage is returned to clients for any INTERNAL (500) error.
// The real cause is never leaked to the response body (Req 17.2).
const genericInternalMessage = "an internal error occurred"

// HTTPStatus returns the HTTP status associated with the Code, defaulting to
// 500 for any unknown code.
func (c Code) HTTPStatus() int {
	if status, ok := statusByCode[c]; ok {
		return status
	}
	return http.StatusInternalServerError
}

// AppError is the internal representation of a failure. Handlers and services
// return *AppError values; render.Error converts them into the wire envelope.
//
// Cause holds the underlying error (if any) for logging and errors.Is/As
// chains. It is NEVER serialized into the response body.
type AppError struct {
	Code       Code
	Message    string
	HTTPStatus int
	Cause      error
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap exposes the underlying cause so errors.Is and errors.As can traverse
// the chain.
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// newAppError builds an *AppError, deriving the HTTP status from the code.
func newAppError(code Code, message string, cause error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: code.HTTPStatus(),
		Cause:      cause,
	}
}

// NewValidationError returns a 400 VALIDATION_ERROR.
func NewValidationError(message string) *AppError {
	return newAppError(CodeValidation, message, nil)
}

// NewUnauthorized returns a 401 UNAUTHORIZED.
func NewUnauthorized(message string) *AppError {
	return newAppError(CodeUnauthorized, message, nil)
}

// NewNotFound returns a 404 NOT_FOUND.
func NewNotFound(message string) *AppError {
	return newAppError(CodeNotFound, message, nil)
}

// NewConflict returns a 409 CONFLICT.
func NewConflict(message string) *AppError {
	return newAppError(CodeConflict, message, nil)
}

// NewUnsupportedMediaType returns a 415 UNSUPPORTED_MEDIA_TYPE.
func NewUnsupportedMediaType(message string) *AppError {
	return newAppError(CodeUnsupportedMedia, message, nil)
}

// NewPayloadTooLarge returns a 413 PAYLOAD_TOO_LARGE.
func NewPayloadTooLarge(message string) *AppError {
	return newAppError(CodePayloadTooLarge, message, nil)
}

// NewRateLimited returns a 429 RATE_LIMITED.
func NewRateLimited(message string) *AppError {
	return newAppError(CodeRateLimited, message, nil)
}

// NewInternal returns a 500 INTERNAL error wrapping cause. The cause is kept
// for logging only; it is never serialized to the client (Req 17.2).
func NewInternal(cause error) *AppError {
	return newAppError(CodeInternal, genericInternalMessage, cause)
}

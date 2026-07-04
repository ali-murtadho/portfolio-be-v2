package render

import (
	"time"
)

// Status indicates whether a response is successful or an error.
type Status string

const (
	StatusSuccess Status = "success"
	StatusError   Status = "error"
)

// successEnvelope is the wire shape for all 2xx responses:
//
//	{
//	  "status": "success",
//	  "code": "OK",
//	  "data": {...},
//	  "message": "Request processed successfully",
//	  "timestamp": "2024-01-01T12:00:00Z",
//	  "correlationId": "b1f2c3d4-..."
//	}
type successEnvelope struct {
	Status        Status      `json:"status"`
	Code          SuccessCode `json:"code"`
	Data          any         `json:"data"`
	Message       string      `json:"message"`
	Timestamp     string      `json:"timestamp"`
	CorrelationID string      `json:"correlationId"`
}

// errorEnvelope is the wire shape for all non-2xx responses:
//
//	{
//	  "status": "error",
//	  "code": "VALIDATION_ERROR",
//	  "data": null,
//	  "message": "full_name is required",
//	  "timestamp": "2024-01-01T12:00:00Z",
//	  "correlationId": "b1f2c3d4-..."
//	}
type errorEnvelope struct {
	Status        Status `json:"status"`
	Code          Code   `json:"code"`
	Data          any    `json:"data"`
	Message       string `json:"message"`
	Timestamp     string `json:"timestamp"`
	CorrelationID string `json:"correlationId"`
}

// SuccessCode is a stable, machine-readable identifier for successful responses.
type SuccessCode string

// Supported success codes. These map to HTTP status codes (see statusBySuccessCode).
const (
	CodeOK      SuccessCode = "OK"
	CodeCreated SuccessCode = "CREATED"
)

// statusBySuccessCode is the single source of truth mapping each success code
// to its HTTP status.
var statusBySuccessCode = map[SuccessCode]int{
	CodeOK:      200, // http.StatusOK
	CodeCreated: 201, // http.StatusCreated
}

// HTTPStatus returns the HTTP status associated with the SuccessCode.
// Defaults to 200 for unknown codes.
func (c SuccessCode) HTTPStatus() int {
	if status, ok := statusBySuccessCode[c]; ok {
		return status
	}
	return 200
}

// newSuccessEnvelope constructs a success envelope with the given code, data,
// and message. It attaches the request's correlation ID and current timestamp.
func newSuccessEnvelope(code SuccessCode, data any, message string, correlationID string) successEnvelope {
	return successEnvelope{
		Status:        StatusSuccess,
		Code:          code,
		Data:          data,
		Message:       message,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		CorrelationID: correlationID,
	}
}

// newErrorEnvelope constructs an error envelope with the given code, message,
// and correlation ID. It attaches the current timestamp.
func newErrorEnvelope(code Code, message string, correlationID string) errorEnvelope {
	return errorEnvelope{
		Status:        StatusError,
		Code:          code,
		Data:          nil,
		Message:       message,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		CorrelationID: correlationID,
	}
}

package render

import (
	"encoding/json"
	"errors"
	"net/http"
)

// errorEnvelope is the wire shape for every non-2xx response (Req 17.1):
//
//	{
//	  "error": {
//	    "code": "VALIDATION_ERROR",
//	    "message": "full_name is required",
//	    "correlationId": "b1f2c3d4-..."
//	  }
//	}
type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code          Code   `json:"code"`
	Message       string `json:"message"`
	CorrelationID string `json:"correlationId"`
}

// JSON writes a success response: it sets the JSON content type, writes the
// given status code, and encodes payload directly. Success responses return the
// resource JSON directly (no envelope).
func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

// Error writes the uniform error envelope for err. It resolves err to an
// *AppError (unwrapping via errors.As); any error that is not an *AppError is
// treated as INTERNAL (500). The request correlation ID is attached to every
// envelope, and INTERNAL errors are sanitized so the underlying cause is never
// exposed (Req 17.1, 17.2).
func Error(w http.ResponseWriter, r *http.Request, err error) {
	appErr := asAppError(err)

	message := appErr.Message
	// Never leak internal detail for 500s; always emit the generic message.
	if appErr.Code == CodeInternal {
		message = genericInternalMessage
	}

	status := appErr.HTTPStatus
	if status == 0 {
		status = appErr.Code.HTTPStatus()
	}

	envelope := errorEnvelope{
		Error: errorBody{
			Code:          appErr.Code,
			Message:       message,
			CorrelationID: CorrelationID(r.Context()),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope)
}

// asAppError resolves err to an *AppError. A nil error or any error that does
// not unwrap to an *AppError is treated as a sanitized INTERNAL 500.
func asAppError(err error) *AppError {
	if err == nil {
		return NewInternal(nil)
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return NewInternal(err)
}

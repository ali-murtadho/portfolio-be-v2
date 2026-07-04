package render

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// JSON writes a success response with a standardized envelope. It sets the
// JSON content type, writes the given status code, and encodes the payload
// wrapped in a success envelope with status, code, timestamp, and correlationId.
func JSON(w http.ResponseWriter, status int, payload any) {
	code := CodeOK
	if status == http.StatusCreated {
		code = CodeCreated
	}
	JSONWithCode(w, code, payload)
}

// JSONWithCode writes a success response with a specified success code.
// This allows callers to set CodeCreated for 201 responses while JSON() uses CodeOK.
func JSONWithCode(w http.ResponseWriter, code SuccessCode, payload any) {
	// Placeholder correlation ID for responses that don't have request context.
	// In practice, handlers use JSONWithRequest which reads from context.
	correlationID := ""
	message := "Request processed successfully"
	if code == CodeCreated {
		message = "Resource created successfully"
	}

	envelope := newSuccessEnvelope(code, payload, message, correlationID)

	w.Header().Set("Content-Type", "application/json")
	status := code.HTTPStatus()
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope)
}

// JSONWithRequest writes a success response with context from the request
// (correlation ID). Use this in handlers that have *http.Request available.
func JSONWithRequest(w http.ResponseWriter, r *http.Request, status int, payload any) {
	code := CodeOK
	if status == http.StatusCreated {
		code = CodeCreated
	}

	message := "Request processed successfully"
	if code == CodeCreated {
		message = "Resource created successfully"
	}

	envelope := newSuccessEnvelope(code, payload, message, CorrelationID(r.Context()))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope)
}

// Error writes the standardized error envelope for err. It resolves err to an
// *AppError (unwrapping via errors.As); any error that is not an *AppError is
// treated as INTERNAL (500). The request correlation ID is attached to every
// envelope, and INTERNAL errors are sanitized so the underlying cause is never
// exposed to clients (Req 17.1, 17.2).
// 
// For INTERNAL errors, the actual error is logged to stderr with the
// correlationId so developers can trace it in logs:
//   [INTERNAL_ERROR] correlationId=<id> error=<cause>
func Error(w http.ResponseWriter, r *http.Request, err error) {
	appErr := asAppError(err)
	correlationID := CorrelationID(r.Context())

	message := appErr.Message
	// Never leak internal detail for 500s; always emit the generic message.
	if appErr.Code == CodeInternal {
		message = genericInternalMessage
		// Log the actual error with correlation ID for debugging
		if appErr.Cause != nil {
			log.Printf("[INTERNAL_ERROR] correlationId=%s error=%v", correlationID, appErr.Cause)
		}
	}

	status := appErr.HTTPStatus
	if status == 0 {
		status = appErr.Code.HTTPStatus()
	}

	envelope := newErrorEnvelope(appErr.Code, message, correlationID)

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

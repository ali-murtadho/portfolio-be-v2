package render

import "context"

// contextKey is an unexported type for keys defined in this package to avoid
// collisions with keys defined in other packages.
type contextKey int

// correlationIDKey is the context key under which the request correlation ID is
// stored. The correlation-ID middleware (Task 5) sets this value using
// WithCorrelationID and render.Error reads it via CorrelationID.
const correlationIDKey contextKey = iota

// WithCorrelationID returns a copy of ctx carrying the given correlation ID.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, correlationIDKey, id)
}

// CorrelationID returns the correlation ID stored on ctx, or an empty string if
// none is present.
func CorrelationID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(correlationIDKey).(string); ok {
		return id
	}
	return ""
}

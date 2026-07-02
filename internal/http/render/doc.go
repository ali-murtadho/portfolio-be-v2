// Package render provides the uniform JSON success and error envelope used by
// every endpoint.
//
// Success responses return the resource JSON directly (see JSON). Failures are
// emitted through a single envelope (see Error) carrying a stable machine
// readable code, a human readable message, and the request correlation ID
// (Req 17.1). Internal (500) errors are sanitized: the underlying cause and any
// implementation detail are never exposed to the client (Req 17.2).
package render

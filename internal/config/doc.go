// Package config loads and validates environment-specific configuration for
// the Backend_API. All environment-specific values (database connection string,
// JWT signing secret, CORS allow-list, SMTP settings, media storage, etc.) are
// read from environment variables at startup.
//
// Load aggregates missing required values into a single actionable error,
// parses the CORS origin allow-list into a slice, and caps the JWT lifetime at
// 24 hours (Req 2.4).
package config

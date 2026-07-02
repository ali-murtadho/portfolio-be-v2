package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// maxJWTTTL is the upper bound for the JWT lifetime. Per Req 2.4, issued tokens
// must not exceed 24 hours from issuance, so JWT_TTL is capped at this value.
const maxJWTTTL = 24 * time.Hour

// defaultJWTTTL is the JWT lifetime used when JWT_TTL is unset or empty.
const defaultJWTTTL = 24 * time.Hour

// Config holds the environment-driven configuration for the Backend_API. All
// environment-specific values are read from the environment at startup (Req 1.5).
type Config struct {
	// HTTPAddr is the address the HTTP server listens on (e.g. ":8080").
	HTTPAddr string

	// DatabaseURL is the PostgreSQL connection string. Required.
	DatabaseURL string

	// JWTSecret is the HS256 signing secret for issued JWTs. Required.
	JWTSecret string
	// JWTTTL is the token lifetime. Defaults to 24h and is capped at 24h (Req 2.4).
	JWTTTL time.Duration

	// CORSAllowedOrigins is the parsed Frontend_App origin allow-list.
	CORSAllowedOrigins []string

	// AdminNotifyEmail is the destination for new contact-message notifications.
	AdminNotifyEmail string

	// SMTP transport settings for the Contact_Notifier.
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string

	// MediaStoragePath is the filesystem path where uploaded Media_Assets live.
	MediaStoragePath string
	// MediaBaseURL is the public base URL used to build retrievable media references.
	MediaBaseURL string

	// BlogEnabled is the feature flag for the optional blog endpoints.
	BlogEnabled bool
}

// Load reads and validates the full configuration surface from the environment.
// It fails fast, aggregating every missing required value into a single error so
// startup failures are actionable.
func Load() (*Config, error) {
	var missing []string

	require := func(key string) string {
		v := strings.TrimSpace(os.Getenv(key))
		if v == "" {
			missing = append(missing, key)
		}
		return v
	}

	cfg := &Config{
		HTTPAddr:           httpAddr(os.Getenv("PORT")),
		DatabaseURL:        require("DATABASE_URL"),
		JWTSecret:          require("JWT_SECRET"),
		CORSAllowedOrigins: parseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS")),
		AdminNotifyEmail:   require("ADMIN_NOTIFY_EMAIL"),
		SMTPHost:           require("SMTP_HOST"),
		SMTPUsername:       strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		SMTPPassword:       os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:           require("SMTP_FROM"),
		MediaStoragePath:   require("MEDIA_STORAGE_PATH"),
		MediaBaseURL:       require("MEDIA_BASE_URL"),
	}

	ttl, err := parseTTL(os.Getenv("JWT_TTL"))
	if err != nil {
		return nil, err
	}
	cfg.JWTTTL = ttl

	port, err := parseSMTPPort(os.Getenv("SMTP_PORT"))
	if err != nil {
		return nil, err
	}
	cfg.SMTPPort = port

	enabled, err := parseBool("BLOG_ENABLED", os.Getenv("BLOG_ENABLED"))
	if err != nil {
		return nil, err
	}
	cfg.BlogEnabled = enabled

	if len(missing) > 0 {
		return nil, fmt.Errorf("config: missing required environment variable(s): %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}

// httpAddr normalizes the PORT value into a listen address. An empty value
// defaults to ":8080"; a bare port number like "8080" is prefixed with ":".
func httpAddr(port string) string {
	port = strings.TrimSpace(port)
	switch {
	case port == "":
		return ":8080"
	case port[0] == ':':
		return port
	default:
		return ":" + port
	}
}

// parseOrigins splits a comma-separated origin allow-list into a slice, trimming
// surrounding whitespace and dropping empty entries.
func parseOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

// parseTTL parses the JWT_TTL duration, defaulting to 24h when unset/empty and
// capping the result at 24h (Req 2.4).
func parseTTL(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultJWTTTL, nil
	}
	ttl, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("config: invalid JWT_TTL %q: %w", raw, err)
	}
	if ttl <= 0 {
		return 0, fmt.Errorf("config: JWT_TTL must be positive, got %q", raw)
	}
	if ttl > maxJWTTTL {
		ttl = maxJWTTTL
	}
	return ttl, nil
}

// parseSMTPPort parses SMTP_PORT, defaulting to 587 when unset/empty.
func parseSMTPPort(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 587, nil
	}
	port, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("config: invalid SMTP_PORT %q: %w", raw, err)
	}
	if port <= 0 || port > 65535 {
		return 0, fmt.Errorf("config: SMTP_PORT out of range (1-65535): %q", raw)
	}
	return port, nil
}

// parseBool parses a boolean flag, defaulting to false when unset/empty.
func parseBool(key, raw string) (bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("config: invalid %s %q: %w", key, raw, err)
	}
	return v, nil
}

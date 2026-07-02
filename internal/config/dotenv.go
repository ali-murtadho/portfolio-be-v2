package config

import (
	"bufio"
	"os"
	"strings"
)

// LoadDotEnv loads simple KEY=VALUE pairs from the file at path into the process
// environment, without overriding variables that are already set. A missing
// file is not an error, so the application still works when configuration comes
// entirely from the real environment (e.g. in production).
//
// Supported syntax is intentionally minimal: blank lines and lines beginning
// with '#' are ignored, surrounding whitespace is trimmed, and a single pair of
// surrounding single or double quotes is stripped from the value.
func LoadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}

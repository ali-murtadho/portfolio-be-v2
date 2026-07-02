package domain

import (
	"net/mail"
	"net/url"
	"strings"
	"time"
)

// IsValidHTTPURL reports whether s is a valid absolute URL with an http or
// https scheme. This shared validator is used for social-link URLs and
// certification credential URLs (Req 4.3, 10.2).
func IsValidHTTPURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// IsValidDateRange reports whether the optional end date is not before the
// start date. A nil end date denotes an open-ended (current) range and is
// always valid. This shared validator backs Experience and Education date
// ordering (Req 8.2, 9.2).
func IsValidDateRange(start time.Time, end *time.Time) bool {
	if end == nil {
		return true
	}
	return !end.Before(start)
}

// IsValidEmail reports whether s is a syntactically valid, single email address
// per RFC 5322 (net/mail). It rejects display-name forms and any surrounding
// whitespace so only a bare address is accepted. This shared validator backs
// contact-message sender email validation (Req 12.2).
func IsValidEmail(s string) bool {
	if s != strings.TrimSpace(s) {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil {
		return false
	}
	return addr.Address == s
}

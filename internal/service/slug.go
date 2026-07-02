package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// ExistsFn is a callback that reports whether a candidate slug already exists
// in the database. The Slug Service calls this to detect collisions.
type ExistsFn func(ctx context.Context, slug string) (bool, error)

// SlugService generates URL-safe unique slugs from titles (Req 5.2, 5.3, 11.2).
type SlugService struct{}

// NewSlugService constructs a SlugService.
func NewSlugService() *SlugService {
	return &SlugService{}
}

// nonAlphaNum matches any character that is not a lowercase ASCII letter or digit.
var nonAlphaNum = regexp.MustCompile(`[^a-z0-9]+`)

// Generate normalizes title to a URL-safe base slug and appends -2, -3, ...
// on collision until a unique slug is found.
func (s *SlugService) Generate(ctx context.Context, title string, exists ExistsFn) (string, error) {
	base := normalize(title)
	if base == "" {
		base = "untitled"
	}

	// Try the base slug first.
	taken, err := exists(ctx, base)
	if err != nil {
		return "", err
	}
	if !taken {
		return base, nil
	}

	// Append numeric suffix until unique.
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d", base, i)
		taken, err = exists(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
}

// normalize converts a title string into a URL-safe slug base:
// 1. NFC-normalize and lowercase
// 2. Replace non-alphanumeric runs with a single hyphen
// 3. Trim leading/trailing hyphens
func normalize(title string) string {
	// NFC normalization to handle composed unicode.
	s := norm.NFC.String(title)

	// Lowercase.
	s = strings.ToLower(s)

	// Strip characters that aren't letters or digits, treating them as separators.
	var buf strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			buf.WriteRune(r)
		} else {
			buf.WriteRune(' ')
		}
	}
	s = buf.String()

	// Collapse remaining non-alphanum runs (spaces) into single hyphens.
	s = nonAlphaNum.ReplaceAllString(s, "-")

	// Trim edges.
	s = strings.Trim(s, "-")

	return s
}

package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims holds the meaningful fields extracted from a verified JWT. It is stored
// in the request context by the auth middleware so downstream handlers can
// identify the authenticated admin.
type Claims struct {
	AdminID   string
	IssuedAt  time.Time
	ExpiresAt time.Time
}

// JWTService handles token issuance, verification, and refresh using HS256
// signing (Req 2.4, 2.5, 2.7, 2.8).
type JWTService struct {
	secret []byte
	ttl    time.Duration
}

// NewJWTService creates a JWTService with the given signing secret and token
// lifetime. The TTL is already capped at 24h by the config layer.
func NewJWTService(secret string, ttl time.Duration) *JWTService {
	return &JWTService{
		secret: []byte(secret),
		ttl:    ttl,
	}
}

// IssueToken creates a signed HS256 JWT for the given admin ID with sub=adminID,
// iat=now, and exp=iat+ttl (Req 2.4).
func (s *JWTService) IssueToken(adminID string) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   adminID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// VerifyToken validates the token's signature against the configured secret and
// checks that it has not expired (Req 2.5, 2.6, 2.8). On success it returns
// the extracted Claims.
func (s *JWTService) VerifyToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}

	reg, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	claims := &Claims{
		AdminID: reg.Subject,
	}
	if reg.IssuedAt != nil {
		claims.IssuedAt = reg.IssuedAt.Time
	}
	if reg.ExpiresAt != nil {
		claims.ExpiresAt = reg.ExpiresAt.Time
	}
	return claims, nil
}

// Refresh verifies the given token and, if valid, issues a new token with a
// renewed expiry for the same admin (Req 2.7).
func (s *JWTService) Refresh(tokenString string) (string, error) {
	claims, err := s.VerifyToken(tokenString)
	if err != nil {
		return "", err
	}
	return s.IssueToken(claims.AdminID)
}

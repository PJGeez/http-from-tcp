// Package auth validates signed bearer tokens and enforces gateway roles.
package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const UserIDHeader = "X-Authenticated-User-ID"

type Claims struct {
	Roles []string `json:"roles"`
	jwt.RegisteredClaims
}

type Validator struct{ secret []byte }

func NewValidator(secret string) (*Validator, error) {
	if len(secret) < 32 {
		return nil, errors.New("AUTH_JWT_SECRET must be at least 32 bytes")
	}
	return &Validator{secret: []byte(secret)}, nil
}

func (v *Validator) Parse(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return v.secret, nil
	})
	if err != nil || !token.Valid || claims.Subject == "" {
		return nil, errors.New("invalid access token")
	}
	return claims, nil
}

func (v *Validator) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization := r.Header.Get("Authorization")
		if !strings.HasPrefix(authorization, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "authentication_required")
			return
		}
		claims, err := v.Parse(strings.TrimPrefix(authorization, "Bearer "))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid_access_token")
			return
		}
		r.Header.Set(UserIDHeader, claims.Subject)
		r.Header.Set("X-Authenticated-Roles", strings.Join(claims.Roles, ","))
		next.ServeHTTP(w, r)
	})
}

func (v *Validator) RequireRoles(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return v.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for _, role := range strings.Split(r.Header.Get("X-Authenticated-Roles"), ",") {
				if _, ok := allowed[role]; ok {
					next.ServeHTTP(w, r)
					return
				}
			}
			writeError(w, http.StatusForbidden, "insufficient_role")
		}))
	}
}

func (v *Validator) IssueForDevelopment(userID string, roles []string, ttl time.Duration) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{Roles: roles, RegisteredClaims: jwt.RegisteredClaims{
		Subject: userID, IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
	}}).SignedString(v.secret)
}

func writeError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":"` + code + `"}`))
}

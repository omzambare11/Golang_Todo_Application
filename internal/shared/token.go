package shared

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"
)

const (
	tokenLife     = time.Hour
	valkeyTimeout = 2 * time.Second
)

// Tokens creates and checks login tokens (JWT).
// Logged-out tokens are kept in Valkey until they expire.
type Tokens struct {
	secret []byte
	valkey valkey.Client
}

// NewTokens needs the same secret in both services.
func NewTokens(secret string, client valkey.Client) (*Tokens, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must have at least 32 characters")
	}
	return &Tokens{secret: []byte(secret), valkey: client}, nil
}

// Create makes a new token for the user.
func (t *Tokens) Create(userID string) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ID:        uuid.NewString(),
		Subject:   userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenLife)),
	}).SignedString(t.secret)
}

// Check returns the token data if the token is valid and not logged out.
func (t *Tokens) Check(ctx context.Context, token string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (interface{}, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return nil, fmt.Errorf("%w: invalid token", ErrUnauthorized)
	}

	ctx, cancel := context.WithTimeout(ctx, valkeyTimeout)
	defer cancel()
	count, err := t.valkey.Do(ctx, t.valkey.B().Exists().Key(logoutKey(claims.ID)).Build()).AsInt64()
	if err != nil {
		return nil, fmt.Errorf("check logged-out token: %w", err)
	}
	if count > 0 {
		return nil, fmt.Errorf("%w: token is logged out", ErrUnauthorized)
	}
	return claims, nil
}

// Logout blocks the token for the rest of its life.
func (t *Tokens) Logout(ctx context.Context, claims *jwt.RegisteredClaims) error {
	ctx, cancel := context.WithTimeout(ctx, valkeyTimeout)
	defer cancel()
	return t.valkey.Do(ctx, t.valkey.B().Set().Key(logoutKey(claims.ID)).Value("1").
		Px(time.Until(claims.ExpiresAt.Time)+time.Second).Build()).Error()
}

func logoutKey(tokenID string) string { return "logout:" + tokenID }

type claimsKey struct{}

// RequireLogin lets the request pass only with a valid token.
func (t *Tokens) RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			encodeError(r.Context(), fmt.Errorf("%w: token is missing", ErrUnauthorized), w)
			return
		}
		claims, err := t.Check(r.Context(), token)
		if err != nil {
			encodeError(r.Context(), err, w)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, claims)))
	})
}

// Claims returns the token data of the logged-in user. Use it only behind RequireLogin.
func Claims(ctx context.Context) *jwt.RegisteredClaims {
	return ctx.Value(claimsKey{}).(*jwt.RegisteredClaims)
}

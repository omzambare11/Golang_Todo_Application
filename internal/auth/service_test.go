package auth

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

func newTestService(t *testing.T) (Service, *shared.Tokens) {
	t.Helper()
	db, err := shared.OpenDB(filepath.Join(t.TempDir(), "auth.db"), Schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	client, err := shared.OpenValkey(miniredis.RunT(t).Addr())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)

	tokens, err := shared.NewTokens(strings.Repeat("s", 32), client)
	if err != nil {
		t.Fatal(err)
	}
	return NewService(NewRepository(db), tokens), tokens
}

func TestRegisterHashesPassword(t *testing.T) {
	s, _ := newTestService(t)
	user, err := s.Register(context.Background(), " Om@Example.com ", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "om@example.com" {
		t.Errorf("email should be cleaned, got %q", user.Email)
	}
	if user.PasswordHash == "" || strings.Contains(user.PasswordHash, "password123") {
		t.Error("password should be hashed")
	}
}

func TestRegisterErrors(t *testing.T) {
	s, _ := newTestService(t)
	ctx := context.Background()
	if _, err := s.Register(ctx, "used@example.com", "password123"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name, email, password string
		want                  error
	}{
		{"empty email", "", "password123", shared.ErrInvalidInput},
		{"wrong email", "abc", "password123", shared.ErrInvalidInput},
		{"short password", "a@example.com", "1234567", shared.ErrInvalidInput},
		{"long password", "a@example.com", strings.Repeat("a", 73), shared.ErrInvalidInput},
		{"used email", "USED@example.com", "password123", shared.ErrConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.Register(ctx, tt.email, tt.password); !errors.Is(err, tt.want) {
				t.Errorf("want %v, got %v", tt.want, err)
			}
		})
	}
}

func TestLoginAndLogout(t *testing.T) {
	s, tokens := newTestService(t)
	ctx := context.Background()
	user, err := s.Register(ctx, "om@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.Login(ctx, "om@example.com", "wrong-password"); !errors.Is(err, shared.ErrUnauthorized) {
		t.Errorf("wrong password: got %v", err)
	}

	token, err := s.Login(ctx, "om@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := tokens.Check(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != user.ID {
		t.Errorf("token has user %q, want %q", claims.Subject, user.ID)
	}

	if err := s.Logout(ctx, claims); err != nil {
		t.Fatal(err)
	}
	if _, err := tokens.Check(ctx, token); !errors.Is(err, shared.ErrUnauthorized) {
		t.Errorf("token should not work after logout, got %v", err)
	}
}

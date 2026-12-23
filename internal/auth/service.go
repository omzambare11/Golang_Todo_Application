package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

// Service has the business rules for accounts.
type Service interface {
	Register(ctx context.Context, email, password string) (User, error)
	Login(ctx context.Context, email, password string) (token string, err error)
	Me(ctx context.Context, userID string) (User, error)
	Logout(ctx context.Context, claims *jwt.RegisteredClaims) error
}

type service struct {
	repo   Repository
	tokens *shared.Tokens
}

// NewService creates the auth service.
func NewService(repo Repository, tokens *shared.Tokens) Service {
	return &service{repo: repo, tokens: tokens}
}

func (s *service) Register(ctx context.Context, email, password string) (User, error) {
	email = cleanEmail(email)
	if address, err := mail.ParseAddress(email); err != nil || address.Address != email {
		return User{}, fmt.Errorf("%w: email is not valid", shared.ErrInvalidInput)
	}
	if len(password) < 8 || len(password) > 72 { // bcrypt reads only 72 bytes
		return User{}, fmt.Errorf("%w: password must have 8 to 72 characters", shared.ErrInvalidInput)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	user := User{ID: uuid.NewString(), Email: email, PasswordHash: string(hash)}
	if err := s.repo.Create(ctx, user); err != nil {
		return User{}, fmt.Errorf("email: %w", err)
	}
	return user, nil
}

func (s *service) Login(ctx context.Context, email, password string) (string, error) {
	// Same message in both cases, so nobody can find out which emails exist.
	wrong := fmt.Errorf("%w: wrong email or password", shared.ErrUnauthorized)

	user, err := s.repo.FindByEmail(ctx, cleanEmail(email))
	if errors.Is(err, shared.ErrNotFound) {
		return "", wrong
	}
	if err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", wrong
	}
	return s.tokens.Create(user.ID)
}

func (s *service) Me(ctx context.Context, userID string) (User, error) {
	return s.repo.FindByID(ctx, userID)
}

func (s *service) Logout(ctx context.Context, claims *jwt.RegisteredClaims) error {
	return s.tokens.Logout(ctx, claims)
}

func cleanEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

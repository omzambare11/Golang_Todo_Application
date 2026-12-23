// Package auth is the auth service: register, login, me and logout.
package auth

import (
	"context"
	"database/sql"
	"errors"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

// Schema creates the users table.
const Schema = `CREATE TABLE IF NOT EXISTS users (
	id            TEXT PRIMARY KEY,
	email         TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL
)`

// User is one account.
type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"` // never sent to the client
}

// Repository saves and reads users.
type Repository interface {
	Create(ctx context.Context, user User) error
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, id string) (User, error)
}

type sqliteRepository struct{ db *sql.DB }

// NewRepository saves users in SQLite.
func NewRepository(db *sql.DB) Repository { return &sqliteRepository{db: db} }

func (r *sqliteRepository) Create(ctx context.Context, u User) error {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash) VALUES (?, ?, ?) ON CONFLICT (email) DO NOTHING`,
		u.ID, u.Email, u.PasswordHash)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil {
		return err
	} else if count == 0 {
		return shared.ErrConflict
	}
	return nil
}

func (r *sqliteRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(r.db.QueryRowContext(ctx, `SELECT id, email, password_hash FROM users WHERE email = ?`, email))
}

func (r *sqliteRepository) FindByID(ctx context.Context, id string) (User, error) {
	return scanUser(r.db.QueryRowContext(ctx, `SELECT id, email, password_hash FROM users WHERE id = ?`, id))
}

func scanUser(row *sql.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, shared.ErrNotFound
	}
	return u, err
}

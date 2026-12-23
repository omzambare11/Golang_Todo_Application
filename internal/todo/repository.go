// Package todo is the todo service. Every todo belongs to one user.
package todo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

// Schema creates the todos table. Times are saved as unix seconds.
const Schema = `CREATE TABLE IF NOT EXISTS todos (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id     TEXT NOT NULL,
	title       TEXT NOT NULL,
	description TEXT NOT NULL,
	completed   BOOLEAN NOT NULL DEFAULT FALSE,
	due_date    INTEGER,
	created_at  INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_todos_user ON todos (user_id);`

const columns = `id, title, description, completed, due_date, created_at`

// Todo is one task.
type Todo struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Completed   bool       `json:"completed"`
	DueDate     *time.Time `json:"dueDate,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// Changes has the new values for an update. nil means "do not change".
type Changes struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Completed   *bool      `json:"completed"`
	DueDate     *time.Time `json:"dueDate"`
}

// Repository saves and reads todos.
type Repository interface {
	Create(ctx context.Context, userID string, todo Todo) (Todo, error)
	List(ctx context.Context, userID string) ([]Todo, error)
	Get(ctx context.Context, userID string, id int64) (Todo, error)
	Update(ctx context.Context, userID string, id int64, changes Changes) (Todo, error)
	Delete(ctx context.Context, userID string, id int64) error
}

type sqliteRepository struct{ db *sql.DB }

// NewRepository saves todos in SQLite.
func NewRepository(db *sql.DB) Repository { return &sqliteRepository{db: db} }

func (r *sqliteRepository) Create(ctx context.Context, userID string, t Todo) (Todo, error) {
	return scanTodo(r.db.QueryRowContext(ctx,
		`INSERT INTO todos (user_id, title, description, due_date, created_at)
		 VALUES (?, ?, ?, ?, ?) RETURNING `+columns,
		userID, t.Title, t.Description, unixOrNil(t.DueDate), time.Now().Unix()))
}

func (r *sqliteRepository) List(ctx context.Context, userID string) ([]Todo, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+columns+` FROM todos WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := []Todo{} // not nil, so the JSON is [] and not null
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, rows.Err()
}

func (r *sqliteRepository) Get(ctx context.Context, userID string, id int64) (Todo, error) {
	return scanTodo(r.db.QueryRowContext(ctx,
		`SELECT `+columns+` FROM todos WHERE id = ? AND user_id = ?`, id, userID))
}

func (r *sqliteRepository) Update(ctx context.Context, userID string, id int64, c Changes) (Todo, error) {
	// COALESCE keeps the old value when the new one is NULL.
	return scanTodo(r.db.QueryRowContext(ctx,
		`UPDATE todos SET
			title       = COALESCE(?, title),
			description = COALESCE(?, description),
			completed   = COALESCE(?, completed),
			due_date    = COALESCE(?, due_date)
		 WHERE id = ? AND user_id = ? RETURNING `+columns,
		c.Title, c.Description, c.Completed, unixOrNil(c.DueDate), id, userID))
}

func (r *sqliteRepository) Delete(ctx context.Context, userID string, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM todos WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil {
		return err
	} else if count == 0 {
		return errTodoNotFound
	}
	return nil
}

var errTodoNotFound = fmt.Errorf("todo %w", shared.ErrNotFound)

// scanTodo reads one row. Both *sql.Row and *sql.Rows have Scan.
func scanTodo(row interface{ Scan(...any) error }) (Todo, error) {
	var (
		t       Todo
		due     sql.NullInt64
		created int64
	)
	err := row.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &due, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, errTodoNotFound
	}
	if err != nil {
		return Todo{}, err
	}
	if due.Valid {
		d := time.Unix(due.Int64, 0).UTC()
		t.DueDate = &d
	}
	t.CreatedAt = time.Unix(created, 0).UTC()
	return t, nil
}

func unixOrNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Unix()
}

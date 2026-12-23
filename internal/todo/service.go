package todo

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

const maxTitleLength = 100

// Service has the business rules for todos.
type Service interface {
	Create(ctx context.Context, userID, title, description string, dueDate *time.Time) (Todo, error)
	List(ctx context.Context, userID string) ([]Todo, error)
	Get(ctx context.Context, userID string, id int64) (Todo, error)
	Update(ctx context.Context, userID string, id int64, changes Changes) (Todo, error)
	Delete(ctx context.Context, userID string, id int64) error
}

type service struct{ repo Repository }

// NewService creates the todo service.
func NewService(repo Repository) Service { return &service{repo: repo} }

func (s *service) Create(ctx context.Context, userID, title, description string, dueDate *time.Time) (Todo, error) {
	title = strings.TrimSpace(title)
	if err := checkTitle(title); err != nil {
		return Todo{}, err
	}
	if err := checkDueDate(dueDate); err != nil {
		return Todo{}, err
	}
	return s.repo.Create(ctx, userID, Todo{Title: title, Description: description, DueDate: dueDate})
}

func (s *service) List(ctx context.Context, userID string) ([]Todo, error) {
	return s.repo.List(ctx, userID)
}

func (s *service) Get(ctx context.Context, userID string, id int64) (Todo, error) {
	return s.repo.Get(ctx, userID, id)
}

func (s *service) Update(ctx context.Context, userID string, id int64, c Changes) (Todo, error) {
	if c.Title != nil {
		title := strings.TrimSpace(*c.Title)
		if err := checkTitle(title); err != nil {
			return Todo{}, err
		}
		c.Title = &title
	}
	if err := checkDueDate(c.DueDate); err != nil {
		return Todo{}, err
	}
	return s.repo.Update(ctx, userID, id, c)
}

func (s *service) Delete(ctx context.Context, userID string, id int64) error {
	return s.repo.Delete(ctx, userID, id)
}

func checkTitle(title string) error {
	if title == "" {
		return fmt.Errorf("%w: title is required", shared.ErrInvalidInput)
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return fmt.Errorf("%w: title can have at most %d characters", shared.ErrInvalidInput, maxTitleLength)
	}
	return nil
}

func checkDueDate(dueDate *time.Time) error {
	if dueDate != nil && dueDate.Before(time.Now()) {
		return fmt.Errorf("%w: due date cannot be in the past", shared.ErrInvalidInput)
	}
	return nil
}

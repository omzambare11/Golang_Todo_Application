package todo

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kit/log"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

var ctx = context.Background()

func newTestService(t *testing.T) (Service, *miniredis.Miniredis) {
	t.Helper()
	db, err := shared.OpenDB(filepath.Join(t.TempDir(), "todo.db"), Schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	server := miniredis.RunT(t)
	client, err := shared.OpenValkey(server.Addr())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	return NewService(NewCachedRepository(NewRepository(db), client, log.NewNopLogger())), server
}

func mustCreate(t *testing.T, s Service, user, title string) Todo {
	t.Helper()
	todo, err := s.Create(ctx, user, title, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return todo
}

func TestCreateErrors(t *testing.T) {
	s, _ := newTestService(t)
	past := time.Now().Add(-time.Hour)
	tests := []struct {
		name, title string
		dueDate     *time.Time
	}{
		{"empty title", "", nil},
		{"only spaces", "   ", nil},
		{"long title", strings.Repeat("a", 101), nil},
		{"past due date", "Buy milk", &past},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.Create(ctx, "om", tt.title, "", tt.dueDate); !errors.Is(err, shared.ErrInvalidInput) {
				t.Errorf("want ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestTitleLimitCountsLettersNotBytes(t *testing.T) {
	s, _ := newTestService(t)
	mustCreate(t, s, "om", strings.Repeat("दू", 50)) // 100 characters, 300 bytes
}

func TestUpdateChangesOnlySentFields(t *testing.T) {
	s, _ := newTestService(t)
	todo, err := s.Create(ctx, "om", "Buy milk", "2 litres", nil)
	if err != nil {
		t.Fatal(err)
	}

	done, empty := true, ""
	updated, err := s.Update(ctx, "om", todo.ID, Changes{Completed: &done})
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Completed || updated.Title != "Buy milk" || updated.Description != "2 litres" {
		t.Errorf("wrong todo: %+v", updated)
	}

	updated, err = s.Update(ctx, "om", todo.ID, Changes{Description: &empty})
	if err != nil || updated.Description != "" {
		t.Errorf("description should be empty: %+v, %v", updated, err)
	}
}

func TestOtherUserCannotUseMyTodo(t *testing.T) {
	s, _ := newTestService(t)
	todo := mustCreate(t, s, "om", "Buy milk")
	done := true

	_, getErr := s.Get(ctx, "other", todo.ID)
	_, updateErr := s.Update(ctx, "other", todo.ID, Changes{Completed: &done})
	deleteErr := s.Delete(ctx, "other", todo.ID)
	for name, err := range map[string]error{"get": getErr, "update": updateErr, "delete": deleteErr} {
		if !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s: want ErrNotFound, got %v", name, err)
		}
	}
}

func TestListIsCachedAndClearedOnChange(t *testing.T) {
	s, server := newTestService(t)
	todo := mustCreate(t, s, "om", "Buy milk")
	key := cacheKey("om")
	done := true

	changes := map[string]func() error{
		"create": func() error { _, err := s.Create(ctx, "om", "Pay bill", "", nil); return err },
		"update": func() error { _, err := s.Update(ctx, "om", todo.ID, Changes{Completed: &done}); return err },
		"delete": func() error { return s.Delete(ctx, "om", todo.ID) },
	}
	for _, name := range []string{"create", "update", "delete"} {
		if _, err := s.List(ctx, "om"); err != nil {
			t.Fatal(err)
		}
		if !server.Exists(key) {
			t.Fatalf("list should be cached before %s", name)
		}
		if err := changes[name](); err != nil {
			t.Fatal(err)
		}
		if server.Exists(key) {
			t.Errorf("%s should clear the cache", name)
		}
	}
}

func TestListWorksWhenValkeyIsDown(t *testing.T) {
	s, server := newTestService(t)
	mustCreate(t, s, "om", "Buy milk")
	server.Close()

	todos, err := s.List(ctx, "om")
	if err != nil || len(todos) != 1 {
		t.Errorf("want 1 todo from SQLite, got %v, %v", todos, err)
	}
}

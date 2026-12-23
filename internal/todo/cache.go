package todo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-kit/log"
	"github.com/valkey-io/valkey-go"
)

const (
	cacheLife    = 30 * time.Second
	cacheTimeout = time.Second
)

// cachedRepository keeps each user's todo list in Valkey.
// Create, update and delete remove the saved list, so the next read is fresh.
// If Valkey has a problem, we just use SQLite.
type cachedRepository struct {
	Repository // Get is used as it is
	valkey     valkey.Client
	logger     log.Logger
}

// NewCachedRepository adds a Valkey cache in front of another repository.
func NewCachedRepository(repo Repository, client valkey.Client, logger log.Logger) Repository {
	return &cachedRepository{Repository: repo, valkey: client, logger: logger}
}

func (r *cachedRepository) List(ctx context.Context, userID string) ([]Todo, error) {
	if todos, ok := r.read(ctx, userID); ok {
		return todos, nil
	}
	todos, err := r.Repository.List(ctx, userID)
	if err == nil {
		r.save(ctx, userID, todos)
	}
	return todos, err
}

func (r *cachedRepository) Create(ctx context.Context, userID string, t Todo) (Todo, error) {
	created, err := r.Repository.Create(ctx, userID, t)
	if err == nil {
		r.clear(ctx, userID)
	}
	return created, err
}

func (r *cachedRepository) Update(ctx context.Context, userID string, id int64, c Changes) (Todo, error) {
	updated, err := r.Repository.Update(ctx, userID, id, c)
	if err == nil {
		r.clear(ctx, userID)
	}
	return updated, err
}

func (r *cachedRepository) Delete(ctx context.Context, userID string, id int64) error {
	err := r.Repository.Delete(ctx, userID, id)
	if err == nil {
		r.clear(ctx, userID)
	}
	return err
}

func (r *cachedRepository) read(ctx context.Context, userID string) ([]Todo, bool) {
	ctx, cancel := context.WithTimeout(ctx, cacheTimeout)
	defer cancel()
	data, err := r.valkey.Do(ctx, r.valkey.B().Get().Key(cacheKey(userID)).Build()).AsBytes()
	if err != nil {
		if !valkey.IsValkeyNil(err) { // nil only means "not in the cache"
			_ = r.logger.Log("msg", "cache read failed", "error", err)
		}
		return nil, false
	}
	var todos []Todo
	return todos, json.Unmarshal(data, &todos) == nil
}

func (r *cachedRepository) save(ctx context.Context, userID string, todos []Todo) {
	data, err := json.Marshal(todos)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, cacheTimeout)
	defer cancel()
	err = r.valkey.Do(ctx, r.valkey.B().Set().Key(cacheKey(userID)).Value(string(data)).Ex(cacheLife).Build()).Error()
	if err != nil {
		_ = r.logger.Log("msg", "cache save failed", "error", err)
	}
}

func (r *cachedRepository) clear(ctx context.Context, userID string) {
	// The data has changed already, so clear even if the client has gone away.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cacheTimeout)
	defer cancel()
	if err := r.valkey.Do(ctx, r.valkey.B().Del().Key(cacheKey(userID)).Build()).Error(); err != nil {
		_ = r.logger.Log("msg", "cache clear failed", "error", err)
	}
}

func cacheKey(userID string) string { return "todos:" + userID }

// Command todo starts the todo service.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-kit/log"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
	"github.com/omzambare11/Golang_Todo_Application/internal/todo"
)

func main() {
	logger := log.NewLogfmtLogger(log.NewSyncWriter(os.Stderr))
	logger = log.With(logger, "ts", log.DefaultTimestampUTC, "service", "todo")

	if err := run(logger); err != nil {
		_ = logger.Log("error", err)
		os.Exit(1)
	}
}

func run(logger log.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := shared.OpenDB(shared.Env("DB_PATH", "data/todo.db"), todo.Schema)
	if err != nil {
		return err
	}
	defer db.Close()

	valkey, err := shared.OpenValkey(shared.Env("VALKEY_ADDR", "localhost:6379"))
	if err != nil {
		return err
	}
	defer valkey.Close()

	tokens, err := shared.NewTokens(os.Getenv("JWT_SECRET"), valkey)
	if err != nil {
		return err
	}

	repo := todo.NewCachedRepository(todo.NewRepository(db), valkey, logger)
	handler := todo.NewHTTPHandler(todo.NewService(repo), tokens, logger)

	addr := shared.Env("HTTP_ADDR", ":8082")
	_ = logger.Log("msg", "started", "addr", addr)
	return shared.Serve(ctx, addr, handler)
}

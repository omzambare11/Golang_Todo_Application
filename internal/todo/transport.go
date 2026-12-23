package todo

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-kit/log"

	"github.com/omzambare11/Golang_Todo_Application/api"
	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

// NewHTTPHandler connects each URL to its endpoint. Every todo URL needs a login.
func NewHTTPHandler(s Service, tokens *shared.Tokens, logger log.Logger) http.Handler {
	todos := http.NewServeMux()
	todos.Handle("POST /todos", shared.NewHandler(makeCreateEndpoint(s), decodeCreate, http.StatusCreated, logger))
	todos.Handle("GET /todos", shared.NewHandler(makeListEndpoint(s), shared.NoBody, http.StatusOK, logger))
	todos.Handle("GET /todos/{id}", shared.NewHandler(makeGetEndpoint(s), decodeID, http.StatusOK, logger))
	todos.Handle("PATCH /todos/{id}", shared.NewHandler(makeUpdateEndpoint(s), decodeUpdate, http.StatusOK, logger))
	todos.Handle("DELETE /todos/{id}", shared.NewHandler(makeDeleteEndpoint(s), decodeID, http.StatusNoContent, logger))

	mux := http.NewServeMux()
	mux.Handle("/todos", tokens.RequireLogin(todos))
	mux.Handle("/todos/", tokens.RequireLogin(todos))
	shared.AddHealth(mux)
	api.AddDocs(mux, "Todo API", "/docs/todo/", api.TodoSpec)
	return mux
}

func decodeCreate(_ context.Context, r *http.Request) (interface{}, error) {
	var req createRequest
	err := shared.ReadJSON(r, &req)
	return req, err
}

func decodeID(_ context.Context, r *http.Request) (interface{}, error) {
	id, err := readID(r)
	return idRequest{ID: id}, err
}

func decodeUpdate(_ context.Context, r *http.Request) (interface{}, error) {
	id, err := readID(r)
	if err != nil {
		return nil, err
	}
	req := updateRequest{ID: id}
	err = shared.ReadJSON(r, &req.Changes)
	return req, err
}

func readID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: id must be a number", shared.ErrInvalidInput)
	}
	return id, nil
}

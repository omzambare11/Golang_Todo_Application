package todo

import (
	"context"
	"time"

	"github.com/go-kit/kit/endpoint"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

type createRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueDate     *time.Time `json:"dueDate"`
}

type idRequest struct{ ID int64 }

type updateRequest struct {
	ID      int64
	Changes Changes
}

func makeCreateEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(createRequest)
		return s.Create(ctx, userID(ctx), req.Title, req.Description, req.DueDate)
	}
}

func makeListEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, _ interface{}) (interface{}, error) {
		return s.List(ctx, userID(ctx))
	}
}

func makeGetEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.Get(ctx, userID(ctx), request.(idRequest).ID)
	}
}

func makeUpdateEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(updateRequest)
		return s.Update(ctx, userID(ctx), req.ID, req.Changes)
	}
}

func makeDeleteEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.Delete(ctx, userID(ctx), request.(idRequest).ID)
	}
}

func userID(ctx context.Context) string { return shared.Claims(ctx).Subject }

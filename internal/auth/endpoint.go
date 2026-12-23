package auth

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

func makeRegisterEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(credentials)
		return s.Register(ctx, req.Email, req.Password)
	}
}

func makeLoginEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(credentials)
		token, err := s.Login(ctx, req.Email, req.Password)
		return loginResponse{Token: token}, err
	}
}

func makeMeEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, _ interface{}) (interface{}, error) {
		return s.Me(ctx, shared.Claims(ctx).Subject)
	}
}

func makeLogoutEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, _ interface{}) (interface{}, error) {
		return nil, s.Logout(ctx, shared.Claims(ctx))
	}
}

package auth

import (
	"context"
	"net/http"

	"github.com/go-kit/log"

	"github.com/omzambare11/Golang_Todo_Application/api"
	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
)

// NewHTTPHandler connects each URL to its endpoint.
func NewHTTPHandler(s Service, tokens *shared.Tokens, logger log.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /auth/register", shared.NewHandler(makeRegisterEndpoint(s), decodeCredentials, http.StatusCreated, logger))
	mux.Handle("POST /auth/login", shared.NewHandler(makeLoginEndpoint(s), decodeCredentials, http.StatusOK, logger))
	mux.Handle("GET /auth/me", tokens.RequireLogin(shared.NewHandler(makeMeEndpoint(s), shared.NoBody, http.StatusOK, logger)))
	mux.Handle("POST /auth/logout", tokens.RequireLogin(shared.NewHandler(makeLogoutEndpoint(s), shared.NoBody, http.StatusNoContent, logger)))

	shared.AddHealth(mux)
	api.AddDocs(mux, "Auth API", "/docs/auth/", api.AuthSpec)
	return mux
}

func decodeCredentials(_ context.Context, r *http.Request) (interface{}, error) {
	var req credentials
	err := shared.ReadJSON(r, &req)
	return req, err
}

package shared

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-kit/kit/endpoint"
	"github.com/go-kit/kit/transport"
	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
)

const maxBodySize = 1 << 20 // 1 MB

// NewHandler makes an HTTP handler from a go-kit endpoint.
// status is the code sent when everything is fine.
func NewHandler(e endpoint.Endpoint, decode httptransport.DecodeRequestFunc, status int, logger log.Logger) http.Handler {
	encode := func(_ context.Context, w http.ResponseWriter, response interface{}) error {
		if status == http.StatusNoContent {
			w.WriteHeader(status)
			return nil
		}
		return writeJSON(w, status, response)
	}
	return httptransport.NewServer(e, decode, encode,
		httptransport.ServerErrorEncoder(encodeError),
		httptransport.ServerErrorHandler(transport.NewLogErrorHandler(logger)),
	)
}

// NoBody is the decoder for requests without a body.
func NoBody(context.Context, *http.Request) (interface{}, error) { return nil, nil }

// ReadJSON reads the request body into target.
func ReadJSON(r *http.Request, target interface{}) error {
	body := http.MaxBytesReader(nil, r.Body, maxBodySize)
	if err := json.NewDecoder(body).Decode(target); err != nil {
		return fmt.Errorf("%w: body is not valid JSON for this request", ErrInvalidInput)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	status, message := http.StatusInternalServerError, "something went wrong"
	switch {
	case errors.Is(err, ErrInvalidInput):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, ErrUnauthorized):
		status, message = http.StatusUnauthorized, err.Error()
	case errors.Is(err, ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, ErrConflict):
		status, message = http.StatusConflict, err.Error()
	}
	_ = writeJSON(w, status, map[string]string{"error": message})
}

// AddHealth adds the URL that Kubernetes uses to check the service.
func AddHealth(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
}

// Serve runs the server until ctx is cancelled, then stops it cleanly.
func Serve(ctx context.Context, addr string, handler http.Handler) error {
	server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(stopCtx)
	}
}

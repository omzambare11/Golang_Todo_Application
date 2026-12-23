// Package api holds the swagger files and serves them with Swagger UI.
package api

import (
	_ "embed"
	"net/http"

	"github.com/swaggest/swgui/v5emb"
)

//go:embed auth.yaml
var AuthSpec []byte

//go:embed todo.yaml
var TodoSpec []byte

// AddDocs serves Swagger UI at path, for example "/docs/auth/".
func AddDocs(mux *http.ServeMux, title, path string, spec []byte) {
	mux.Handle("GET "+path, v5emb.New(title, path+"openapi.yaml", path))
	mux.HandleFunc("GET "+path+"openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(spec)
	})
}

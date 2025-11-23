package search

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts search endpoints under /api/search.
func RegisterRoutes(r chi.Router) {
	r.Get("/users", searchUsers)
}

func searchUsers(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}

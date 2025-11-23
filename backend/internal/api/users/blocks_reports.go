package users

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RegisterBlockRoutes mounts block endpoints under /api/blocks.
func RegisterBlockRoutes(r chi.Router) {
	r.Post("/", createBlock)
	r.Delete("/{blockedUserId}", deleteBlock)
}

// RegisterReportRoutes mounts report endpoints under /api/reports.
func RegisterReportRoutes(r chi.Router) {
	r.Post("/", createReport)
}

func createBlock(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func deleteBlock(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func createReport(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}

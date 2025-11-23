package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts admin endpoints under /api/admin.
func RegisterRoutes(r chi.Router) {
	r.Get("/users", listUsers)
	r.Get("/users/{id}", getUser)
	r.Patch("/users/{id}", updateUser)

	r.Get("/reports", listReports)
	r.Patch("/reports/{id}", updateReport)

	r.Get("/rooms/{slug}/messages", listRoomMessages)
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func getUser(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func updateUser(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func listReports(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func updateReport(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func listRoomMessages(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}

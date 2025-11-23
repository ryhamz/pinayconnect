package conversations

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts conversation endpoints under /api/conversations.
func RegisterRoutes(r chi.Router) {
	r.Get("/", listConversations)
	r.Get("/{id}/messages", listMessages)
	r.Post("/", createConversation)
	r.Post("/{id}/messages", sendMessage)
}

func listConversations(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func listMessages(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func createConversation(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func sendMessage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}

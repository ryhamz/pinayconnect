package rooms

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts chat room endpoints under /api/rooms.
func RegisterRoutes(r chi.Router) {
	r.Get("/", listRooms)
	r.Get("/{slug}/messages", listRoomMessages)
	r.Post("/{slug}/messages", postRoomMessage)
}

func listRooms(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func listRoomMessages(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func postRoomMessage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}

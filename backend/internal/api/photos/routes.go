package photos

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts photo endpoints under /api/photos.
func RegisterRoutes(r chi.Router) {
	r.Post("/presign-upload", presignUpload)
	r.Post("/", createPhoto)
	r.Patch("/{photoId}", updatePhoto)
	r.Delete("/{photoId}", deletePhoto)
}

func presignUpload(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func createPhoto(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func updatePhoto(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func deletePhoto(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}

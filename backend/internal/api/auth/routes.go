package auth

import (
	"github.com/go-chi/chi/v5"

	"github.com/your-org/pinayconnect/backend/internal/config"
)

// RegisterRoutes mounts auth endpoints.
func RegisterRoutes(r chi.Router, cfg config.Config) {
	handler := &Handler{Cfg: cfg}
	r.Post("/signup", handler.signup)
	r.Post("/login", handler.login)
	r.Post("/oauth/google", handler.oauthGoogle)
	r.Post("/oauth/facebook", oauthFacebook)
	r.Post("/logout", logout)
	r.Post("/verify-email", verifyEmail)
	r.Post("/forgot-password", forgotPassword)
	r.Post("/reset-password", resetPassword)
}

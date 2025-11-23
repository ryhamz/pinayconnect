package billing

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/your-org/pinayconnect/backend/internal/config"
)

// RegisterRoutes mounts authenticated billing endpoints under /api/billing.
func RegisterRoutes(r chi.Router, cfg config.Config) {
	r.Post("/create-checkout-session", createCheckoutSession(cfg))
	r.Get("/me", getBillingMe(cfg))
	r.Post("/cancel", cancelSubscription(cfg))
}

// WebhookHandler handles Stripe webhooks (no auth).
func WebhookHandler(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented) // TODO: verify signature, process events
	}
}

func createCheckoutSession(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented) // TODO
	}
}

func getBillingMe(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented) // TODO
	}
}

func cancelSubscription(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented) // TODO
	}
}

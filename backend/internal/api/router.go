package api

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	apiAdmin "github.com/your-org/pinayconnect/backend/internal/api/admin"
	apiAuth "github.com/your-org/pinayconnect/backend/internal/api/auth"
	apiBilling "github.com/your-org/pinayconnect/backend/internal/api/billing"
	apiConversations "github.com/your-org/pinayconnect/backend/internal/api/conversations"
	apiPhotos "github.com/your-org/pinayconnect/backend/internal/api/photos"
	apiRooms "github.com/your-org/pinayconnect/backend/internal/api/rooms"
	apiSearch "github.com/your-org/pinayconnect/backend/internal/api/search"
	apiUsers "github.com/your-org/pinayconnect/backend/internal/api/users"
	"github.com/your-org/pinayconnect/backend/internal/config"
	"github.com/your-org/pinayconnect/backend/internal/middleware/authmw"
	"github.com/your-org/pinayconnect/backend/internal/middleware/corsmw"
	"github.com/your-org/pinayconnect/backend/internal/middleware/dbctx"
	"github.com/your-org/pinayconnect/backend/internal/middleware/ratelimitmw"
)

// NewRouter wires the top-level Chi router with middleware and route groups.
func NewRouter(cfg config.Config, db *sql.DB) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(ratelimitmw.DefaultLimiter())
	r.Use(corsmw.New(cfg.AllowedOrigins))
	r.Use(dbctx.Inject(db))

	r.Get("/api/health", HealthHandler)
	r.Get("/api/health/db", HealthDBHandler(db))

	// Public auth routes
	r.Route("/api/auth", func(r chi.Router) {
		apiAuth.RegisterRoutes(r, cfg)
	})

	// Authenticated routes
	r.Group(func(protected chi.Router) {
		protected.Use(authmw.JWT(cfg.JWTSecret))

		protected.Route("/api/users", apiUsers.RegisterRoutes)
		protected.Route("/api/photos", apiPhotos.RegisterRoutes)
		protected.Route("/api/search", apiSearch.RegisterRoutes)
		protected.Route("/api/conversations", apiConversations.RegisterRoutes)
		protected.Route("/api/rooms", apiRooms.RegisterRoutes)
		protected.Route("/api/billing", func(r chi.Router) {
			apiBilling.RegisterRoutes(r, cfg)
		})
		protected.Route("/api/blocks", apiUsers.RegisterBlockRoutes)
		protected.Route("/api/reports", apiUsers.RegisterReportRoutes)

		protected.Route("/api/admin", func(r chi.Router) {
			r.Use(authmw.AdminOnly)
			apiAdmin.RegisterRoutes(r)
		})
	})

	// Billing webhook (no auth, signature checked in handler)
	r.Post("/api/billing/webhook", apiBilling.WebhookHandler(cfg))

	// WebSocket endpoint to be handled in ws package
	// r.Get("/ws", ws.NewHub(cfg).HandleUpgrade()) // TODO: hook up when hub ready

	return r
}

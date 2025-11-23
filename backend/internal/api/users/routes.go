package users

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/your-org/pinayconnect/backend/internal/middleware/authmw"
	"github.com/your-org/pinayconnect/backend/internal/middleware/dbctx"
)

// RegisterRoutes mounts user routes under /api/users.
func RegisterRoutes(r chi.Router) {
	r.Get("/me", getMe)
	r.Patch("/me", patchMe)
	r.Get("/{id}", getByID)
}

func getMe(w http.ResponseWriter, r *http.Request) {
	db := dbctx.FromContext(r)
	if db == nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	userID, ok := authmw.UserIDFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ctx := r.Context()
	var resp struct {
		ID                 int64          `json:"id"`
		FirstName          string         `json:"firstName"`
		Email              string         `json:"email"`
		Gender             string         `json:"gender"`
		LookingFor         string         `json:"lookingFor"`
		Age                int            `json:"age"`
		CountryCode        string         `json:"countryCode"`
		Region             sql.NullString `json:"-"`
		IsEmailVerified    bool           `json:"isEmailVerified"`
		IsPremium          bool           `json:"isPremium"`
		SubscriptionStatus string         `json:"subscriptionStatus"`
		PremiumExpiresAt   *sql.NullTime  `json:"premiumExpiresAt"`
		LastSeenAt         *sql.NullTime  `json:"lastSeenAt"`
	}
	err := db.QueryRowContext(ctx, `SELECT id, first_name, email, gender, looking_for, age, country_code, region, is_email_verified, is_premium, subscription_status, premium_expires_at, last_seen_at FROM users WHERE id = $1`, userID).
		Scan(&resp.ID, &resp.FirstName, &resp.Email, &resp.Gender, &resp.LookingFor, &resp.Age, &resp.CountryCode, &resp.Region, &resp.IsEmailVerified, &resp.IsPremium, &resp.SubscriptionStatus, &resp.PremiumExpiresAt, &resp.LastSeenAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user_not_found"})
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"id":                 resp.ID,
		"firstName":          resp.FirstName,
		"email":              resp.Email,
		"gender":             resp.Gender,
		"lookingFor":         resp.LookingFor,
		"age":                resp.Age,
		"countryCode":        resp.CountryCode,
		"region":             nullString(resp.Region),
		"isEmailVerified":    resp.IsEmailVerified,
		"isPremium":          resp.IsPremium,
		"subscriptionStatus": resp.SubscriptionStatus,
		"premiumExpiresAt":   nullTime(resp.PremiumExpiresAt),
		"lastSeenAt":         nullTime(resp.LastSeenAt),
	}
	writeJSON(w, http.StatusOK, response)
}

func patchMe(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}
func getByID(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented) /* TODO */
}

func nullString(ns sql.NullString) interface{} {
	if ns.Valid {
		return ns.String
	}
	return nil
}

func nullTime(nt *sql.NullTime) interface{} {
	if nt != nil && nt.Valid {
		return nt.Time
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

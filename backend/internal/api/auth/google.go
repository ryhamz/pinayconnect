package auth

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"google.golang.org/api/idtoken"

	appauth "github.com/your-org/pinayconnect/backend/internal/auth"
	"github.com/your-org/pinayconnect/backend/internal/middleware/dbctx"
)

type googleRequest struct {
	IDToken string `json:"idToken"`
}

type googleClaims struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
}

func (h *Handler) oauthGoogle(w http.ResponseWriter, r *http.Request) {
	db := dbctx.FromContext(r)
	if db == nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	var req googleRequest
	if err := decodeJSON(r, &req); err != nil || req.IDToken == "" {
		log.Printf("google oauth decode error: %v", err)
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if h.Cfg.GoogleClientID == "" {
		http.Error(w, "google client id not configured", http.StatusInternalServerError)
		return
	}

	log.Printf("google oauth: received id token")
	payload, err := idtoken.Validate(r.Context(), req.IDToken, h.Cfg.GoogleClientID)
	if err != nil {
		log.Printf("google oauth validate error: %v", err)
		http.Error(w, "invalid google token", http.StatusUnauthorized)
		return
	}

	claims := googleClaims{
		Sub:           stringValue(payload.Claims["sub"]),
		Email:         strings.ToLower(stringValue(payload.Claims["email"])),
		EmailVerified: boolValue(payload.Claims["email_verified"]),
	}
	claims.Name = stringValue(payload.Claims["name"])

	if claims.Sub == "" || claims.Email == "" {
		log.Printf("google oauth missing sub/email in claims: %+v", payload.Claims)
		http.Error(w, "invalid google token", http.StatusUnauthorized)
		return
	}

	if !claims.EmailVerified {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error":   "email_not_verified",
			"message": "Google account email is not verified.",
		})
		return
	}

	log.Printf("google oauth claims: sub=%s email=%s verified=%v", claims.Sub, claims.Email, claims.EmailVerified)
	user, err := h.findOrCreateGoogleUser(r.Context(), db, claims)
	if err != nil {
		log.Printf("google oauth user error: %v", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	jwtToken, err := appauth.GenerateToken(user.ID, h.Cfg.JWTSecret, h.Cfg.JWTExpiry)
	if err != nil {
		log.Printf("google oauth jwt error: %v", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user":  user,
		"token": jwtToken,
	})
}

func (h *Handler) findOrCreateGoogleUser(ctx context.Context, db *sql.DB, claims googleClaims) (userResponse, error) {
	var user userResponse
	var userID int64

	// Check existing auth identity
	err := db.QueryRowContext(ctx, `SELECT user_id FROM auth_identities WHERE provider = 'google' AND provider_id = $1`, claims.Sub).Scan(&userID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return user, err
	}

	if userID == 0 {
		// Try match existing user by email
		err = db.QueryRowContext(ctx, `SELECT id FROM users WHERE email = $1`, claims.Email).Scan(&userID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return user, err
		}
		if userID == 0 {
			// Create new user with placeholder fields
			firstName := strings.TrimSpace(claims.Name)
			if firstName == "" {
				firstName = "Friend"
			} else {
				parts := strings.Fields(firstName)
				if len(parts) > 0 {
					firstName = parts[0]
				}
			}
			var region sql.NullString
			var premiumExpires sql.NullTime
			var lastSeen sql.NullTime
			err = db.QueryRowContext(ctx, `
INSERT INTO users (email, password_hash, first_name, gender, looking_for, age, country_code, region, is_email_verified, is_premium, subscription_status, premium_expires_at, last_seen_at, tos_accepted_at, is_admin)
VALUES ($1, NULL, $2, 'male', 'female', 25, 'US', NULL, true, false, 'none', NULL, NULL, $3, false)
RETURNING id, first_name, email, gender, looking_for, age, country_code, region, is_email_verified, is_premium, subscription_status, premium_expires_at, last_seen_at;
`, claims.Email, firstName, time.Now()).Scan(
				&user.ID,
				&user.FirstName,
				&user.Email,
				&user.Gender,
				&user.LookingFor,
				&user.Age,
				&user.CountryCode,
				&region,
				&user.IsEmailVerified,
				&user.IsPremium,
				&user.SubscriptionStatus,
				&premiumExpires,
				&lastSeen,
			)
			if err != nil {
				return user, err
			}
			if region.Valid {
				user.Region = region.String
			}
			if premiumExpires.Valid {
				user.PremiumExpiresAt = &premiumExpires.Time
			}
			if lastSeen.Valid {
				user.LastSeenAt = &lastSeen.Time
			}
			userID = user.ID
		}
		_, _ = db.ExecContext(ctx, `INSERT INTO auth_identities (user_id, provider, provider_id) VALUES ($1, 'google', $2) ON CONFLICT DO NOTHING`, userID, claims.Sub)
	}

	if user.ID == 0 {
		// Load user row
		var region sql.NullString
		var premiumExpires sql.NullTime
		var lastSeen sql.NullTime
		err = db.QueryRowContext(ctx, `SELECT id, first_name, email, gender, looking_for, age, country_code, region, is_email_verified, is_premium, subscription_status, premium_expires_at, last_seen_at FROM users WHERE id = $1`, userID).
			Scan(&user.ID, &user.FirstName, &user.Email, &user.Gender, &user.LookingFor, &user.Age, &user.CountryCode, &region, &user.IsEmailVerified, &user.IsPremium, &user.SubscriptionStatus, &premiumExpires, &lastSeen)
		if err != nil {
			return user, err
		}
		if region.Valid {
			user.Region = region.String
		}
		if premiumExpires.Valid {
			user.PremiumExpiresAt = &premiumExpires.Time
		}
		if lastSeen.Valid {
			user.LastSeenAt = &lastSeen.Time
		}
	}

	return user, nil
}

func stringValue(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func boolValue(v interface{}) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

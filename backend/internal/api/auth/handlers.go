package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	appauth "github.com/your-org/pinayconnect/backend/internal/auth"
	"github.com/your-org/pinayconnect/backend/internal/config"
	"github.com/your-org/pinayconnect/backend/internal/middleware/dbctx"
)

type Handler struct {
	Cfg config.Config
}

type signupRequest struct {
	FirstName     string `json:"firstName"`
	Gender        string `json:"gender"`
	LookingFor    string `json:"lookingFor"`
	Age           int    `json:"age"`
	Email         string `json:"email"`
	Password      string `json:"password"`
	CountryCode   string `json:"countryCode"`
	Region        string `json:"region"`
	TermsAccepted bool   `json:"termsAccepted"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID                 int64      `json:"id"`
	FirstName          string     `json:"firstName"`
	Email              string     `json:"email"`
	Gender             string     `json:"gender"`
	LookingFor         string     `json:"lookingFor"`
	Age                int        `json:"age"`
	CountryCode        string     `json:"countryCode"`
	Region             string     `json:"region"`
	IsEmailVerified    bool       `json:"isEmailVerified"`
	IsPremium          bool       `json:"isPremium"`
	SubscriptionStatus string     `json:"subscriptionStatus"`
	PremiumExpiresAt   *time.Time `json:"premiumExpiresAt"`
	LastSeenAt         *time.Time `json:"lastSeenAt,omitempty"`
}

func (h *Handler) signup(w http.ResponseWriter, r *http.Request) {
	db := dbctx.FromContext(r)
	if db == nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	var req signupRequest
	if err := decodeJSON(r, &req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	validation := validateSignup(req)
	if len(validation) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error":   "validation_error",
			"details": validation,
		})
		return
	}

	ctx := r.Context()
	// Check email uniqueness
	var exists int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM users WHERE email = $1`, req.Email).Scan(&exists)
	if err == nil {
		writeJSON(w, http.StatusConflict, map[string]interface{}{
			"error":   "email_in_use",
			"message": "An account with this email already exists.",
		})
		return
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	now := time.Now()
	var user userResponse
	insertQuery := `
INSERT INTO users (
	email, password_hash, first_name, gender, looking_for, age, country_code, region,
	is_email_verified, is_premium, subscription_status, premium_expires_at,
	last_seen_at, tos_accepted_at, is_admin
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,false,false,'none',NULL,NULL,$9,false)
RETURNING id, first_name, email, gender, looking_for, age, country_code, region, is_email_verified, is_premium, subscription_status, premium_expires_at, last_seen_at;
`
	err = db.QueryRowContext(ctx, insertQuery,
		strings.ToLower(req.Email),
		string(hashed),
		req.FirstName,
		req.Gender,
		req.LookingFor,
		req.Age,
		strings.ToUpper(req.CountryCode),
		req.Region,
		now,
	).Scan(
		&user.ID,
		&user.FirstName,
		&user.Email,
		&user.Gender,
		&user.LookingFor,
		&user.Age,
		&user.CountryCode,
		&user.Region,
		&user.IsEmailVerified,
		&user.IsPremium,
		&user.SubscriptionStatus,
		&user.PremiumExpiresAt,
		&user.LastSeenAt,
	)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	// Create email verification token
	token, err := randomToken()
	if err == nil {
		_, _ = db.ExecContext(ctx, `INSERT INTO email_verifications (user_id, token, expires_at) VALUES ($1, $2, $3)`,
			user.ID, token, now.Add(24*time.Hour))
		// TODO: send verification email with token
	}

	jwtToken, err := appauth.GenerateToken(user.ID, h.Cfg.JWTSecret, h.Cfg.JWTExpiry)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"user":  user,
		"token": jwtToken,
	})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	db := dbctx.FromContext(r)
	if db == nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		writeInvalidCreds(w)
		return
	}

	ctx := r.Context()
	var (
		id                 int64
		firstName          string
		email              string
		gender             string
		lookingFor         string
		age                int
		countryCode        string
		region             string
		isEmailVerified    bool
		isPremium          bool
		subscriptionStatus string
		premiumExpiresAt   *time.Time
		lastSeenAt         *time.Time
		passwordHash       string
	)

	err := db.QueryRowContext(ctx, `SELECT id, first_name, email, gender, looking_for, age, country_code, region, is_email_verified, is_premium, subscription_status, premium_expires_at, last_seen_at, password_hash FROM users WHERE email = $1`,
		req.Email).Scan(&id, &firstName, &email, &gender, &lookingFor, &age, &countryCode, &region, &isEmailVerified, &isPremium, &subscriptionStatus, &premiumExpiresAt, &lastSeenAt, &passwordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeInvalidCreds(w)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)) != nil {
		writeInvalidCreds(w)
		return
	}

	now := time.Now()
	_, _ = db.ExecContext(ctx, `UPDATE users SET last_seen_at = $1 WHERE id = $2`, now, id)

	user := userResponse{
		ID:                 id,
		FirstName:          firstName,
		Email:              email,
		Gender:             gender,
		LookingFor:         lookingFor,
		Age:                age,
		CountryCode:        countryCode,
		Region:             region,
		IsEmailVerified:    isEmailVerified,
		IsPremium:          isPremium,
		SubscriptionStatus: subscriptionStatus,
		PremiumExpiresAt:   premiumExpiresAt,
		LastSeenAt:         &now,
	}

	jwtToken, err := appauth.GenerateToken(id, h.Cfg.JWTSecret, h.Cfg.JWTExpiry)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user":  user,
		"token": jwtToken,
	})
}

func validateSignup(req signupRequest) map[string]string {
	errs := make(map[string]string)
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.CountryCode = strings.ToUpper(strings.TrimSpace(req.CountryCode))

	if req.FirstName == "" {
		errs["firstName"] = "First name is required."
	}
	if req.Email == "" {
		errs["email"] = "Email is required."
	} else if _, err := mail.ParseAddress(req.Email); err != nil {
		errs["email"] = "Email is invalid."
	}
	if len(req.Password) < 8 {
		errs["password"] = "Password must be at least 8 characters."
	}
	if req.Gender != "male" && req.Gender != "female" {
		errs["gender"] = "Gender must be male or female."
	}
	if req.LookingFor != "male" && req.LookingFor != "female" {
		errs["lookingFor"] = "LookingFor must be male or female."
	}
	if req.Age < 18 || req.Age > 100 {
		errs["age"] = "Age must be between 18 and 100."
	}
	if len(req.CountryCode) != 2 {
		errs["countryCode"] = "Country code must be 2 letters."
	}
	if !req.TermsAccepted {
		errs["termsAccepted"] = "Terms must be accepted."
	}
	return errs
}

func writeInvalidCreds(w http.ResponseWriter) {
	writeJSON(w, http.StatusUnauthorized, map[string]interface{}{
		"error":   "invalid_credentials",
		"message": "Invalid email or password.",
	})
}

func decodeJSON(r *http.Request, dst interface{}) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Placeholder handlers for unimplemented routes.
func oauthGoogle(w http.ResponseWriter, r *http.Request)   { w.WriteHeader(http.StatusNotImplemented) }
func oauthFacebook(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotImplemented) }
func logout(w http.ResponseWriter, r *http.Request)        { w.WriteHeader(http.StatusNotImplemented) }
func verifyEmail(w http.ResponseWriter, r *http.Request)   { w.WriteHeader(http.StatusNotImplemented) }
func forgotPassword(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
func resetPassword(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotImplemented) }

package dbctx

import (
	"context"
	"database/sql"
	"net/http"
)

type ctxKey string

const dbKey ctxKey = "db"

// Inject stores the shared DB handle on the request context.
func Inject(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), dbKey, db)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// FromContext retrieves the DB handle from the request context.
func FromContext(r *http.Request) *sql.DB {
	if db, ok := r.Context().Value(dbKey).(*sql.DB); ok {
		return db
	}
	return nil
}

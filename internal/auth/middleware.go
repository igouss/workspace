package auth

import (
	"context"
	"log"
	"net/http"
	"strings"

	dbpkg "workspace-manager/internal/db"
)

// contextKey is an unexported type — external packages cannot forge this key.
type contextKey struct{}

// Middleware creates an HTTP middleware that extracts the Tailscale user identity
// from request headers, provisions the user via db.FindOrCreate, and attaches the
// resulting *db.User to the request context.
//
// When the Tailscale-User-Login header is absent (localhost dev), login defaults
// to "dev@local". When Tailscale-User-Name is absent, the name is derived by
// stripping the @domain suffix from the login.
func Middleware(db *dbpkg.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			login := r.Header.Get("Tailscale-User-Login")
			if login == "" {
				login = "dev@local"
			}

			name := r.Header.Get("Tailscale-User-Name")
			if name == "" {
				if idx := strings.Index(login, "@"); idx >= 0 {
					name = login[:idx]
				} else {
					name = login
				}
			}

			user, err := db.FindOrCreate(login, name)
			if err != nil {
				log.Printf("auth: FindOrCreate(%q): %v", login, err)
				user = dbpkg.User{}
			}

			ctx := context.WithValue(r.Context(), contextKey{}, &user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserFromContext retrieves the *db.User attached by Middleware.
// Returns (user, true) when present, (nil, false) when absent.
func UserFromContext(ctx context.Context) (*dbpkg.User, bool) {
	u, ok := ctx.Value(contextKey{}).(*dbpkg.User)
	return u, ok && u != nil
}

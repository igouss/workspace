package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"workspace-manager/internal/auth"
	"workspace-manager/internal/db"
)

// openTestDB opens a temp-file-backed SQLite DB for middleware tests.
// In T01 this fails because db.Open is not implemented — that is expected.
// These tests become green in T02/T03 when Open and FindOrCreate are filled in.
func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

// captureUser runs handler under Middleware and returns the user captured from
// the request context inside the handler.
func captureUser(t *testing.T, d *db.DB, req *http.Request) *db.User {
	t.Helper()
	var captured *db.User
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := auth.UserFromContext(r.Context())
		if !ok {
			t.Error("expected UserFromContext to return ok=true")
			return
		}
		captured = u
	})
	auth.Middleware(d)(inner).ServeHTTP(httptest.NewRecorder(), req)
	return captured
}

// TestMiddlewareTailscaleHeader verifies that the Tailscale-User-Login header
// is used as the user's login when present.
func TestMiddlewareTailscaleHeader(t *testing.T) {
	d := openTestDB(t)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Tailscale-User-Login", "alice@example.com")
	req.Header.Set("Tailscale-User-Name", "Alice")

	u := captureUser(t, d, req)
	if u == nil {
		t.Fatal("expected non-nil user")
	}
	if u.Login != "alice@example.com" {
		t.Errorf("login: got %q, want %q", u.Login, "alice@example.com")
	}
}

// TestMiddlewareDevLocalFallback verifies that when no Tailscale header is
// present, the middleware falls back to login "dev@local".
func TestMiddlewareDevLocalFallback(t *testing.T) {
	d := openTestDB(t)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// No Tailscale-User-Login header.

	u := captureUser(t, d, req)
	if u == nil {
		t.Fatal("expected non-nil user")
	}
	if u.Login != "dev@local" {
		t.Errorf("login: got %q, want %q", u.Login, "dev@local")
	}
}

// TestMiddlewareUserAttachedToContext verifies that a non-nil *db.User is
// retrievable via auth.UserFromContext inside the handler.
func TestMiddlewareUserAttachedToContext(t *testing.T) {
	d := openTestDB(t)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Tailscale-User-Login", "test@example.com")

	u := captureUser(t, d, req)
	if u == nil {
		t.Error("expected non-nil user attached to context by Middleware")
	}
}

// TestUserFromContextMissing verifies that UserFromContext returns (nil, false)
// when called on a context that was not produced by Middleware.
// This test exercises only the UserFromContext function — no DB needed.
func TestUserFromContextMissing(t *testing.T) {
	u, ok := auth.UserFromContext(context.Background())
	if ok {
		t.Error("expected ok=false for plain background context")
	}
	if u != nil {
		t.Errorf("expected nil user, got %v", u)
	}
}

// TestMiddlewareNameFromHeader verifies that Tailscale-User-Name is stored as
// the user's display name when the header is present.
func TestMiddlewareNameFromHeader(t *testing.T) {
	d := openTestDB(t)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Tailscale-User-Login", "alice@example.com")
	req.Header.Set("Tailscale-User-Name", "Alice Smith")

	u := captureUser(t, d, req)
	if u == nil {
		t.Fatal("expected non-nil user")
	}
	if u.Name != "Alice Smith" {
		t.Errorf("name: got %q, want %q", u.Name, "Alice Smith")
	}
}

// TestMiddlewareNameDerivedFromLogin verifies that when Tailscale-User-Name is
// absent, the display name is derived from the login by stripping the @domain
// suffix (e.g. "alice@example.com" → "alice").
func TestMiddlewareNameDerivedFromLogin(t *testing.T) {
	d := openTestDB(t)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Tailscale-User-Login", "alice@example.com")
	// No Tailscale-User-Name header.

	u := captureUser(t, d, req)
	if u == nil {
		t.Fatal("expected non-nil user")
	}
	if u.Name != "alice" {
		t.Errorf("derived name: got %q, want %q", u.Name, "alice")
	}
}

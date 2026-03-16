package db

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// openTestDB opens a temporary file-backed SQLite DB for use in tests.
// Tests that call this will fail in T01 (Open returns "not implemented") —
// that is expected. They become the failing-test suite that T02 satisfies.
func openTestDB(t testing.TB) *DB {
	t.Helper()
	d, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

// TestOpenCreatesSchema verifies that Open applies the full schema: exactly
// 6 tables (labels, projects, task_comments, task_labels, tasks, users) must exist.
func TestOpenCreatesSchema(t *testing.T) {
	d := openTestDB(t)

	rows, err := d.db.Query(`SELECT name FROM sqlite_master WHERE type='table' ORDER BY name`)
	if err != nil {
		t.Fatalf("query sqlite_master: %v", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if len(tables) != 6 {
		t.Errorf("expected 6 tables, got %d: %v", len(tables), tables)
	}
}

// TestWALModeEnabled verifies that the database is opened with WAL journal mode.
func TestWALModeEnabled(t *testing.T) {
	d := openTestDB(t)

	var mode string
	if err := d.db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Errorf("expected journal_mode=wal, got %q", mode)
	}
}

// TestForeignKeysEnforced verifies that inserting a task with an invalid
// project_id is rejected by a FK constraint (not silently ignored).
func TestForeignKeysEnforced(t *testing.T) {
	d := openTestDB(t)

	_, err := d.db.Exec(`INSERT INTO tasks (project_id, title) VALUES (9999, 'orphan')`)
	if err == nil {
		t.Error("expected FK violation error for non-existent project_id, got nil")
	}
}

// TestFindOrCreateNewUser verifies that FindOrCreate inserts a new user and
// returns a row with a non-zero ID and correct login/name.
func TestFindOrCreateNewUser(t *testing.T) {
	d := openTestDB(t)

	u, err := d.FindOrCreate("alice@example.com", "Alice")
	if err != nil {
		t.Fatalf("FindOrCreate: %v", err)
	}
	if u.ID == 0 {
		t.Error("expected non-zero user ID")
	}
	if u.Login != "alice@example.com" {
		t.Errorf("login: got %q, want %q", u.Login, "alice@example.com")
	}
	if u.Name != "Alice" {
		t.Errorf("name: got %q, want %q", u.Name, "Alice")
	}
}

// TestFindOrCreateIdempotent verifies that two calls with the same login return
// the same user ID (no duplicate row is inserted).
func TestFindOrCreateIdempotent(t *testing.T) {
	d := openTestDB(t)

	u1, err := d.FindOrCreate("bob@example.com", "Bob")
	if err != nil {
		t.Fatalf("first FindOrCreate: %v", err)
	}
	u2, err := d.FindOrCreate("bob@example.com", "Bob")
	if err != nil {
		t.Fatalf("second FindOrCreate: %v", err)
	}
	if u1.ID != u2.ID {
		t.Errorf("ID not idempotent: first=%d second=%d", u1.ID, u2.ID)
	}
}

// TestFindOrCreateNameFallback verifies that FindOrCreate succeeds with an
// empty name, assigning a non-zero ID and preserving the login.
func TestFindOrCreateNameFallback(t *testing.T) {
	d := openTestDB(t)

	u, err := d.FindOrCreate("anon@example.com", "")
	if err != nil {
		t.Fatalf("FindOrCreate with empty name: %v", err)
	}
	if u.ID == 0 {
		t.Error("expected non-zero user ID for empty-name user")
	}
	if u.Login != "anon@example.com" {
		t.Errorf("login: got %q", u.Login)
	}
}

// TestUserList verifies that List returns every previously created user.
func TestUserList(t *testing.T) {
	d := openTestDB(t)

	if _, err := d.FindOrCreate("user1@example.com", "User One"); err != nil {
		t.Fatalf("FindOrCreate user1: %v", err)
	}
	if _, err := d.FindOrCreate("user2@example.com", "User Two"); err != nil {
		t.Fatalf("FindOrCreate user2: %v", err)
	}

	users, err := d.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}

// TestMigrateFromJSONAbsent verifies that MigrateFromJSON is a no-op (returns
// nil) when the target file does not exist.
func TestMigrateFromJSONAbsent(t *testing.T) {
	d := openTestDB(t)

	err := MigrateFromJSON(d, filepath.Join(t.TempDir(), "nonexistent.json"))
	if err != nil {
		t.Errorf("expected nil error for absent file, got: %v", err)
	}
}

// TestMigrateFromJSONMigrates verifies the full migration path:
// 2 legacy tasks imported, a "workspace" project created, and the original
// file renamed to tasks.json.migrated to prevent re-runs.
func TestMigrateFromJSONMigrates(t *testing.T) {
	d := openTestDB(t)

	// Build a fixture that mirrors the real tasks.json format.
	type legacyTask struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Status      string `json:"status"`
		CreatedAt   int64  `json:"created_at"`
		UpdatedAt   int64  `json:"updated_at"`
	}
	tasks := []legacyTask{
		{ID: 2, Title: "first task", Description: "", Status: "in_progress", CreatedAt: 1773415111, UpdatedAt: 1773415134},
		{ID: 3, Title: "task two", Description: "description two", Status: "planning", CreatedAt: 1773415131, UpdatedAt: 1773415131},
	}
	data, err := json.Marshal(tasks)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}

	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(jsonPath, data, 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	if err := MigrateFromJSON(d, jsonPath); err != nil {
		t.Fatalf("MigrateFromJSON: %v", err)
	}

	// 2 tasks must be in the database.
	var taskCount int
	if err := d.db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&taskCount); err != nil {
		t.Fatalf("count tasks: %v", err)
	}
	if taskCount != 2 {
		t.Errorf("expected 2 tasks in DB, got %d", taskCount)
	}

	// The "workspace" project must have been created.
	var projectCount int
	if err := d.db.QueryRow("SELECT COUNT(*) FROM projects WHERE name='workspace'").Scan(&projectCount); err != nil {
		t.Fatalf("count workspace project: %v", err)
	}
	if projectCount != 1 {
		t.Errorf("expected 1 'workspace' project, got %d", projectCount)
	}

	// Original file must have been renamed (prevent re-run on next startup).
	if _, err := os.Stat(jsonPath); !os.IsNotExist(err) {
		t.Error("original tasks.json should have been renamed, but it still exists")
	}
	if _, err := os.Stat(jsonPath + ".migrated"); err != nil {
		t.Errorf("tasks.json.migrated should exist: %v", err)
	}
}

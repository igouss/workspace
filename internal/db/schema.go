package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS users (
    id         INTEGER PRIMARY KEY,
    login      TEXT    UNIQUE NOT NULL,
    name       TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE TABLE IF NOT EXISTS projects (
    id         INTEGER PRIMARY KEY,
    name       TEXT    UNIQUE NOT NULL,
    path       TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE TABLE IF NOT EXISTS tasks (
    id          INTEGER PRIMARY KEY,
    project_id  INTEGER NOT NULL REFERENCES projects(id),
    title       TEXT    NOT NULL,
    description TEXT    NOT NULL DEFAULT '',
    status      TEXT    NOT NULL DEFAULT 'planning',
    position    REAL    NOT NULL DEFAULT 0,
    assignee_id INTEGER REFERENCES users(id),
    due_date    TEXT,
    created_by  INTEGER REFERENCES users(id),
    created_at  INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at  INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE TABLE IF NOT EXISTS labels (
    id         INTEGER PRIMARY KEY,
    project_id INTEGER NOT NULL REFERENCES projects(id),
    name       TEXT    NOT NULL,
    color      TEXT    NOT NULL DEFAULT '#808080',
    UNIQUE(project_id, name)
);

CREATE TABLE IF NOT EXISTS task_labels (
    task_id  INTEGER NOT NULL REFERENCES tasks(id)  ON DELETE CASCADE,
    label_id INTEGER NOT NULL REFERENCES labels(id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, label_id)
);
`

// applySchema creates all 6 tables if they don't already exist.
// Safe to call on an existing database — all statements use IF NOT EXISTS.
// Idempotent ALTER TABLE migrations follow; duplicate-column and already-exists errors are silently skipped.
func applySchema(db *sql.DB) error {
	if _, err := db.Exec(schemaSQL); err != nil {
		return fmt.Errorf("applySchema: %w", err)
	}

	migrations := []string{
		`ALTER TABLE tasks ADD COLUMN parent_id INTEGER REFERENCES tasks(id)`,
		`ALTER TABLE tasks ADD COLUMN archived  INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE tasks ADD COLUMN deleted INTEGER NOT NULL DEFAULT 0`,
		`CREATE TABLE IF NOT EXISTS task_comments (
			id           INTEGER PRIMARY KEY,
			task_id      INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
			author       TEXT    NOT NULL DEFAULT '',
			role         TEXT    NOT NULL DEFAULT 'user',
			body         TEXT    NOT NULL DEFAULT '',
			comment_type TEXT    NOT NULL DEFAULT 'user',
			created_at   INTEGER NOT NULL DEFAULT (unixepoch())
		)`,
	}
	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			if strings.Contains(err.Error(), "duplicate column name") {
				continue
			}
			if strings.Contains(err.Error(), "already exists") {
				continue
			}
			return fmt.Errorf("applySchema migration: %w", err)
		}
	}
	return nil
}

// legacyTask mirrors the JSON structure of the old tasks.json kanban store.
type legacyTask struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// MigrateFromJSON imports legacy tasks from jsonPath into the SQLite database.
// It is a no-op if the file does not exist.
// On success, the file is renamed to jsonPath+".migrated" to prevent re-runs.
// The entire import runs inside a transaction — partial failure rolls back cleanly.
func MigrateFromJSON(db *DB, jsonPath string) error {
	if _, err := os.Stat(jsonPath); os.IsNotExist(err) {
		return nil
	}

	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return fmt.Errorf("MigrateFromJSON: read %s: %w", jsonPath, err)
	}

	var tasks []legacyTask
	if err := json.Unmarshal(data, &tasks); err != nil {
		return fmt.Errorf("MigrateFromJSON: parse %s: %w", jsonPath, err)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("MigrateFromJSON: get home dir: %w", err)
	}
	workspacePath := homeDir + "/IdeaProjects/workspace"

	tx, err := db.db.Begin()
	if err != nil {
		return fmt.Errorf("MigrateFromJSON: begin transaction: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck — rollback on error path is intentional

	// Ensure the workspace project exists.
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO projects (name, path) VALUES ('workspace', ?)`,
		workspacePath,
	); err != nil {
		return fmt.Errorf("MigrateFromJSON: insert project: %w", err)
	}

	var projectID int64
	if err := tx.QueryRow(`SELECT id FROM projects WHERE name = 'workspace'`).Scan(&projectID); err != nil {
		return fmt.Errorf("MigrateFromJSON: get project id: %w", err)
	}

	for i, task := range tasks {
		position := float64(i+1) * 1000
		if _, err := tx.Exec(
			`INSERT INTO tasks (project_id, title, description, status, position) VALUES (?, ?, ?, ?, ?)`,
			projectID, task.Title, task.Description, task.Status, position,
		); err != nil {
			return fmt.Errorf("MigrateFromJSON: insert task %d: %w", task.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("MigrateFromJSON: commit: %w", err)
	}

	if err := os.Rename(jsonPath, jsonPath+".migrated"); err != nil {
		return fmt.Errorf("MigrateFromJSON: rename %s: %w", jsonPath, err)
	}

	log.Printf("MigrateFromJSON: migrated %d tasks", len(tasks))
	return nil
}

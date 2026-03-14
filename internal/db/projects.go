package db

import "fmt"

// Project represents a project row in SQLite.
type Project struct {
	ID        int64
	Name      string
	Path      string
	CreatedAt int64
}

// FindOrCreateProject returns the existing project with the given name, or
// inserts one. Uses INSERT OR IGNORE so concurrent callers are safe — the
// SELECT always returns the canonical row.
func (db *DB) FindOrCreateProject(name, path string) (Project, error) {
	if _, err := db.db.Exec(
		`INSERT OR IGNORE INTO projects (name, path) VALUES (?, ?)`,
		name, path,
	); err != nil {
		return Project{}, fmt.Errorf("FindOrCreateProject: insert %s: %w", name, err)
	}

	var p Project
	err := db.db.QueryRow(
		`SELECT id, name, path, created_at FROM projects WHERE name = ?`,
		name,
	).Scan(&p.ID, &p.Name, &p.Path, &p.CreatedAt)
	if err != nil {
		return Project{}, fmt.Errorf("FindOrCreateProject: select %s: %w", name, err)
	}
	return p, nil
}

// ListProjects returns all projects ordered by id.
func (db *DB) ListProjects() ([]Project, error) {
	rows, err := db.db.Query(`SELECT id, name, path, created_at FROM projects ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("ListProjects: query: %w", err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Path, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("ListProjects: scan: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ListProjects: rows: %w", err)
	}
	return projects, nil
}

// FindProjectByName returns the project with the given name.
// Returns sql.ErrNoRows (unwrapped) if not found, so callers can use errors.Is.
func (db *DB) FindProjectByName(name string) (Project, error) {
	var p Project
	err := db.db.QueryRow(
		`SELECT id, name, path, created_at FROM projects WHERE name = ?`,
		name,
	).Scan(&p.ID, &p.Name, &p.Path, &p.CreatedAt)
	if err != nil {
		return Project{}, err // return raw error — sql.ErrNoRows preserved for errors.Is
	}
	return p, nil
}

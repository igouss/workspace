package db

import (
	"fmt"
)

// FindOrCreate returns the existing user with the given login, or inserts one.
// Uses INSERT OR IGNORE to handle concurrent callers safely — the SELECT always
// returns the canonical row regardless of whether the INSERT fired.
func (db *DB) FindOrCreate(login, name string) (User, error) {
	if _, err := db.db.Exec(
		`INSERT OR IGNORE INTO users (login, name) VALUES (?, ?)`,
		login, name,
	); err != nil {
		return User{}, fmt.Errorf("FindOrCreate: insert %s: %w", login, err)
	}

	var u User
	err := db.db.QueryRow(
		`SELECT id, login, name, created_at FROM users WHERE login = ?`,
		login,
	).Scan(&u.ID, &u.Login, &u.Name, &u.CreatedAt)
	if err != nil {
		return User{}, fmt.Errorf("FindOrCreate: select %s: %w", login, err)
	}
	return u, nil
}

// GetUser returns a single user by ID. Returns sql.ErrNoRows (unwrapped) if not found.
func (db *DB) GetUser(id int64) (User, error) {
	var u User
	err := db.db.QueryRow(
		`SELECT id, login, name, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Login, &u.Name, &u.CreatedAt)
	if err != nil {
		return User{}, err // raw error — sql.ErrNoRows preserved for errors.Is
	}
	return u, nil
}

// List returns all users ordered by creation time.
func (db *DB) List() ([]User, error) {
	rows, err := db.db.Query(`SELECT id, login, name, created_at FROM users ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("List: query: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Login, &u.Name, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("List: scan: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("List: rows: %w", err)
	}
	return users, nil
}

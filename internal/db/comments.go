package db

import (
	"fmt"
	"time"
)

// Comment represents a row in task_comments.
type Comment struct {
	ID          int64     `json:"id"`
	TaskID      int64     `json:"task_id"`
	Author      string    `json:"author"`
	Role        string    `json:"role"`
	Body        string    `json:"body"`
	CommentType string    `json:"comment_type"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateComment inserts a new comment for the given task and returns the full row.
func (db *DB) CreateComment(taskID int64, author, role, body, commentType string) (Comment, error) {
	var id int64
	var ts int64
	err := db.db.QueryRow(
		`INSERT INTO task_comments (task_id, author, role, body, comment_type)
		 VALUES (?, ?, ?, ?, ?)
		 RETURNING id, created_at`,
		taskID, author, role, body, commentType,
	).Scan(&id, &ts)
	if err != nil {
		return Comment{}, fmt.Errorf("CreateComment: %w", err)
	}
	return Comment{
		ID:          id,
		TaskID:      taskID,
		Author:      author,
		Role:        role,
		Body:        body,
		CommentType: commentType,
		CreatedAt:   time.Unix(ts, 0),
	}, nil
}

// ListComments returns all comments for a task ordered by id ASC.
// Returns an empty (non-nil) slice when there are no comments.
func (db *DB) ListComments(taskID int64) ([]Comment, error) {
	rows, err := db.db.Query(
		`SELECT id, task_id, author, role, body, comment_type, created_at
		 FROM task_comments WHERE task_id = ? ORDER BY id ASC`,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("ListComments: query: %w", err)
	}
	defer rows.Close()

	comments := []Comment{}
	for rows.Next() {
		var c Comment
		var ts int64
		if err := rows.Scan(&c.ID, &c.TaskID, &c.Author, &c.Role, &c.Body, &c.CommentType, &ts); err != nil {
			return nil, fmt.Errorf("ListComments: scan: %w", err)
		}
		c.CreatedAt = time.Unix(ts, 0)
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ListComments: rows: %w", err)
	}
	return comments, nil
}

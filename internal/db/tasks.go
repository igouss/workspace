package db

import (
	"database/sql"
	"fmt"
	"strings"
)

// Task represents a task row in SQLite.
type Task struct {
	ID          int64
	ProjectID   int64
	Title       string
	Description string
	Status      string
	Position    float64
	AssigneeID  *int64
	DueDate     *string
	CreatedBy   *int64
	CreatedAt   int64
	UpdatedAt   int64
	ParentID    *int64
	Archived    bool
}

// CreateTask inserts a new task into the given project.
// Position is auto-computed as COALESCE(MAX(position), 0) + 1000 scoped to (project_id, status).
// Returns the full inserted row via GetTask.
func (db *DB) CreateTask(projectID int64, title, description, status string, assigneeID *int64, dueDate *string, createdBy *int64) (Task, error) {
	res, err := db.db.Exec(
		`INSERT INTO tasks (project_id, title, description, status, position, assignee_id, due_date, created_by)
		 VALUES (?, ?, ?, ?,
		   (SELECT COALESCE(MAX(position), 0) + 1000 FROM tasks WHERE project_id = ? AND status = ?),
		   ?, ?, ?)`,
		projectID, title, description, status,
		projectID, status,
		assigneeID, dueDate, createdBy,
	)
	if err != nil {
		return Task{}, fmt.Errorf("CreateTask: insert: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Task{}, fmt.Errorf("CreateTask: last insert id: %w", err)
	}
	return db.GetTask(id, projectID)
}

// ListTasks returns all tasks for a project ordered by position ascending.
// When includeArchived is false, archived tasks (archived != 0) are excluded.
// Labels are NOT loaded here — caller merges them separately.
func (db *DB) ListTasks(projectID int64, includeArchived bool) ([]Task, error) {
	q := `SELECT id, project_id, title, description, status, position,
		        assignee_id, due_date, created_by, created_at, updated_at,
		        parent_id, archived
		 FROM tasks WHERE project_id = ? AND deleted = 0`
	if !includeArchived {
		q += ` AND archived = 0`
	}
	q += ` ORDER BY position ASC`

	rows, err := db.db.Query(q, projectID)
	if err != nil {
		return nil, fmt.Errorf("ListTasks: query: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(
			&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Position,
			&t.AssigneeID, &t.DueDate, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
			&t.ParentID, &t.Archived,
		); err != nil {
			return nil, fmt.Errorf("ListTasks: scan: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ListTasks: rows: %w", err)
	}
	return tasks, nil
}

// GetTask returns a single task scoped to project. Returns sql.ErrNoRows on miss.
func (db *DB) GetTask(id, projectID int64) (Task, error) {
	var t Task
	err := db.db.QueryRow(
		`SELECT id, project_id, title, description, status, position,
		        assignee_id, due_date, created_by, created_at, updated_at,
		        parent_id, archived
		 FROM tasks WHERE id = ? AND project_id = ?`,
		id, projectID,
	).Scan(
		&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Position,
		&t.AssigneeID, &t.DueDate, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
		&t.ParentID, &t.Archived,
	)
	if err != nil {
		return Task{}, err // return raw — sql.ErrNoRows preserved
	}
	return t, nil
}

// UpdateTaskStatus changes only the status column. Used for drag-and-drop column moves.
func (db *DB) UpdateTaskStatus(id, projectID int64, status string) error {
	res, err := db.db.Exec(
		`UPDATE tasks SET status = ?, updated_at = unixepoch() WHERE id = ? AND project_id = ?`,
		status, id, projectID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// UpdateTask mutates task fields. Sets updated_at = unixepoch() explicitly.
// Returns the updated row.
//
// parentID sentinel: nil = no change (keep existing), &0 = clear (set NULL), &N = set to N.
func (db *DB) UpdateTask(id, projectID int64, title, description, status string, assigneeID *int64, dueDate *string, archived bool, parentID *int64) (Task, error) {
	var res sql.Result
	var err error

	switch {
	case parentID == nil:
		// no change — keep existing parent_id value
		res, err = db.db.Exec(
			`UPDATE tasks SET title = ?, description = ?, status = ?,
			        assignee_id = ?, due_date = ?, archived = ?,
			        parent_id = parent_id,
			        updated_at = unixepoch()
			 WHERE id = ? AND project_id = ?`,
			title, description, status, assigneeID, dueDate, archived, id, projectID,
		)
	case *parentID == 0:
		// sentinel 0 = clear to NULL
		res, err = db.db.Exec(
			`UPDATE tasks SET title = ?, description = ?, status = ?,
			        assignee_id = ?, due_date = ?, archived = ?,
			        parent_id = NULL,
			        updated_at = unixepoch()
			 WHERE id = ? AND project_id = ?`,
			title, description, status, assigneeID, dueDate, archived, id, projectID,
		)
	default:
		// set to specific value
		res, err = db.db.Exec(
			`UPDATE tasks SET title = ?, description = ?, status = ?,
			        assignee_id = ?, due_date = ?, archived = ?,
			        parent_id = ?,
			        updated_at = unixepoch()
			 WHERE id = ? AND project_id = ?`,
			title, description, status, assigneeID, dueDate, archived, *parentID, id, projectID,
		)
	}

	if err != nil {
		return Task{}, fmt.Errorf("UpdateTask: exec: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Task{}, fmt.Errorf("UpdateTask: rows affected: %w", err)
	}
	if n == 0 {
		return Task{}, sql.ErrNoRows
	}
	return db.GetTask(id, projectID)
}

// DeleteTask soft-deletes a task by setting deleted=1. The row is retained in the DB.
func (db *DB) DeleteTask(id, projectID int64) error {
	_, err := db.db.Exec(
		`UPDATE tasks SET deleted=1, updated_at=unixepoch() WHERE id = ? AND project_id = ?`,
		id, projectID,
	)
	if err != nil {
		return fmt.Errorf("DeleteTask: %w", err)
	}
	return nil
}

// DeleteTaskWithChildren soft-deletes a task and all its direct children.
func (db *DB) DeleteTaskWithChildren(id, projectID int64) error {
	_, err := db.db.Exec(
		`UPDATE tasks SET deleted=1, updated_at=unixepoch()
         WHERE (id = ? AND project_id = ?) OR parent_id = ?`,
		id, projectID, id,
	)
	if err != nil {
		return fmt.Errorf("DeleteTaskWithChildren: %w", err)
	}
	return nil
}

// RepositionTask updates a task's position using before/after card IDs.
//
// Edge cases (beforeID = card before target in final order; afterID = card after):
//   - both nil: append -> position = MAX(position) + 1000
//   - beforeID nil, afterID set: prepend before afterID -> position = afterCard.position / 2
//   - afterID nil, beforeID set: append after beforeID -> position = beforeCard.position + 1000
//   - both set: midpoint -> position = (beforeCard.position + afterCard.position) / 2
//
// Sets updated_at = unixepoch().
func (db *DB) RepositionTask(id, projectID int64, beforeID, afterID *int64) error {
	var newPos float64

	switch {
	case beforeID == nil && afterID == nil:
		// Append to end: max position + 1000
		var maxPos sql.NullFloat64
		if err := db.db.QueryRow(
			`SELECT MAX(position) FROM tasks WHERE project_id = ?`, projectID,
		).Scan(&maxPos); err != nil {
			return fmt.Errorf("RepositionTask: max position: %w", err)
		}
		if maxPos.Valid {
			newPos = maxPos.Float64 + 1000
		} else {
			newPos = 1000
		}

	case beforeID == nil:
		// Prepend before afterID card
		var afterPos float64
		if err := db.db.QueryRow(
			`SELECT position FROM tasks WHERE id = ? AND project_id = ?`, *afterID, projectID,
		).Scan(&afterPos); err != nil {
			return fmt.Errorf("RepositionTask: get after position: %w", err)
		}
		newPos = afterPos / 2

	case afterID == nil:
		// Append after beforeID card
		var beforePos float64
		if err := db.db.QueryRow(
			`SELECT position FROM tasks WHERE id = ? AND project_id = ?`, *beforeID, projectID,
		).Scan(&beforePos); err != nil {
			return fmt.Errorf("RepositionTask: get before position: %w", err)
		}
		newPos = beforePos + 1000

	default:
		// Midpoint between before and after
		var beforePos, afterPos float64
		if err := db.db.QueryRow(
			`SELECT position FROM tasks WHERE id = ? AND project_id = ?`, *beforeID, projectID,
		).Scan(&beforePos); err != nil {
			return fmt.Errorf("RepositionTask: get before position: %w", err)
		}
		if err := db.db.QueryRow(
			`SELECT position FROM tasks WHERE id = ? AND project_id = ?`, *afterID, projectID,
		).Scan(&afterPos); err != nil {
			return fmt.Errorf("RepositionTask: get after position: %w", err)
		}
		newPos = (beforePos + afterPos) / 2
	}

	_, err := db.db.Exec(
		`UPDATE tasks SET position = ?, updated_at = unixepoch() WHERE id = ? AND project_id = ?`,
		newPos, id, projectID,
	)
	if err != nil {
		return fmt.Errorf("RepositionTask: update: %w", err)
	}
	return nil
}

// SetTaskLabels atomically replaces all labels for a task.
// Runs DELETE + INSERT in a transaction — no partial state.
func (db *DB) SetTaskLabels(taskID int64, labelIDs []int64) error {
	tx, err := db.db.Begin()
	if err != nil {
		return fmt.Errorf("SetTaskLabels: begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	if _, err := tx.Exec(`DELETE FROM task_labels WHERE task_id = ?`, taskID); err != nil {
		return fmt.Errorf("SetTaskLabels: delete: %w", err)
	}
	for _, lid := range labelIDs {
		if _, err := tx.Exec(
			`INSERT INTO task_labels (task_id, label_id) VALUES (?, ?)`, taskID, lid,
		); err != nil {
			return fmt.Errorf("SetTaskLabels: insert label %d: %w", lid, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("SetTaskLabels: commit: %w", err)
	}
	return nil
}

// GetTaskLabels returns all labels associated with a task.
func (db *DB) GetTaskLabels(taskID int64) ([]Label, error) {
	rows, err := db.db.Query(
		`SELECT l.id, l.project_id, l.name, l.color
		 FROM labels l
		 JOIN task_labels tl ON tl.label_id = l.id
		 WHERE tl.task_id = ?
		 ORDER BY l.id`,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("GetTaskLabels: query: %w", err)
	}
	defer rows.Close()

	var labels []Label
	for rows.Next() {
		var l Label
		if err := rows.Scan(&l.ID, &l.ProjectID, &l.Name, &l.Color); err != nil {
			return nil, fmt.Errorf("GetTaskLabels: scan: %w", err)
		}
		labels = append(labels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetTaskLabels: rows: %w", err)
	}
	return labels, nil
}

// ListChildTasks returns the direct children of parentID ordered by position.
// Returns nil, nil when there are no children — not an error.
func (db *DB) ListChildTasks(parentID int64) ([]Task, error) {
	rows, err := db.db.Query(
		`SELECT id, title FROM tasks WHERE parent_id = ? ORDER BY position ASC`, parentID,
	)
	if err != nil {
		return nil, fmt.Errorf("ListChildTasks: %w", err)
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title); err != nil {
			return nil, fmt.Errorf("ListChildTasks: scan: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ListChildTasks: rows: %w", err)
	}
	return tasks, nil
}

// CountChildren returns the number of tasks whose parent_id equals parentID.
func (db *DB) CountChildren(parentID int64) (int, error) {
	var count int
	err := db.db.QueryRow(
		`SELECT COUNT(*) FROM tasks WHERE parent_id = ?`, parentID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("CountChildren: %w", err)
	}
	return count, nil
}

// BulkCountChildren returns a map[taskID]childCount for a set of task IDs.
// Returns empty map (not nil) on empty input — no query issued.
// Tasks with zero children are absent from the map (equivalent to 0).
func (db *DB) BulkCountChildren(taskIDs []int64) (map[int64]int, error) {
	result := make(map[int64]int)
	if len(taskIDs) == 0 {
		return result, nil
	}

	// Build IN clause.
	placeholders := make([]string, len(taskIDs))
	args := make([]interface{}, len(taskIDs))
	for i, id := range taskIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(
		`SELECT parent_id, COUNT(*) FROM tasks
		 WHERE parent_id IN (%s)
		 GROUP BY parent_id`,
		strings.Join(placeholders, ","),
	)

	rows, err := db.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("BulkCountChildren: query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pid int64
		var count int
		if err := rows.Scan(&pid, &count); err != nil {
			return nil, fmt.Errorf("BulkCountChildren: scan: %w", err)
		}
		result[pid] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("BulkCountChildren: rows: %w", err)
	}
	return result, nil
}

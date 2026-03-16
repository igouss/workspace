package db

import (
	"errors"
	"fmt"
	"strings"
)

// ErrLabelExists is returned by CreateLabel when a label with the same name
// already exists in the project. Callers use errors.Is(err, db.ErrLabelExists)
// to emit HTTP 409 without inspecting SQLite error codes.
var ErrLabelExists = errors.New("label already exists in project")

// Label represents a label row in SQLite.
type Label struct {
	ID        int64
	ProjectID int64
	Name      string
	Color     string
}

// CreateLabel inserts a new label. Uses INSERT OR IGNORE + SELECT.
// If the name already exists in the project, returns ErrLabelExists.
func (db *DB) CreateLabel(projectID int64, name, color string) (Label, error) {
	res, err := db.db.Exec(
		`INSERT OR IGNORE INTO labels (project_id, name, color) VALUES (?, ?, ?)`,
		projectID, name, color,
	)
	if err != nil {
		return Label{}, fmt.Errorf("CreateLabel: insert: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Label{}, fmt.Errorf("CreateLabel: rows affected: %w", err)
	}
	if n == 0 {
		// INSERT was a no-op — name already exists in this project.
		return Label{}, ErrLabelExists
	}
	var l Label
	err = db.db.QueryRow(
		`SELECT id, project_id, name, color FROM labels WHERE project_id = ? AND name = ?`,
		projectID, name,
	).Scan(&l.ID, &l.ProjectID, &l.Name, &l.Color)
	if err != nil {
		return Label{}, fmt.Errorf("CreateLabel: select: %w", err)
	}
	return l, nil
}

// ListLabels returns all labels for a project ordered by id.
func (db *DB) ListLabels(projectID int64) ([]Label, error) {
	rows, err := db.db.Query(
		`SELECT id, project_id, name, color FROM labels WHERE project_id = ? ORDER BY id`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("ListLabels: query: %w", err)
	}
	defer rows.Close()

	var labels []Label
	for rows.Next() {
		var l Label
		if err := rows.Scan(&l.ID, &l.ProjectID, &l.Name, &l.Color); err != nil {
			return nil, fmt.Errorf("ListLabels: scan: %w", err)
		}
		labels = append(labels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ListLabels: rows: %w", err)
	}
	return labels, nil
}

// DeleteLabel removes a label scoped to project. Cascades to task_labels automatically via FK.
func (db *DB) DeleteLabel(id, projectID int64) error {
	_, err := db.db.Exec(
		`DELETE FROM labels WHERE id = ? AND project_id = ?`,
		id, projectID,
	)
	if err != nil {
		return fmt.Errorf("DeleteLabel: %w", err)
	}
	return nil
}

// ValidateLabelsBelongToProject checks that every label ID in labelIDs belongs
// to projectID. Returns the first label ID that does not, or 0 if all are valid.
// An empty slice is always valid.
func (db *DB) ValidateLabelsBelongToProject(labelIDs []int64, projectID int64) (int64, error) {
	if len(labelIDs) == 0 {
		return 0, nil
	}
	placeholders := make([]string, len(labelIDs))
	args := make([]interface{}, len(labelIDs)+1)
	for i, id := range labelIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	args[len(labelIDs)] = projectID

	query := fmt.Sprintf(
		`SELECT id FROM labels WHERE id IN (%s) AND project_id != ?`,
		strings.Join(placeholders, ","),
	)
	rows, err := db.db.Query(query, args...)
	if err != nil {
		return 0, fmt.Errorf("ValidateLabelsBelongToProject: query: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		var badID int64
		if err := rows.Scan(&badID); err != nil {
			return 0, fmt.Errorf("ValidateLabelsBelongToProject: scan: %w", err)
		}
		return badID, nil
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("ValidateLabelsBelongToProject: rows: %w", err)
	}
	return 0, nil
}

// ListTaskLabels bulk-loads labels for a set of task IDs.
// Returns a map[taskID][]Label. Handles empty input gracefully (no query, empty map).
// Note: parameter is TASK IDs, not project IDs.
func (db *DB) ListTaskLabels(taskIDs []int64) (map[int64][]Label, error) {
	result := make(map[int64][]Label)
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
		`SELECT tl.task_id, l.id, l.project_id, l.name, l.color
		 FROM task_labels tl
		 JOIN labels l ON l.id = tl.label_id
		 WHERE tl.task_id IN (%s)
		 ORDER BY tl.task_id, l.id`,
		strings.Join(placeholders, ","),
	)

	rows, err := db.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("ListTaskLabels: query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var taskID int64
		var l Label
		if err := rows.Scan(&taskID, &l.ID, &l.ProjectID, &l.Name, &l.Color); err != nil {
			return nil, fmt.Errorf("ListTaskLabels: scan: %w", err)
		}
		result[taskID] = append(result[taskID], l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ListTaskLabels: rows: %w", err)
	}
	return result, nil
}

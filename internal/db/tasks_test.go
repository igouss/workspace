package db

import (
	"database/sql"
	"errors"
	"testing"
	"time"
)

// helper: create a project for task tests
func createTestProject(t *testing.T, d *DB, name string) Project {
	t.Helper()
	p, err := d.FindOrCreateProject(name, "/path/"+name)
	if err != nil {
		t.Fatalf("createTestProject %s: %v", name, err)
	}
	return p
}

func TestCreateTask(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	task, err := d.CreateTask(p.ID, "My Task", "desc", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if task.ID == 0 {
		t.Error("expected non-zero task ID")
	}
	if task.ProjectID != p.ID {
		t.Errorf("ProjectID: got %d, want %d", task.ProjectID, p.ID)
	}
	if task.Title != "My Task" {
		t.Errorf("Title: got %q, want %q", task.Title, "My Task")
	}
	if task.Description != "desc" {
		t.Errorf("Description: got %q, want %q", task.Description, "desc")
	}
	if task.Status != "planning" {
		t.Errorf("Status: got %q, want %q", task.Status, "planning")
	}
	if task.Position != 1000 {
		t.Errorf("Position: got %f, want 1000", task.Position)
	}
	if task.AssigneeID != nil {
		t.Errorf("AssigneeID: got %v, want nil", task.AssigneeID)
	}
	if task.DueDate != nil {
		t.Errorf("DueDate: got %v, want nil", task.DueDate)
	}
	if task.CreatedBy != nil {
		t.Errorf("CreatedBy: got %v, want nil", task.CreatedBy)
	}
	if task.CreatedAt == 0 {
		t.Error("CreatedAt should be non-zero")
	}
}

func TestCreateTaskPosition(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	// Two tasks in same column -> positions 1000, 2000
	t1, err := d.CreateTask(p.ID, "Task 1", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask 1: %v", err)
	}
	t2, err := d.CreateTask(p.ID, "Task 2", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask 2: %v", err)
	}
	if t1.Position != 1000 {
		t.Errorf("Task1 position: got %f, want 1000", t1.Position)
	}
	if t2.Position != 2000 {
		t.Errorf("Task2 position: got %f, want 2000", t2.Position)
	}

	// Task in different column -> starts at 1000 (scoped to project_id+status)
	t3, err := d.CreateTask(p.ID, "Task 3", "", "in_progress", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask 3: %v", err)
	}
	if t3.Position != 1000 {
		t.Errorf("Task3 (different status) position: got %f, want 1000", t3.Position)
	}
}

func TestListTasks(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	_, err := d.CreateTask(p.ID, "First", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask first: %v", err)
	}
	_, err = d.CreateTask(p.ID, "Second", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask second: %v", err)
	}

	tasks, err := d.ListTasks(p.ID, false)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Title != "First" {
		t.Errorf("first task: got %q, want First", tasks[0].Title)
	}
	if tasks[1].Title != "Second" {
		t.Errorf("second task: got %q, want Second", tasks[1].Title)
	}
	if tasks[0].Position >= tasks[1].Position {
		t.Errorf("tasks not ordered by position: %f >= %f", tasks[0].Position, tasks[1].Position)
	}
}

func TestGetTask_NotFound(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	_, err := d.GetTask(9999, p.ID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestGetTask_WrongProject(t *testing.T) {
	d := openTestDB(t)
	p1 := createTestProject(t, d, "proj1")
	p2 := createTestProject(t, d, "proj2")

	task, err := d.CreateTask(p1.ID, "Task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	_, err = d.GetTask(task.ID, p2.ID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows for wrong project, got %v", err)
	}
}

func TestUpdateTask(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	task, err := d.CreateTask(p.ID, "Original", "old desc", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	origUpdatedAt := task.UpdatedAt
	time.Sleep(1100 * time.Millisecond)

	updated, err := d.UpdateTask(task.ID, p.ID, "Updated", "new desc", "in_progress", nil, nil, false, nil)
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if updated.Title != "Updated" {
		t.Errorf("Title: got %q, want Updated", updated.Title)
	}
	if updated.Description != "new desc" {
		t.Errorf("Description: got %q, want 'new desc'", updated.Description)
	}
	if updated.Status != "in_progress" {
		t.Errorf("Status: got %q, want in_progress", updated.Status)
	}
	if updated.UpdatedAt <= origUpdatedAt {
		t.Errorf("updated_at did not advance: orig=%d, new=%d", origUpdatedAt, updated.UpdatedAt)
	}
}

func TestDeleteTask(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	task, err := d.CreateTask(p.ID, "To Delete", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	label, err := d.CreateLabel(p.ID, "bug", "#ff0000")
	if err != nil {
		t.Fatalf("CreateLabel: %v", err)
	}
	if err := d.SetTaskLabels(task.ID, []int64{label.ID}); err != nil {
		t.Fatalf("SetTaskLabels: %v", err)
	}

	if err := d.DeleteTask(task.ID, p.ID); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}

	_, err = d.GetTask(task.ID, p.ID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected ErrNoRows after delete, got %v", err)
	}

	var count int
	if err := d.db.QueryRow(`SELECT COUNT(*) FROM task_labels WHERE task_id = ?`, task.ID).Scan(&count); err != nil {
		t.Fatalf("count task_labels: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 task_labels after delete, got %d", count)
	}
}

func TestRepositionTask(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	t1, _ := d.CreateTask(p.ID, "A", "", "planning", nil, nil, nil) // 1000
	t2, _ := d.CreateTask(p.ID, "B", "", "planning", nil, nil, nil) // 2000
	t3, _ := d.CreateTask(p.ID, "C", "", "planning", nil, nil, nil) // 3000
	t4, _ := d.CreateTask(p.ID, "D", "", "planning", nil, nil, nil) // 4000

	// Case 1: both nil -> append to max+1000 (max=4000, new=5000)
	if err := d.RepositionTask(t4.ID, p.ID, nil, nil); err != nil {
		t.Fatalf("reposition both nil: %v", err)
	}
	t4Updated, _ := d.GetTask(t4.ID, p.ID)
	if t4Updated.Position != 5000 {
		t.Errorf("case both nil: got position %f, want 5000", t4Updated.Position)
	}

	// Case 2: beforeID nil, afterID set -> prepend (position = afterCard.position / 2)
	// t1.position=1000 -> new = 500
	if err := d.RepositionTask(t4.ID, p.ID, nil, &t1.ID); err != nil {
		t.Fatalf("reposition prepend: %v", err)
	}
	t4Updated, _ = d.GetTask(t4.ID, p.ID)
	if t4Updated.Position != 500 {
		t.Errorf("case prepend: got position %f, want 500", t4Updated.Position)
	}

	// Case 3: afterID nil, beforeID set -> append after (position = beforeCard.position + 1000)
	// t2.position=2000 -> new = 3000
	if err := d.RepositionTask(t4.ID, p.ID, &t2.ID, nil); err != nil {
		t.Fatalf("reposition append-after: %v", err)
	}
	t4Updated, _ = d.GetTask(t4.ID, p.ID)
	if t4Updated.Position != 3000 {
		t.Errorf("case append-after: got position %f, want 3000", t4Updated.Position)
	}

	// Case 4: both set -> midpoint
	// t2.position=2000, t3.position=3000 -> midpoint = 2500
	if err := d.RepositionTask(t4.ID, p.ID, &t2.ID, &t3.ID); err != nil {
		t.Fatalf("reposition midpoint: %v", err)
	}
	t4Updated, _ = d.GetTask(t4.ID, p.ID)
	if t4Updated.Position != 2500 {
		t.Errorf("case midpoint: got position %f, want 2500", t4Updated.Position)
	}

	_ = t1
	_ = t3
}

func TestSetTaskLabels(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	task, _ := d.CreateTask(p.ID, "Task", "", "planning", nil, nil, nil)
	l1, _ := d.CreateLabel(p.ID, "bug", "#f00")
	l2, _ := d.CreateLabel(p.ID, "feature", "#0f0")
	l3, _ := d.CreateLabel(p.ID, "urgent", "#00f")

	if err := d.SetTaskLabels(task.ID, []int64{l1.ID, l2.ID}); err != nil {
		t.Fatalf("SetTaskLabels [l1, l2]: %v", err)
	}
	labels, _ := d.GetTaskLabels(task.ID)
	if len(labels) != 2 {
		t.Fatalf("expected 2 labels, got %d", len(labels))
	}

	// Replace with [l3] -- must not append, must replace
	if err := d.SetTaskLabels(task.ID, []int64{l3.ID}); err != nil {
		t.Fatalf("SetTaskLabels [l3]: %v", err)
	}
	labels, _ = d.GetTaskLabels(task.ID)
	if len(labels) != 1 {
		t.Fatalf("expected 1 label after replace, got %d", len(labels))
	}
	if labels[0].ID != l3.ID {
		t.Errorf("expected label l3 (ID=%d), got ID=%d", l3.ID, labels[0].ID)
	}

	// Set to empty -- clears all
	if err := d.SetTaskLabels(task.ID, []int64{}); err != nil {
		t.Fatalf("SetTaskLabels []: %v", err)
	}
	labels, _ = d.GetTaskLabels(task.ID)
	if len(labels) != 0 {
		t.Fatalf("expected 0 labels after clear, got %d", len(labels))
	}
}

func TestListTasks_IncludeArchived(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	t1, err := d.CreateTask(p.ID, "Active", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask active: %v", err)
	}
	t2, err := d.CreateTask(p.ID, "Archived", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask archived: %v", err)
	}

	// Archive the second task directly.
	if _, err := d.db.Exec(`UPDATE tasks SET archived = 1 WHERE id = ?`, t2.ID); err != nil {
		t.Fatalf("archive task: %v", err)
	}

	// Default: exclude archived.
	tasks, err := d.ListTasks(p.ID, false)
	if err != nil {
		t.Fatalf("ListTasks(false): %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("includeArchived=false: expected 1 task, got %d", len(tasks))
	}
	if len(tasks) > 0 && tasks[0].ID != t1.ID {
		t.Errorf("expected active task ID=%d, got %d", t1.ID, tasks[0].ID)
	}

	// Include archived.
	tasks, err = d.ListTasks(p.ID, true)
	if err != nil {
		t.Fatalf("ListTasks(true): %v", err)
	}
	if len(tasks) != 2 {
		t.Errorf("includeArchived=true: expected 2 tasks, got %d", len(tasks))
	}
}

func TestUpdateTask_Archived(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	task, err := d.CreateTask(p.ID, "Task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if task.Archived {
		t.Error("new task should not be archived")
	}

	updated, err := d.UpdateTask(task.ID, p.ID, task.Title, task.Description, task.Status, nil, nil, true, nil)
	if err != nil {
		t.Fatalf("UpdateTask archived=true: %v", err)
	}
	if !updated.Archived {
		t.Error("Archived should be true after update")
	}
}

func TestUpdateTask_ParentID(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	parent, err := d.CreateTask(p.ID, "Parent", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask parent: %v", err)
	}
	child, err := d.CreateTask(p.ID, "Child", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask child: %v", err)
	}

	// Set parent.
	updated, err := d.UpdateTask(child.ID, p.ID, child.Title, child.Description, child.Status, nil, nil, false, &parent.ID)
	if err != nil {
		t.Fatalf("UpdateTask set parentID: %v", err)
	}
	if updated.ParentID == nil || *updated.ParentID != parent.ID {
		t.Errorf("ParentID: got %v, want %d", updated.ParentID, parent.ID)
	}

	// Clear parent with sentinel 0.
	zero := int64(0)
	updated, err = d.UpdateTask(child.ID, p.ID, child.Title, child.Description, child.Status, nil, nil, false, &zero)
	if err != nil {
		t.Fatalf("UpdateTask clear parentID: %v", err)
	}
	if updated.ParentID != nil {
		t.Errorf("ParentID: expected nil after clear, got %v", updated.ParentID)
	}
}

func TestCountChildren(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	parent, err := d.CreateTask(p.ID, "Parent", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask parent: %v", err)
	}
	c1, err := d.CreateTask(p.ID, "Child1", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask child1: %v", err)
	}
	c2, err := d.CreateTask(p.ID, "Child2", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask child2: %v", err)
	}

	if _, err := d.UpdateTask(c1.ID, p.ID, c1.Title, c1.Description, c1.Status, nil, nil, false, &parent.ID); err != nil {
		t.Fatalf("set parent for c1: %v", err)
	}
	if _, err := d.UpdateTask(c2.ID, p.ID, c2.Title, c2.Description, c2.Status, nil, nil, false, &parent.ID); err != nil {
		t.Fatalf("set parent for c2: %v", err)
	}

	count, err := d.CountChildren(parent.ID)
	if err != nil {
		t.Fatalf("CountChildren: %v", err)
	}
	if count != 2 {
		t.Errorf("CountChildren: got %d, want 2", count)
	}
}

func TestBulkCountChildren(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	parent, err := d.CreateTask(p.ID, "Parent", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask parent: %v", err)
	}
	c1, err := d.CreateTask(p.ID, "Child1", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask child1: %v", err)
	}
	c2, err := d.CreateTask(p.ID, "Child2", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask child2: %v", err)
	}

	if _, err := d.UpdateTask(c1.ID, p.ID, c1.Title, c1.Description, c1.Status, nil, nil, false, &parent.ID); err != nil {
		t.Fatalf("set parent for c1: %v", err)
	}
	if _, err := d.UpdateTask(c2.ID, p.ID, c2.Title, c2.Description, c2.Status, nil, nil, false, &parent.ID); err != nil {
		t.Fatalf("set parent for c2: %v", err)
	}

	m, err := d.BulkCountChildren([]int64{parent.ID, c1.ID})
	if err != nil {
		t.Fatalf("BulkCountChildren: %v", err)
	}
	if m[parent.ID] != 2 {
		t.Errorf("BulkCountChildren[parent]: got %d, want 2", m[parent.ID])
	}
	// c1 has no children — absent from map is equivalent to 0.
	if m[c1.ID] != 0 {
		t.Errorf("BulkCountChildren[c1]: got %d, want 0", m[c1.ID])
	}
}

func TestBulkCountChildren_Empty(t *testing.T) {
	d := openTestDB(t)

	m, err := d.BulkCountChildren(nil)
	if err != nil {
		t.Fatalf("BulkCountChildren(nil): %v", err)
	}
	if m == nil {
		t.Error("BulkCountChildren(nil): expected non-nil map")
	}
	if len(m) != 0 {
		t.Errorf("BulkCountChildren(nil): expected empty map, got %v", m)
	}
}

func TestSchemaIdempotent(t *testing.T) {
	d := openTestDB(t)

	// Call applySchema a second time — must not error (duplicate column name is swallowed).
	if err := applySchema(d.db); err != nil {
		t.Errorf("second applySchema call failed: %v", err)
	}
}

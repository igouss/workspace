package kanban_test

import (
	"testing"

	"workspace-manager/internal/kanban"
)

func TestStoreCreateAndList(t *testing.T) {
	dir := t.TempDir()
	store, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	task, err := store.Create("Do the thing", "some description", kanban.StatusPlanning)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if task.ID == 0 {
		t.Error("expected non-zero ID")
	}

	tasks := store.List()
	if len(tasks) != 1 {
		t.Fatalf("List: got %d tasks, want 1", len(tasks))
	}
	if tasks[0].Title != "Do the thing" {
		t.Errorf("title: got %q, want %q", tasks[0].Title, "Do the thing")
	}
}

func TestStoreInvalidStatus(t *testing.T) {
	dir := t.TempDir()
	store, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	_, err = store.Create("Whatever", "", "not_a_status")
	if err == nil {
		t.Error("expected error for invalid status, got nil")
	}
}

func TestStorePersistence(t *testing.T) {
	dir := t.TempDir()

	store1, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	task, err := store1.Create("Persist me", "", kanban.StatusInProgress)
	if err != nil {
		t.Fatal(err)
	}

	// New store from same dir — must see the task
	store2, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	tasks := store2.List()
	if len(tasks) != 1 {
		t.Fatalf("after reload: got %d tasks, want 1", len(tasks))
	}
	if tasks[0].ID != task.ID {
		t.Errorf("ID mismatch: got %d, want %d", tasks[0].ID, task.ID)
	}
	if tasks[0].Title != "Persist me" {
		t.Errorf("title mismatch: got %q, want %q", tasks[0].Title, "Persist me")
	}
}

func TestStoreUpdate(t *testing.T) {
	dir := t.TempDir()
	store, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	task, err := store.Create("Old title", "old desc", kanban.StatusPlanning)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := store.Update(task.ID, "New title", "new desc", kanban.StatusDone)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Title != "New title" {
		t.Errorf("title: got %q, want %q", updated.Title, "New title")
	}
	if updated.Description != "new desc" {
		t.Errorf("description: got %q, want %q", updated.Description, "new desc")
	}
	if updated.Status != kanban.StatusDone {
		t.Errorf("status: got %q, want %q", updated.Status, kanban.StatusDone)
	}
	if updated.UpdatedAt <= task.CreatedAt-1 {
		// UpdatedAt should be >= CreatedAt; allow equal (same second)
		t.Errorf("UpdatedAt %d should be >= CreatedAt %d", updated.UpdatedAt, task.CreatedAt)
	}
}

func TestStoreDelete(t *testing.T) {
	dir := t.TempDir()
	store, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	task, err := store.Create("Delete me", "", kanban.StatusPlanning)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Delete(task.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	tasks := store.List()
	if len(tasks) != 0 {
		t.Errorf("after delete: got %d tasks, want 0", len(tasks))
	}
}

func TestStoreDeleteNotFound(t *testing.T) {
	dir := t.TempDir()
	store, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Delete(9999)
	if err == nil {
		t.Error("expected error deleting non-existent task, got nil")
	}
}

func TestStoreIDIncrement(t *testing.T) {
	dir := t.TempDir()
	store, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]int, 3)
	for i := range ids {
		task, err := store.Create("Task", "", kanban.StatusPlanning)
		if err != nil {
			t.Fatalf("Create %d: %v", i, err)
		}
		ids[i] = task.ID
	}

	if ids[0] != 1 || ids[1] != 2 || ids[2] != 3 {
		t.Errorf("IDs: got %v, want [1 2 3]", ids)
	}
}

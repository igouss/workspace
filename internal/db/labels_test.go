package db

import (
	"errors"
	"testing"
)

func TestCreateLabel(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	label, err := d.CreateLabel(p.ID, "bug", "#ff0000")
	if err != nil {
		t.Fatalf("CreateLabel: %v", err)
	}
	if label.ID == 0 {
		t.Error("expected non-zero label ID")
	}
	if label.ProjectID != p.ID {
		t.Errorf("ProjectID: got %d, want %d", label.ProjectID, p.ID)
	}
	if label.Name != "bug" {
		t.Errorf("Name: got %q, want bug", label.Name)
	}
	if label.Color != "#ff0000" {
		t.Errorf("Color: got %q, want #ff0000", label.Color)
	}
}

func TestCreateLabel_Duplicate(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	if _, err := d.CreateLabel(p.ID, "bug", "#ff0000"); err != nil {
		t.Fatalf("first CreateLabel: %v", err)
	}

	_, err := d.CreateLabel(p.ID, "bug", "#0000ff")
	if !errors.Is(err, ErrLabelExists) {
		t.Errorf("expected ErrLabelExists on duplicate, got %v", err)
	}
}

func TestCreateLabel_DifferentProject(t *testing.T) {
	d := openTestDB(t)
	p1 := createTestProject(t, d, "proj1")
	p2 := createTestProject(t, d, "proj2")

	if _, err := d.CreateLabel(p1.ID, "bug", "#ff0000"); err != nil {
		t.Fatalf("CreateLabel p1: %v", err)
	}

	l2, err := d.CreateLabel(p2.ID, "bug", "#00ff00")
	if err != nil {
		t.Fatalf("CreateLabel p2 (should succeed): %v", err)
	}
	if l2.ProjectID != p2.ID {
		t.Errorf("ProjectID: got %d, want %d", l2.ProjectID, p2.ID)
	}
}

func TestListLabels(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	l1, _ := d.CreateLabel(p.ID, "alpha", "#aaa")
	l2, _ := d.CreateLabel(p.ID, "beta", "#bbb")
	l3, _ := d.CreateLabel(p.ID, "gamma", "#ccc")

	labels, err := d.ListLabels(p.ID)
	if err != nil {
		t.Fatalf("ListLabels: %v", err)
	}
	if len(labels) != 3 {
		t.Fatalf("expected 3 labels, got %d", len(labels))
	}
	if labels[0].ID != l1.ID || labels[1].ID != l2.ID || labels[2].ID != l3.ID {
		t.Errorf("labels not ordered by id: got %v", []int64{labels[0].ID, labels[1].ID, labels[2].ID})
	}
}

func TestDeleteLabel(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	label, _ := d.CreateLabel(p.ID, "bug", "#ff0000")
	task, _ := d.CreateTask(p.ID, "Task", "", "planning", nil, nil, nil)
	_ = d.SetTaskLabels(task.ID, []int64{label.ID})

	if err := d.DeleteLabel(label.ID, p.ID); err != nil {
		t.Fatalf("DeleteLabel: %v", err)
	}

	labels, _ := d.ListLabels(p.ID)
	for _, l := range labels {
		if l.ID == label.ID {
			t.Error("label still exists after delete")
		}
	}

	var count int
	if err := d.db.QueryRow(`SELECT COUNT(*) FROM task_labels WHERE label_id = ?`, label.ID).Scan(&count); err != nil {
		t.Fatalf("count task_labels: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 task_labels after label delete, got %d", count)
	}
}

func TestListTaskLabels_Empty(t *testing.T) {
	d := openTestDB(t)

	result, err := d.ListTaskLabels([]int64{})
	if err != nil {
		t.Fatalf("ListTaskLabels empty: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty map, got %v", result)
	}

	result, err = d.ListTaskLabels(nil)
	if err != nil {
		t.Fatalf("ListTaskLabels nil: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty map for nil input, got %v", result)
	}
}

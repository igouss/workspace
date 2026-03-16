package db

import (
	"testing"
)

func TestCreateComment(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")
	task, err := d.CreateTask(p.ID, "Task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	c, err := d.CreateComment(task.ID, "agent", "assistant", "hello world", "agent_message")
	if err != nil {
		t.Fatalf("CreateComment: %v", err)
	}

	if c.ID == 0 {
		t.Error("expected non-zero comment ID")
	}
	if c.TaskID != task.ID {
		t.Errorf("TaskID: got %d, want %d", c.TaskID, task.ID)
	}
	if c.Author != "agent" {
		t.Errorf("Author: got %q, want %q", c.Author, "agent")
	}
	if c.Role != "assistant" {
		t.Errorf("Role: got %q, want %q", c.Role, "assistant")
	}
	if c.Body != "hello world" {
		t.Errorf("Body: got %q, want %q", c.Body, "hello world")
	}
	if c.CommentType != "agent_message" {
		t.Errorf("CommentType: got %q, want %q", c.CommentType, "agent_message")
	}
	if c.CreatedAt.IsZero() {
		t.Error("CreatedAt should be non-zero")
	}
}

func TestListComments(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")
	task, err := d.CreateTask(p.ID, "Task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	bodies := []string{"first", "second", "third"}
	for _, body := range bodies {
		if _, err := d.CreateComment(task.ID, "user", "user", body, "user"); err != nil {
			t.Fatalf("CreateComment %q: %v", body, err)
		}
	}

	comments, err := d.ListComments(task.ID)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 3 {
		t.Fatalf("expected 3 comments, got %d", len(comments))
	}

	// Verify ASC order by id and correct task_id.
	for i, c := range comments {
		if c.Body != bodies[i] {
			t.Errorf("comment[%d].Body: got %q, want %q", i, c.Body, bodies[i])
		}
		if c.TaskID != task.ID {
			t.Errorf("comment[%d].TaskID: got %d, want %d", i, c.TaskID, task.ID)
		}
	}
	if comments[0].ID >= comments[1].ID || comments[1].ID >= comments[2].ID {
		t.Error("comments not in ascending ID order")
	}
}

func TestListComments_Empty(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")
	task, err := d.CreateTask(p.ID, "Task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	comments, err := d.ListComments(task.ID)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if comments == nil {
		t.Error("ListComments should return non-nil empty slice, got nil")
	}
	if len(comments) != 0 {
		t.Errorf("expected 0 comments, got %d", len(comments))
	}
}

func TestListComments_TaskIsolation(t *testing.T) {
	d := openTestDB(t)
	p := createTestProject(t, d, "proj")

	task1, err := d.CreateTask(p.ID, "Task 1", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask task1: %v", err)
	}
	task2, err := d.CreateTask(p.ID, "Task 2", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask task2: %v", err)
	}

	// Add comments only to task1.
	if _, err := d.CreateComment(task1.ID, "user", "user", "only for task1", "user"); err != nil {
		t.Fatalf("CreateComment task1: %v", err)
	}

	// task2 must see zero comments.
	comments, err := d.ListComments(task2.ID)
	if err != nil {
		t.Fatalf("ListComments task2: %v", err)
	}
	if len(comments) != 0 {
		t.Errorf("task2 isolation: expected 0 comments, got %d", len(comments))
	}

	// task1 must see its comment.
	comments, err = d.ListComments(task1.ID)
	if err != nil {
		t.Fatalf("ListComments task1: %v", err)
	}
	if len(comments) != 1 {
		t.Errorf("task1: expected 1 comment, got %d", len(comments))
	}
}

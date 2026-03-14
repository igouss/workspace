package db

import (
	"database/sql"
	"errors"
	"testing"
)

// TestFindOrCreateProjectNew verifies that FindOrCreateProject inserts a new
// project and returns a row with a non-zero ID.
func TestFindOrCreateProjectNew(t *testing.T) {
	d := openTestDB(t)

	p, err := d.FindOrCreateProject("myproject", "/home/user/myproject")
	if err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}
	if p.ID == 0 {
		t.Error("expected non-zero project ID")
	}
	if p.Name != "myproject" {
		t.Errorf("name: got %q, want %q", p.Name, "myproject")
	}
	if p.Path != "/home/user/myproject" {
		t.Errorf("path: got %q, want %q", p.Path, "/home/user/myproject")
	}
}

// TestFindOrCreateProjectIdempotent verifies that two calls with the same name
// return the same project ID (no duplicate row is inserted).
func TestFindOrCreateProjectIdempotent(t *testing.T) {
	d := openTestDB(t)

	p1, err := d.FindOrCreateProject("alpha", "/path/alpha")
	if err != nil {
		t.Fatalf("first FindOrCreateProject: %v", err)
	}
	p2, err := d.FindOrCreateProject("alpha", "/path/alpha")
	if err != nil {
		t.Fatalf("second FindOrCreateProject: %v", err)
	}
	if p1.ID != p2.ID {
		t.Errorf("ID not idempotent: first=%d second=%d", p1.ID, p2.ID)
	}
}

// TestFindOrCreateProjectDistinctIDs verifies that two distinct project names
// produce distinct IDs.
func TestFindOrCreateProjectDistinctIDs(t *testing.T) {
	d := openTestDB(t)

	p1, err := d.FindOrCreateProject("proj-a", "/path/a")
	if err != nil {
		t.Fatalf("FindOrCreateProject proj-a: %v", err)
	}
	p2, err := d.FindOrCreateProject("proj-b", "/path/b")
	if err != nil {
		t.Fatalf("FindOrCreateProject proj-b: %v", err)
	}
	if p1.ID == p2.ID {
		t.Errorf("expected distinct IDs, both got %d", p1.ID)
	}
}

// TestListProjectsReturnsAll verifies that ListProjects returns all inserted projects.
func TestListProjectsReturnsAll(t *testing.T) {
	d := openTestDB(t)

	if _, err := d.FindOrCreateProject("p1", "/path/p1"); err != nil {
		t.Fatalf("FindOrCreateProject p1: %v", err)
	}
	if _, err := d.FindOrCreateProject("p2", "/path/p2"); err != nil {
		t.Fatalf("FindOrCreateProject p2: %v", err)
	}

	projects, err := d.ListProjects()
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	// The test DB may have the "workspace" project inserted by MigrateFromJSON —
	// we only care that our 2 projects are present.
	names := make(map[string]bool)
	for _, p := range projects {
		names[p.Name] = true
	}
	for _, want := range []string{"p1", "p2"} {
		if !names[want] {
			t.Errorf("ListProjects: missing project %q", want)
		}
	}
}

// TestListProjectsOrderedByID verifies that ListProjects returns rows in
// insertion (id) order.
func TestListProjectsOrderedByID(t *testing.T) {
	d := openTestDB(t)

	names := []string{"zzz", "aaa", "mmm"}
	for _, n := range names {
		if _, err := d.FindOrCreateProject(n, "/path/"+n); err != nil {
			t.Fatalf("FindOrCreateProject %s: %v", n, err)
		}
	}

	projects, err := d.ListProjects()
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}

	// Verify IDs are non-decreasing.
	for i := 1; i < len(projects); i++ {
		if projects[i].ID <= projects[i-1].ID {
			t.Errorf("projects not ordered by id: [%d].ID=%d >= [%d].ID=%d",
				i-1, projects[i-1].ID, i, projects[i].ID)
		}
	}
}

func TestFindProjectByName(t *testing.T) {
	d := openTestDB(t)

	p, err := d.FindOrCreateProject("myproj", "/path/myproj")
	if err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// Hit
	found, err := d.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName hit: %v", err)
	}
	if found.ID != p.ID {
		t.Errorf("ID: got %d, want %d", found.ID, p.ID)
	}
	if found.Name != "myproj" {
		t.Errorf("Name: got %q, want myproj", found.Name)
	}

	// Miss
	_, err = d.FindProjectByName("nonexistent")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("miss: expected sql.ErrNoRows, got %v", err)
	}
}

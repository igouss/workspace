package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"workspace-manager/internal/db"
	"workspace-manager/internal/kanban"
	"workspace-manager/internal/manager"
	"workspace-manager/internal/server"
)

// newTestServer creates a test HTTP server wired with a temp DB and a temp
// projectsRoot that contains two fake git repos: "alpha" and "beta".
func newTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()

	// Open a temp file-backed SQLite DB (matches db_test.go pattern)
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	// Create a temp projectsRoot with two fake git repos
	projectsRoot := t.TempDir()
	for _, repo := range []string{"alpha", "beta"} {
		repoPath := filepath.Join(projectsRoot, repo)
		if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0o755); err != nil {
			t.Fatalf("mkdir %s/.git: %v", repo, err)
		}
	}

	store, err := kanban.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mgr := manager.New()
	srv := server.New(mgr, []byte("<html>ok</html>"), store, database, projectsRoot)
	return httptest.NewServer(srv), projectsRoot
}

func TestServeIndex(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /workspace: got %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Errorf("Content-Type: got %q, want text/html", ct)
	}
}

func TestServeIndexTrailingSlash(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /workspace/: got %d, want 200", resp.StatusCode)
	}
}

func TestTasksEmpty(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /workspace/api/tasks: got %d, want 200", resp.StatusCode)
	}

	var tasks []interface{}
	if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected empty array, got %d tasks", len(tasks))
	}
}

func TestTaskCreate(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	body := `{"title":"Fix the 502","status":"planning"}`
	resp, err := http.Post(ts.URL+"/workspace/api/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("POST /workspace/api/tasks: got %d, want 201", resp.StatusCode)
	}

	var task kanban.Task
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if task.ID == 0 {
		t.Error("expected non-zero task ID")
	}
	if task.Title != "Fix the 502" {
		t.Errorf("title: got %q, want %q", task.Title, "Fix the 502")
	}
	if task.Status != kanban.StatusPlanning {
		t.Errorf("status: got %q, want %q", task.Status, kanban.StatusPlanning)
	}
}

func TestTaskCreateInvalidStatus(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	body := `{"title":"Something","status":"garbage"}`
	resp, err := http.Post(ts.URL+"/workspace/api/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("POST with invalid status: got %d, want 400", resp.StatusCode)
	}
}

func TestTaskCreateMissingTitle(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	body := `{"status":"planning"}`
	resp, err := http.Post(ts.URL+"/workspace/api/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("POST with missing title: got %d, want 400", resp.StatusCode)
	}
}

func TestTaskUpdate(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	// Create first
	body := `{"title":"Original","status":"planning"}`
	resp, err := http.Post(ts.URL+"/workspace/api/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var created kanban.Task
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	// Update it
	updateBody := `{"title":"Updated","status":"in_progress"}`
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/workspace/api/tasks/1", strings.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	updateResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer updateResp.Body.Close()

	if updateResp.StatusCode != http.StatusOK {
		t.Errorf("PUT /workspace/api/tasks/1: got %d, want 200", updateResp.StatusCode)
	}

	var updated kanban.Task
	if err := json.NewDecoder(updateResp.Body).Decode(&updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.Title != "Updated" {
		t.Errorf("updated title: got %q, want %q", updated.Title, "Updated")
	}
	if updated.Status != kanban.StatusInProgress {
		t.Errorf("updated status: got %q, want %q", updated.Status, kanban.StatusInProgress)
	}
}

func TestTaskDelete(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	// Create first
	body := `{"title":"To Delete","status":"planning"}`
	resp, err := http.Post(ts.URL+"/workspace/api/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	// Delete it
	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/workspace/api/tasks/1", nil)
	delResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer delResp.Body.Close()

	if delResp.StatusCode != http.StatusNoContent {
		t.Errorf("DELETE /workspace/api/tasks/1: got %d, want 204", delResp.StatusCode)
	}
}

func TestTaskNotFound(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/workspace/api/tasks/9999", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("DELETE non-existent task: got %d, want 404", resp.StatusCode)
	}
}

func TestCORSHeaders(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	origin := resp.Header.Get("Access-Control-Allow-Origin")
	if origin != "*" {
		t.Errorf("Access-Control-Allow-Origin: got %q, want %q", origin, "*")
	}
}

func TestCORSPreflight(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodOptions, ts.URL+"/workspace/api/tasks", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("OPTIONS preflight: got %d, want 204", resp.StatusCode)
	}

	methods := resp.Header.Get("Access-Control-Allow-Methods")
	if !strings.Contains(methods, "PUT") {
		t.Errorf("Access-Control-Allow-Methods: got %q, want it to include PUT", methods)
	}
}

func TestUnknownPath(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	// Must be 404, NOT 502 — if the server dies/panics on unknown paths, Caddy returns 502
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET unknown API path: got %d, want 404 (a 502 means server is broken)", resp.StatusCode)
	}
}

// TestProjectsList verifies GET /workspace/api/projects returns 200 with a
// JSON array containing name/path/active fields for each discovered git repo.
func TestProjectsList(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/projects")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /workspace/api/projects: got %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type: got %q, want application/json", ct)
	}

	var projects []struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Active bool   `json:"active"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// newTestServer creates "alpha" and "beta"
	if len(projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(projects))
	}

	// Alphabetical order: alpha, beta
	if projects[0].Name != "alpha" {
		t.Errorf("projects[0].Name: got %q, want %q", projects[0].Name, "alpha")
	}
	if projects[1].Name != "beta" {
		t.Errorf("projects[1].Name: got %q, want %q", projects[1].Name, "beta")
	}

	// path must be non-empty
	for _, p := range projects {
		if p.Path == "" {
			t.Errorf("project %q: path is empty", p.Name)
		}
	}

	// No ?active= param — all active flags must be false
	for _, p := range projects {
		if p.Active {
			t.Errorf("project %q: active should be false when no ?active= param", p.Name)
		}
	}
}

// TestProjectsListActiveParam verifies the ?active=name query param sets the
// Active flag correctly on the matching project.
func TestProjectsListActiveParam(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/projects?active=alpha")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /workspace/api/projects?active=alpha: got %d, want 200", resp.StatusCode)
	}

	var projects []struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Active bool   `json:"active"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(projects))
	}

	// alpha must be active, beta must not
	for _, p := range projects {
		switch p.Name {
		case "alpha":
			if !p.Active {
				t.Errorf("project %q: expected active=true", p.Name)
			}
		case "beta":
			if p.Active {
				t.Errorf("project %q: expected active=false", p.Name)
			}
		}
	}
}

// TestProjectSessionsNotFound verifies GET /workspace/api/projects/missing/sessions
// returns 200 with an empty list (not a 500). The manager returns an empty slice
// when no tmux sessions exist for the given project prefix.
func TestProjectSessionsNotFound(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/projects/missing/sessions")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /workspace/api/projects/missing/sessions: got %d, want 200", resp.StatusCode)
	}

	var sessions []interface{}
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(sessions) != 0 {
		t.Errorf("expected empty sessions list, got %d", len(sessions))
	}
}

// TestProjectSessionsPost verifies POST /workspace/api/projects/{name}/sessions
// requires tmux — skipped in CI.
func TestProjectSessionsPost(t *testing.T) {
	t.Skip("requires tmux")
}

// TestProjectSessionDelete verifies DELETE /workspace/api/projects/{name}/sessions/{session}
// requires tmux — skipped in CI.
func TestProjectSessionDelete(t *testing.T) {
	t.Skip("requires tmux")
}

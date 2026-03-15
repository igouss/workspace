package server_test

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"workspace-manager/internal/db"
	"workspace-manager/internal/kanban"
	"workspace-manager/internal/manager"
	"workspace-manager/internal/server"
	"workspace-manager/internal/sse"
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
	srv := server.New(mgr, fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}, store, database, projectsRoot, sse.NewBroker())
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

	// SPA routing: unknown /workspace/* paths serve index.html (200), not 404.
	// A 502 means the server died/panicked — that's the real failure mode to guard against.
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET unknown API path: got %d, want 200 (SPA fallback); a 502 means server is broken", resp.StatusCode)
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

// ── Kanban v2 integration tests ───────────────────────────────────────────────

// newTestServerWithDB is like newTestServer but also returns the *db.DB so
// tests can seed data directly (e.g. FindOrCreateProject).
func newTestServerWithDB(t *testing.T) (*httptest.Server, *db.DB) {
	t.Helper()

	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { database.Close() })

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
	srv := server.New(mgr, fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}, store, database, projectsRoot, sse.NewBroker())
	return httptest.NewServer(srv), database
}

// TestGetUsers verifies GET /workspace/api/users returns a JSON array.
func TestGetUsers(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	// Seed a user
	if _, err := database.FindOrCreate("alice@example.com", "Alice"); err != nil {
		t.Fatalf("FindOrCreate: %v", err)
	}

	resp, err := http.Get(ts.URL + "/workspace/api/users")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /workspace/api/users: got %d, want 200", resp.StatusCode)
	}

	var users []struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(users) == 0 {
		t.Error("expected at least one user")
	}
	if users[0].Login != "alice@example.com" {
		t.Errorf("login: got %q, want alice@example.com", users[0].Login)
	}
}

// TestProjectTasks_Empty verifies GET tasks on a known project returns [].
func TestProjectTasks_Empty(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET tasks: got %d, want 200", resp.StatusCode)
	}

	var tasks []interface{}
	if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected empty array, got %d tasks", len(tasks))
	}
}

// TestProjectTasks_Create verifies POST creates a task with labels:[].
func TestProjectTasks_Create(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	body := `{"title":"Write tests","status":"planning"}`
	resp, err := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST tasks: got %d, want 201", resp.StatusCode)
	}

	var task struct {
		ID     int64       `json:"id"`
		Title  string      `json:"title"`
		Status string      `json:"status"`
		Labels interface{} `json:"labels"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if task.ID == 0 {
		t.Error("expected non-zero task ID")
	}
	if task.Title != "Write tests" {
		t.Errorf("title: got %q, want %q", task.Title, "Write tests")
	}
	if task.Labels == nil {
		t.Error("labels should not be nil (must be [])")
	}
}

// TestProjectTasks_CreateWithLabel verifies POST with label_ids returns labels populated.
func TestProjectTasks_CreateWithLabel(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	proj, err := database.FindOrCreateProject("myproj", "/tmp/myproj")
	if err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	label, err := database.CreateLabel(proj.ID, "bug", "#ff0000")
	if err != nil {
		t.Fatalf("CreateLabel: %v", err)
	}

	body := `{"title":"Fix bug","label_ids":[` + strconv.FormatInt(label.ID, 10) + `]}`
	resp, err := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST tasks with label: got %d, want 201", resp.StatusCode)
	}

	var task struct {
		Labels []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"labels"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(task.Labels) != 1 {
		t.Fatalf("expected 1 label, got %d", len(task.Labels))
	}
	if task.Labels[0].Name != "bug" {
		t.Errorf("label name: got %q, want bug", task.Labels[0].Name)
	}
}

// TestProjectTasks_Update verifies PUT changes title/status.
func TestProjectTasks_Update(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// Create task
	createResp, err := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json",
		strings.NewReader(`{"title":"Original","status":"planning"}`))
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	// Update it
	req, _ := http.NewRequest(http.MethodPut,
		ts.URL+"/workspace/api/projects/myproj/tasks/"+strconv.FormatInt(created.ID, 10),
		strings.NewReader(`{"title":"Updated","status":"in_progress"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT task: got %d, want 200", resp.StatusCode)
	}

	var updated struct {
		Title  string `json:"title"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&updated); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if updated.Title != "Updated" {
		t.Errorf("title: got %q, want Updated", updated.Title)
	}
	if updated.Status != "in_progress" {
		t.Errorf("status: got %q, want in_progress", updated.Status)
	}
}

// TestProjectTasks_Delete verifies DELETE returns 204 and subsequent GET omits it.
func TestProjectTasks_Delete(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// Create
	createResp, err := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json",
		strings.NewReader(`{"title":"To delete","status":"planning"}`))
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	// Delete
	req, _ := http.NewRequest(http.MethodDelete,
		ts.URL+"/workspace/api/projects/myproj/tasks/"+strconv.FormatInt(created.ID, 10), nil)
	delResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	delResp.Body.Close()

	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE task: got %d, want 204", delResp.StatusCode)
	}

	// List — must be empty
	listResp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer listResp.Body.Close()

	var tasks []interface{}
	json.NewDecoder(listResp.Body).Decode(&tasks)
	if len(tasks) != 0 {
		t.Errorf("expected no tasks after delete, got %d", len(tasks))
	}
}

// TestProjectTasks_Position creates two tasks, repositions the second before the first, confirms order.
func TestProjectTasks_Position(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// Create task A
	r1, _ := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json",
		strings.NewReader(`{"title":"A","status":"planning"}`))
	var taskA struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(r1.Body).Decode(&taskA)
	r1.Body.Close()

	// Create task B
	r2, _ := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json",
		strings.NewReader(`{"title":"B","status":"planning"}`))
	var taskB struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(r2.Body).Decode(&taskB)
	r2.Body.Close()

	// Move B before A: before_id=nil, after_id=taskA.ID
	patchBody := `{"after_id":` + strconv.FormatInt(taskA.ID, 10) + `}`
	req, _ := http.NewRequest(http.MethodPatch,
		ts.URL+"/workspace/api/projects/myproj/tasks/"+strconv.FormatInt(taskB.ID, 10)+"/position",
		strings.NewReader(patchBody))
	req.Header.Set("Content-Type", "application/json")
	patchResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	patchResp.Body.Close()

	if patchResp.StatusCode != http.StatusNoContent {
		t.Fatalf("PATCH position: got %d, want 204", patchResp.StatusCode)
	}

	// GET tasks — B should come before A (lower position)
	listResp, _ := http.Get(ts.URL + "/workspace/api/projects/myproj/tasks")
	defer listResp.Body.Close()

	var tasks []struct {
		ID    int64   `json:"id"`
		Title string  `json:"title"`
		Pos   float64 `json:"position"`
	}
	json.NewDecoder(listResp.Body).Decode(&tasks)

	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].ID != taskB.ID {
		t.Errorf("expected B first after reposition, got %q first", tasks[0].Title)
	}
}

// TestProjectLabels_CRUD verifies create, list, delete label flow.
func TestProjectLabels_CRUD(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// Create label
	createResp, err := http.Post(ts.URL+"/workspace/api/projects/myproj/labels", "application/json",
		strings.NewReader(`{"name":"urgent","color":"#ff0000"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer createResp.Body.Close()

	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST label: got %d, want 201", createResp.StatusCode)
	}

	var created struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	json.NewDecoder(createResp.Body).Decode(&created)
	if created.Name != "urgent" {
		t.Errorf("label name: got %q, want urgent", created.Name)
	}

	// List labels
	listResp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/labels")
	if err != nil {
		t.Fatal(err)
	}
	defer listResp.Body.Close()

	var labels []interface{}
	json.NewDecoder(listResp.Body).Decode(&labels)
	if len(labels) != 1 {
		t.Fatalf("expected 1 label, got %d", len(labels))
	}

	// Delete label
	req, _ := http.NewRequest(http.MethodDelete,
		ts.URL+"/workspace/api/projects/myproj/labels/"+strconv.FormatInt(created.ID, 10), nil)
	delResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	delResp.Body.Close()

	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE label: got %d, want 204", delResp.StatusCode)
	}

	// List again — must be empty
	listResp2, _ := http.Get(ts.URL + "/workspace/api/projects/myproj/labels")
	defer listResp2.Body.Close()
	var labels2 []interface{}
	json.NewDecoder(listResp2.Body).Decode(&labels2)
	if len(labels2) != 0 {
		t.Errorf("expected 0 labels after delete, got %d", len(labels2))
	}
}

// TestProjectLabels_Duplicate verifies POST same name twice returns 409.
func TestProjectLabels_Duplicate(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	body := `{"name":"dup","color":"#aabbcc"}`
	r1, _ := http.Post(ts.URL+"/workspace/api/projects/myproj/labels", "application/json", strings.NewReader(body))
	r1.Body.Close()
	if r1.StatusCode != http.StatusCreated {
		t.Fatalf("first POST: got %d, want 201", r1.StatusCode)
	}

	r2, _ := http.Post(ts.URL+"/workspace/api/projects/myproj/labels", "application/json", strings.NewReader(body))
	r2.Body.Close()
	if r2.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate POST: got %d, want 409", r2.StatusCode)
	}
}

// TestProjectTasks_NotFound verifies task route with unknown project returns 404.
func TestProjectTasks_NotFound(t *testing.T) {
	ts, _ := newTestServerWithDB(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/projects/doesnotexist/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET tasks unknown project: got %d, want 404", resp.StatusCode)
	}
}

// TestProjectLabels_NotFound verifies label route with unknown project returns 404.
func TestProjectLabels_NotFound(t *testing.T) {
	ts, _ := newTestServerWithDB(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/projects/doesnotexist/labels")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET labels unknown project: got %d, want 404", resp.StatusCode)
	}
}

// TestProjectEvents_SSE verifies the SSE endpoint streams a task_created event
// after a POST task. Uses httptest.NewServer (not ResponseRecorder) because
// the handler asserts http.Flusher.
func TestProjectEvents_SSE(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("evtproj", "/tmp/evtproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// Channel receives the first data: line from the SSE stream.
	dataLine := make(chan string, 1)

	// Connect to the SSE endpoint in a goroutine.
	go func() {
		resp, err := http.Get(ts.URL + "/workspace/api/projects/evtproj/events")
		if err != nil {
			return
		}
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data:") {
				select {
				case dataLine <- line:
				default:
				}
				return
			}
		}
	}()

	// Give the SSE goroutine a moment to register its subscription.
	time.Sleep(50 * time.Millisecond)

	// Trigger the mutation.
	body := `{"title":"SSE task","status":"planning"}`
	resp, err := http.Post(ts.URL+"/workspace/api/projects/evtproj/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST task: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST task: got %d, want 201", resp.StatusCode)
	}

	// Assert the SSE data: line arrives within 2s and contains task_created.
	select {
	case line := <-dataLine:
		if !strings.Contains(line, "task_created") {
			t.Errorf("SSE data line: got %q, want it to contain task_created", line)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout: no SSE event received within 2s")
	}
}

// ── T02: archive + parent_child + SSE tests ───────────────────────────────────

// TestProjectTasks_Create_NewFields verifies POST response includes parent_id:null,
// archived:false, child_count:0 after T02 wiring.
func TestProjectTasks_Create_NewFields(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	resp, err := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json",
		strings.NewReader(`{"title":"New Task","status":"planning"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST tasks: got %d, want 201", resp.StatusCode)
	}

	var task struct {
		ParentID   interface{} `json:"parent_id"`
		Archived   bool        `json:"archived"`
		ChildCount int         `json:"child_count"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if task.ParentID != nil {
		t.Errorf("parent_id: got %v, want null", task.ParentID)
	}
	if task.Archived {
		t.Error("archived: got true, want false")
	}
	if task.ChildCount != 0 {
		t.Errorf("child_count: got %d, want 0", task.ChildCount)
	}
}

// TestProjectTasks_Archive verifies the archive round-trip:
// PUT archive:true → excluded from default GET → visible in GET?include_archived=true.
func TestProjectTasks_Archive(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// 1. Create a task
	createResp, err := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json",
		strings.NewReader(`{"title":"Archive Me","status":"planning"}`))
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		ID     int64  `json:"id"`
		Title  string `json:"title"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	createResp.Body.Close()

	// 2. PUT archived:true — response must have archived:true
	putBody := `{"title":"Archive Me","description":"","status":"planning","archived":true}`
	req, _ := http.NewRequest(http.MethodPut,
		ts.URL+"/workspace/api/projects/myproj/tasks/"+strconv.FormatInt(created.ID, 10),
		strings.NewReader(putBody))
	req.Header.Set("Content-Type", "application/json")
	putResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT task: got %d, want 200", putResp.StatusCode)
	}
	var updated struct {
		Archived bool `json:"archived"`
	}
	if err := json.NewDecoder(putResp.Body).Decode(&updated); err != nil {
		t.Fatalf("decode PUT response: %v", err)
	}
	putResp.Body.Close()
	if !updated.Archived {
		t.Error("PUT response: archived should be true")
	}

	// 3. GET tasks (no param) — task must NOT appear in list
	listResp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/tasks")
	if err != nil {
		t.Fatal(err)
	}
	var tasks []struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(listResp.Body).Decode(&tasks)
	listResp.Body.Close()
	for _, task := range tasks {
		if task.ID == created.ID {
			t.Error("archived task appears in default GET list (should be hidden)")
		}
	}

	// 4. GET tasks?include_archived=true — task IS in list with archived:true
	listArchResp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/tasks?include_archived=true")
	if err != nil {
		t.Fatal(err)
	}
	var archivedTasks []struct {
		ID       int64 `json:"id"`
		Archived bool  `json:"archived"`
	}
	json.NewDecoder(listArchResp.Body).Decode(&archivedTasks)
	listArchResp.Body.Close()

	found := false
	for _, task := range archivedTasks {
		if task.ID == created.ID {
			found = true
			if !task.Archived {
				t.Error("task in include_archived list has archived:false, want true")
			}
		}
	}
	if !found {
		t.Errorf("archived task (id=%d) not found in ?include_archived=true list", created.ID)
	}
}

// TestProjectTasks_ParentChild verifies child_count and parent_id wiring:
// POST parent → POST child → PUT child with parent_id → GET list has parent.child_count=1.
func TestProjectTasks_ParentChild(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// 1. Create parent task
	r1, err := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json",
		strings.NewReader(`{"title":"Parent","status":"planning"}`))
	if err != nil {
		t.Fatal(err)
	}
	var parent struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(r1.Body).Decode(&parent)
	r1.Body.Close()
	if parent.ID == 0 {
		t.Fatal("parent task ID is 0")
	}

	// 2. Create child task
	r2, err := http.Post(ts.URL+"/workspace/api/projects/myproj/tasks", "application/json",
		strings.NewReader(`{"title":"Child","status":"planning"}`))
	if err != nil {
		t.Fatal(err)
	}
	var child struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(r2.Body).Decode(&child)
	r2.Body.Close()
	if child.ID == 0 {
		t.Fatal("child task ID is 0")
	}

	// 3. PUT child with parent_id set to parent's ID
	putBody := `{"title":"Child","description":"","status":"planning","parent_id":` + strconv.FormatInt(parent.ID, 10) + `}`
	req, _ := http.NewRequest(http.MethodPut,
		ts.URL+"/workspace/api/projects/myproj/tasks/"+strconv.FormatInt(child.ID, 10),
		strings.NewReader(putBody))
	req.Header.Set("Content-Type", "application/json")
	putResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT child task: got %d, want 200", putResp.StatusCode)
	}
	var updatedChild struct {
		ParentID   interface{} `json:"parent_id"`
		ChildCount int         `json:"child_count"`
	}
	json.NewDecoder(putResp.Body).Decode(&updatedChild)
	putResp.Body.Close()

	// PUT response: child has parent_id set, child_count:0
	if updatedChild.ParentID == nil {
		t.Error("PUT response: child.parent_id should not be null after setting parent")
	}
	if updatedChild.ChildCount != 0 {
		t.Errorf("PUT response: child.child_count: got %d, want 0", updatedChild.ChildCount)
	}

	// 4. GET tasks — parent has child_count:1; child has parent_id non-null, child_count:0
	listResp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/tasks")
	if err != nil {
		t.Fatal(err)
	}
	var tasks []struct {
		ID         int64       `json:"id"`
		ParentID   interface{} `json:"parent_id"`
		ChildCount int         `json:"child_count"`
	}
	json.NewDecoder(listResp.Body).Decode(&tasks)
	listResp.Body.Close()

	for _, task := range tasks {
		if task.ID == parent.ID {
			if task.ChildCount != 1 {
				t.Errorf("parent.child_count: got %d, want 1", task.ChildCount)
			}
		}
		if task.ID == child.ID {
			if task.ParentID == nil {
				t.Error("child.parent_id should not be null in GET list")
			}
			if task.ChildCount != 0 {
				t.Errorf("child.child_count: got %d, want 0", task.ChildCount)
			}
		}
	}
}

// TestProjectTasks_ArchiveSSE verifies that PUT archive:true fires a task_updated SSE event
// whose payload contains "archived":true.
func TestProjectTasks_ArchiveSSE(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("evtproj2", "/tmp/evtproj2"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	// Create a task to archive
	createResp, err := http.Post(ts.URL+"/workspace/api/projects/evtproj2/tasks", "application/json",
		strings.NewReader(`{"title":"SSE Archive","status":"planning"}`))
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	dataLine := make(chan string, 1)

	// Connect to SSE endpoint and watch for task_updated
	go func() {
		resp, err := http.Get(ts.URL + "/workspace/api/projects/evtproj2/events")
		if err != nil {
			return
		}
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data:") && strings.Contains(line, "task_updated") {
				select {
				case dataLine <- line:
				default:
				}
				return
			}
		}
	}()

	// Give SSE goroutine a moment to register
	time.Sleep(50 * time.Millisecond)

	// PUT archived:true
	putBody := `{"title":"SSE Archive","description":"","status":"planning","archived":true}`
	req, _ := http.NewRequest(http.MethodPut,
		ts.URL+"/workspace/api/projects/evtproj2/tasks/"+strconv.FormatInt(created.ID, 10),
		strings.NewReader(putBody))
	req.Header.Set("Content-Type", "application/json")
	putResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	putResp.Body.Close()
	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT task: got %d, want 200", putResp.StatusCode)
	}

	// Assert SSE task_updated event arrives with archived:true
	select {
	case line := <-dataLine:
		if !strings.Contains(line, `"archived":true`) {
			t.Errorf("SSE task_updated payload missing archived:true, got: %q", line)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout: no task_updated SSE event received within 2s")
	}
}

// ── T01: GSD API contract tests ───────────────────────────────────────────────

// newTestServerWithDBAndPath returns the server, DB, and a temp project path.
// The project "myproj" is registered in the DB pointing at the temp dir.
func newTestServerWithDBAndPath(t *testing.T) (*httptest.Server, *db.DB, string) {
	t.Helper()

	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	projectsRoot := t.TempDir()
	// "myproj" fake git repo
	repoPath := filepath.Join(projectsRoot, "myproj")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir myproj/.git: %v", err)
	}

	if _, err := database.FindOrCreateProject("myproj", repoPath); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	store, err := kanban.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mgr := manager.New()
	srv := server.New(mgr, fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}, store, database, projectsRoot, sse.NewBroker())
	return httptest.NewServer(srv), database, repoPath
}

// TestProjectGSD_Files verifies GET /gsd/files returns a tree with relative paths.
func TestProjectGSD_Files(t *testing.T) {
	ts, _, repoPath := newTestServerWithDBAndPath(t)
	defer ts.Close()

	// Write a small .gsd/ structure
	gsdDir := filepath.Join(repoPath, ".gsd")
	if err := os.MkdirAll(filepath.Join(gsdDir, "milestones"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(gsdDir, "STATE.md"), []byte("# State\n"), 0o644); err != nil {
		t.Fatalf("WriteFile STATE.md: %v", err)
	}

	resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/gsd/files")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET gsd/files: got %d, want 200", resp.StatusCode)
	}

	var result struct {
		Tree []struct {
			Name string `json:"name"`
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(result.Tree) == 0 {
		t.Fatal("expected non-empty tree")
	}

	// All paths must be relative (not absolute)
	for _, node := range result.Tree {
		if filepath.IsAbs(node.Path) {
			t.Errorf("path %q is absolute, want relative", node.Path)
		}
		// Must start with .gsd/
		if !strings.HasPrefix(node.Path, ".gsd/") && node.Path != ".gsd" {
			t.Errorf("path %q should start with .gsd/", node.Path)
		}
	}
}

// TestProjectGSD_File verifies GET /gsd/file?path=... returns file content.
func TestProjectGSD_File(t *testing.T) {
	ts, _, repoPath := newTestServerWithDBAndPath(t)
	defer ts.Close()

	gsdDir := filepath.Join(repoPath, ".gsd")
	if err := os.MkdirAll(gsdDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	content := "# GSD State\nactive: true\n"
	if err := os.WriteFile(filepath.Join(gsdDir, "STATE.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/gsd/file?path=.gsd/STATE.md")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET gsd/file: got %d, want 200", resp.StatusCode)
	}

	var result struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if result.Path != ".gsd/STATE.md" {
		t.Errorf("path: got %q, want .gsd/STATE.md", result.Path)
	}
	if result.Content != content {
		t.Errorf("content mismatch: got %q, want %q", result.Content, content)
	}
}

// TestProjectGSD_FileTraversal verifies that ../path traversal returns 400.
func TestProjectGSD_FileTraversal(t *testing.T) {
	ts, _, _ := newTestServerWithDBAndPath(t)
	defer ts.Close()

	// Attempt path traversal out of .gsd
	resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/gsd/file?path=.gsd/../../../etc/passwd")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("traversal attempt: got %d, want 400", resp.StatusCode)
	}
}

// TestProjectGSD_FileMissingGSD verifies GET /gsd/files returns {"tree":[]} when .gsd/ is absent.
func TestProjectGSD_FileMissingGSD(t *testing.T) {
	ts, _, _ := newTestServerWithDBAndPath(t)
	defer ts.Close()

	// No .gsd/ dir created — should return empty tree, not 500
	resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/gsd/files")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET gsd/files (no .gsd): got %d, want 200", resp.StatusCode)
	}

	var result struct {
		Tree []interface{} `json:"tree"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(result.Tree) != 0 {
		t.Errorf("expected empty tree, got %d nodes", len(result.Tree))
	}
}

// TestProjectGSD_Structure verifies /gsd/structure parses ROADMAP.md and returns done booleans.
func TestProjectGSD_Structure(t *testing.T) {
	ts, _, repoPath := newTestServerWithDBAndPath(t)
	defer ts.Close()

	// Write a fake ROADMAP.md with one done and one pending slice
	m001Dir := filepath.Join(repoPath, ".gsd", "milestones", "M001")
	if err := os.MkdirAll(m001Dir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	roadmap := "# My Test Milestone\n\n" +
		"- [x] **S01: First slice** `est:30m`\n" +
		"- [ ] **S02: Second slice** `est:45m`\n"
	if err := os.WriteFile(filepath.Join(m001Dir, "M001-ROADMAP.md"), []byte(roadmap), 0o644); err != nil {
		t.Fatalf("WriteFile ROADMAP: %v", err)
	}

	resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/gsd/structure")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET gsd/structure: got %d, want 200", resp.StatusCode)
	}

	var result struct {
		Milestones []struct {
			ID     string `json:"id"`
			Title  string `json:"title"`
			Slices []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				Done bool   `json:"done"`
			} `json:"slices"`
		} `json:"milestones"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(result.Milestones) != 1 {
		t.Fatalf("expected 1 milestone, got %d", len(result.Milestones))
	}
	m := result.Milestones[0]
	if m.ID != "M001" {
		t.Errorf("milestone ID: got %q, want M001", m.ID)
	}
	if m.Title != "My Test Milestone" {
		t.Errorf("milestone title: got %q, want My Test Milestone", m.Title)
	}
	if len(m.Slices) != 2 {
		t.Fatalf("expected 2 slices, got %d", len(m.Slices))
	}
	if m.Slices[0].ID != "S01" || !m.Slices[0].Done {
		t.Errorf("S01: got id=%q done=%v, want id=S01 done=true", m.Slices[0].ID, m.Slices[0].Done)
	}
	if m.Slices[1].ID != "S02" || m.Slices[1].Done {
		t.Errorf("S02: got id=%q done=%v, want id=S02 done=false", m.Slices[1].ID, m.Slices[1].Done)
	}
}

// ── T01: GSD Agent contract tests ─────────────────────────────────────────────

// newAgentTestServer creates a test HTTP server for agent tests.
// Returns httptest.Server, the raw *server.Server (for AgentCmd override), *db.DB, and repoPath.
func newAgentTestServer(t *testing.T) (*httptest.Server, *server.Server, *db.DB, string) {
	t.Helper()

	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	projectsRoot := t.TempDir()
	repoPath := filepath.Join(projectsRoot, "myproj")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir myproj/.git: %v", err)
	}
	if _, err := database.FindOrCreateProject("myproj", repoPath); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	store, err := kanban.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mgr := manager.New()
	broker := sse.NewBroker()
	srv := server.New(mgr, fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}, store, database, projectsRoot, broker)
	ts := httptest.NewServer(srv)
	return ts, srv, database, repoPath
}

// writeFakeGSD writes a shell script to a temp dir and makes it executable.
// Returns the absolute path to the script.
func writeFakeGSD(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "fakegsd")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("writeFakeGSD: WriteFile: %v", err)
	}
	return path
}

// successGSD is the standard fake gsd that emits agent_start, agent_end, then sleeps.
// Uses `exec sleep` so the sh process is replaced — SIGKILL kills it directly,
// closing the stdout pipe without leaving an orphaned child holding it open.
const successGSD = "#!/bin/sh\necho '{\"type\":\"agent_start\"}'\necho '{\"type\":\"agent_end\",\"messages\":[]}'\nexec sleep 100\n"

// sleepGSD never emits agent_end — used for abort and already-running tests.
const sleepGSD = "#!/bin/sh\necho '{\"type\":\"agent_start\"}'\nexec sleep 100\n"

// TestProjectTaskAgent_Start verifies POST /agent returns 202 and publishes agent_log SSE.
func TestProjectTaskAgent_Start(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, successGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "Start task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	logLine := make(chan string, 1)
	go func() {
		resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/events")
		if err != nil {
			return
		}
		defer resp.Body.Close()
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data:") && strings.Contains(line, "agent_log") {
				select {
				case logLine <- line:
				default:
				}
				return
			}
		}
	}()

	time.Sleep(50 * time.Millisecond)

	resp, err := http.Post(
		ts.URL+"/workspace/api/projects/myproj/tasks/"+strconv.FormatInt(task.ID, 10)+"/agent",
		"application/json", nil)
	if err != nil {
		t.Fatalf("POST agent: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("POST agent: got %d, want 202", resp.StatusCode)
	}

	select {
	case line := <-logLine:
		if !strings.Contains(line, "agent_log") {
			t.Errorf("SSE line: got %q, want agent_log", line)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout: no agent_log SSE event within 2s")
	}
}

// TestProjectTaskAgent_Abort verifies DELETE /agent returns 204 and agent_done success:false arrives.
func TestProjectTaskAgent_Abort(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, sleepGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "Abort task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	doneLine := make(chan string, 1)
	go func() {
		resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/events")
		if err != nil {
			return
		}
		defer resp.Body.Close()
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data:") && strings.Contains(line, "agent_done") {
				select {
				case doneLine <- line:
				default:
				}
				return
			}
		}
	}()

	time.Sleep(50 * time.Millisecond)

	taskURL := ts.URL + "/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent"

	// Start agent.
	postResp, err := http.Post(taskURL, "application/json", nil)
	if err != nil {
		t.Fatalf("POST agent: %v", err)
	}
	postResp.Body.Close()
	if postResp.StatusCode != http.StatusAccepted {
		t.Fatalf("POST agent: got %d, want 202", postResp.StatusCode)
	}

	// Give the goroutine a moment to start and register in activeAgents.
	time.Sleep(50 * time.Millisecond)

	// Abort.
	req, _ := http.NewRequest(http.MethodDelete, taskURL, nil)
	delResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE agent: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE agent: got %d, want 204", delResp.StatusCode)
	}

	select {
	case line := <-doneLine:
		if !strings.Contains(line, `"success":false`) {
			t.Errorf("agent_done: expected success:false, got: %q", line)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout: no agent_done SSE event within 2s")
	}
}

// TestProjectTaskAgent_AutoAdvance verifies that a planning task moves to in_progress after agent_end.
func TestProjectTaskAgent_AutoAdvance(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, successGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "Advance task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	doneLine := make(chan string, 1)
	go func() {
		resp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/events")
		if err != nil {
			return
		}
		defer resp.Body.Close()
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data:") && strings.Contains(line, "agent_done") {
				select {
				case doneLine <- line:
				default:
				}
				return
			}
		}
	}()

	time.Sleep(50 * time.Millisecond)

	postResp, err := http.Post(
		ts.URL+"/workspace/api/projects/myproj/tasks/"+strconv.FormatInt(task.ID, 10)+"/agent",
		"application/json", nil)
	if err != nil {
		t.Fatalf("POST agent: %v", err)
	}
	postResp.Body.Close()
	if postResp.StatusCode != http.StatusAccepted {
		t.Fatalf("POST agent: got %d, want 202", postResp.StatusCode)
	}

	select {
	case line := <-doneLine:
		if !strings.Contains(line, `"success":true`) {
			t.Errorf("agent_done: expected success:true, got: %q", line)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout: no agent_done SSE event within 2s")
	}

	// GET tasks and verify status advanced to in_progress.
	listResp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/tasks")
	if err != nil {
		t.Fatalf("GET tasks: %v", err)
	}
	defer listResp.Body.Close()

	var tasks []struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode tasks: %v", err)
	}

	found := false
	for _, tk := range tasks {
		if tk.ID == task.ID {
			found = true
			if tk.Status != "in_progress" {
				t.Errorf("task status: got %q, want in_progress", tk.Status)
			}
		}
	}
	if !found {
		t.Errorf("task id=%d not found in GET /tasks response", task.ID)
	}
}

// TestProjectTaskAgent_AlreadyRunning verifies that a second POST returns 409.
func TestProjectTaskAgent_AlreadyRunning(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, sleepGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "Running task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	taskURL := ts.URL + "/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent"

	// First POST — must succeed.
	r1, err := http.Post(taskURL, "application/json", nil)
	if err != nil {
		t.Fatalf("first POST agent: %v", err)
	}
	r1.Body.Close()
	if r1.StatusCode != http.StatusAccepted {
		t.Fatalf("first POST agent: got %d, want 202", r1.StatusCode)
	}

	// Second POST — must be 409.
	r2, err := http.Post(taskURL, "application/json", nil)
	if err != nil {
		t.Fatalf("second POST agent: %v", err)
	}
	defer r2.Body.Close()
	if r2.StatusCode != http.StatusConflict {
		t.Fatalf("second POST agent: got %d, want 409", r2.StatusCode)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(r2.Body).Decode(&body); err != nil {
		t.Fatalf("decode 409 body: %v", err)
	}
	if body.Error != "agent already running" {
		t.Errorf("409 error: got %q, want agent already running", body.Error)
	}

	// Clean up — abort the running agent.
	req, _ := http.NewRequest(http.MethodDelete, taskURL, nil)
	http.DefaultClient.Do(req) //nolint:errcheck
}

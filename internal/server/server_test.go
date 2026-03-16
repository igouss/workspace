package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
	"workspace-manager/internal/db"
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

	mgr := manager.New()
	srv := server.New(mgr, database, projectsRoot, sse.NewBroker())
	return httptest.NewServer(srv), projectsRoot
}


func TestCORSHeaders(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/workspace/api/projects")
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

	req, _ := http.NewRequest(http.MethodOptions, ts.URL+"/workspace/api/projects", nil)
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

	mgr := manager.New()
	srv := server.New(mgr, database, projectsRoot, sse.NewBroker())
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
	listResp, err := http.Get(ts.URL + "/workspace/api/projects/myproj/tasks")
	if err != nil {
		t.Fatalf("GET tasks: %v", err)
	}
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
	listResp2, err := http.Get(ts.URL + "/workspace/api/projects/myproj/labels")
	if err != nil {
		t.Fatalf("GET labels: %v", err)
	}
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

	mgr := manager.New()
	srv := server.New(mgr, database, projectsRoot, sse.NewBroker())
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

	mgr := manager.New()
	broker := sse.NewBroker()
	srv := server.New(mgr, database, projectsRoot, broker)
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

// wsGSD is a fake gsd that emits agent_start, message_end, agent_end, then sleeps.
// Uses `exec sleep` so the sh process is replaced — SIGKILL kills it directly.
const wsGSD = "#!/bin/sh\necho '{\"type\":\"agent_start\"}'\necho '{\"type\":\"message_end\",\"message\":{\"content\":[{\"type\":\"text\",\"text\":\"hello world\"}]}}'\necho '{\"type\":\"agent_end\",\"messages\":[]}'\nexec sleep 100\n"

// successGSD is the standard fake gsd that emits agent_start, agent_end, then sleeps.
// Uses `exec sleep` so the sh process is replaced — SIGKILL kills it directly,
// closing the stdout pipe without leaving an orphaned child holding it open.
const successGSD = "#!/bin/sh\necho '{\"type\":\"agent_start\"}'\necho '{\"type\":\"agent_end\",\"messages\":[]}'\nexec sleep 100\n"

// sleepGSD never emits agent_end — used for abort and already-running tests.
const sleepGSD = "#!/bin/sh\necho '{\"type\":\"agent_start\"}'\nexec sleep 100\n"

// dialWS connects a WebSocket client to the given URL using nhooyr.io/websocket.
func dialWS(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{})
	if err != nil {
		t.Fatalf("dialWS: %v", err)
	}
	return conn
}

// readWSEvent reads the next JSON message from a WS connection with a timeout.
func readWSEvent(t *testing.T, conn *websocket.Conn, timeout time.Duration) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var msg map[string]any
	if err := wsjson.Read(ctx, conn, &msg); err != nil {
		t.Fatalf("readWSEvent: %v", err)
	}
	return msg
}

// TestProjectTaskAgentWS_ConnectAndStream connects via WebSocket, verifies agent_start
// and agent_end events are received, and checks goroutine count remains stable.
func TestProjectTaskAgentWS_ConnectAndStream(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, wsGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "WS stream task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	before := runtime.NumGoroutine()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") +
		"/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent/ws"
	conn := dialWS(t, wsURL)
	defer conn.CloseNow()

	// Expect agent_start
	msg1 := readWSEvent(t, conn, 3*time.Second)
	if msg1["type"] != "agent_start" {
		t.Errorf("first event: got type=%q, want agent_start", msg1["type"])
	}

	// Expect message_end
	msg2 := readWSEvent(t, conn, 3*time.Second)
	if msg2["type"] != "message_end" {
		t.Errorf("second event: got type=%q, want message_end", msg2["type"])
	}

	// Expect agent_end
	msg3 := readWSEvent(t, conn, 3*time.Second)
	if msg3["type"] != "agent_end" {
		t.Errorf("third event: got type=%q, want agent_end", msg3["type"])
	}

	conn.CloseNow()

	// Allow goroutines to settle.
	time.Sleep(200 * time.Millisecond)
	after := runtime.NumGoroutine()
	if diff := after - before; diff > 2 {
		t.Errorf("goroutine leak: before=%d after=%d diff=%d (allow ±2)", before, after, diff)
	}
}

// TestProjectTaskAgentWS_AutoAdvance verifies that after agent_end, the task status advances to testing.
func TestProjectTaskAgentWS_AutoAdvance(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, wsGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	// Start as planning — agent_start sets in_progress, agent_end sets testing
	task, err := database.CreateTask(proj.ID, "AutoAdvance task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") +
		"/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent/ws"
	conn := dialWS(t, wsURL)
	defer conn.CloseNow()

	// Drain until agent_end
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		var msg map[string]any
		err := wsjson.Read(ctx, conn, &msg)
		cancel()
		if err != nil {
			break
		}
		if msg["type"] == "agent_end" {
			break
		}
	}
	conn.CloseNow()

	// Poll DB for status advance.
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		t2, err := database.GetTask(task.ID, proj.ID)
		if err == nil && t2.Status == "testing" {
			return // pass
		}
		time.Sleep(50 * time.Millisecond)
	}

	t2, _ := database.GetTask(task.ID, proj.ID)
	t.Errorf("task status: got %q, want testing", t2.Status)
}

// TestProjectTaskAgentWS_AgentStartAdvance verifies that after agent_start, the task
// status advances from planning to in_progress.
func TestProjectTaskAgentWS_AgentStartAdvance(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, wsGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "StartAdvance task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") +
		"/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent/ws"
	conn := dialWS(t, wsURL)
	defer conn.CloseNow()

	// Wait for agent_start event; check DB immediately after receiving it
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		var msg map[string]any
		err := wsjson.Read(ctx, conn, &msg)
		cancel()
		if err != nil {
			t.Fatalf("WS read error: %v", err)
		}
		if msg["type"] == "agent_start" {
			// Poll DB immediately — agent_start handler should have set in_progress
			pollDeadline := time.Now().Add(500 * time.Millisecond)
			for time.Now().Before(pollDeadline) {
				t2, err := database.GetTask(task.ID, proj.ID)
				if err == nil && t2.Status == "in_progress" {
					return // pass
				}
				time.Sleep(10 * time.Millisecond)
			}
			// Status may have advanced further if agent_end already fired
			t2, _ := database.GetTask(task.ID, proj.ID)
			// Accept either in_progress (agent_start only) or testing (agent_end fired too)
			if t2.Status != "in_progress" && t2.Status != "testing" {
				t.Errorf("task status after agent_start: got %q, want in_progress or testing", t2.Status)
			}
			return
		}
	}
	t.Fatal("timeout: no agent_start event received")
}

// TestProjectTaskAgentWS_CommentPersisted verifies that a message_end event
// causes db.CreateComment to be called with comment_type="agent".
func TestProjectTaskAgentWS_CommentPersisted(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, wsGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "Comment task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") +
		"/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent/ws"
	conn := dialWS(t, wsURL)
	defer conn.CloseNow()

	// Drain until agent_end
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		var msg map[string]any
		err := wsjson.Read(ctx, conn, &msg)
		cancel()
		if err != nil {
			break
		}
		if msg["type"] == "agent_end" {
			break
		}
	}
	conn.CloseNow()

	// Poll DB for comment
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		comments, err := database.ListComments(task.ID)
		if err == nil && len(comments) > 0 {
			for _, c := range comments {
				if c.CommentType == "agent" {
					return // pass
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}

	comments, _ := database.ListComments(task.ID)
	t.Errorf("expected comment with comment_type=agent, got %d comments: %+v", len(comments), comments)
}

// TestProjectTaskAgentWS_MultiClient verifies two concurrent WS connections both
// receive the same events from a single agent session.
func TestProjectTaskAgentWS_MultiClient(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()

	srv.AgentCmd = writeFakeGSD(t, wsGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "MultiClient task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") +
		"/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent/ws"

	conn1 := dialWS(t, wsURL)
	defer conn1.CloseNow()
	conn2 := dialWS(t, wsURL)
	defer conn2.CloseNow()

	// Collect event types from both connections until they each get agent_end or error.
	collectTypes := func(conn *websocket.Conn) []string {
		var types []string
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			ctx, cancel := context.WithDeadline(context.Background(), deadline)
			var msg map[string]any
			err := wsjson.Read(ctx, conn, &msg)
			cancel()
			if err != nil {
				break
			}
			if t2, ok := msg["type"].(string); ok {
				types = append(types, t2)
			}
			if msg["type"] == "agent_end" {
				break
			}
		}
		return types
	}

	ch1 := make(chan []string, 1)
	ch2 := make(chan []string, 1)
	go func() { ch1 <- collectTypes(conn1) }()
	go func() { ch2 <- collectTypes(conn2) }()

	types1 := <-ch1
	types2 := <-ch2

	// Both must have seen agent_start
	contains := func(slice []string, s string) bool {
		for _, v := range slice {
			if v == s {
				return true
			}
		}
		return false
	}

	if !contains(types1, "agent_start") {
		t.Errorf("conn1 did not receive agent_start; got: %v", types1)
	}
	if !contains(types2, "agent_start") {
		t.Errorf("conn2 did not receive agent_start; got: %v", types2)
	}
	if !contains(types1, "agent_end") {
		t.Errorf("conn1 did not receive agent_end; got: %v", types1)
	}
	if !contains(types2, "agent_end") {
		t.Errorf("conn2 did not receive agent_end; got: %v", types2)
	}
}

// ── Comments REST tests ───────────────────────────────────────────────────────

// TestProjectTaskComments_ListEmpty verifies GET /comments on a task with no
// comments returns HTTP 200 with an empty JSON array (not null).
func TestProjectTaskComments_ListEmpty(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	proj, err := database.FindOrCreateProject("myproj", "/tmp/myproj")
	if err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "My task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	url := ts.URL + "/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/comments"
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET comments: got %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type: got %q, want application/json", ct)
	}

	var comments []interface{}
	if err := json.NewDecoder(resp.Body).Decode(&comments); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if comments == nil {
		t.Error("expected empty array, got null")
	}
	if len(comments) != 0 {
		t.Errorf("expected 0 comments, got %d", len(comments))
	}
}

// TestProjectTaskComments_CreateAndList verifies POST creates a comment and
// GET returns it with correct fields.
func TestProjectTaskComments_CreateAndList(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	proj, err := database.FindOrCreateProject("myproj", "/tmp/myproj")
	if err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "My task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	base := ts.URL + "/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/comments"

	// POST a comment
	body := strings.NewReader(`{"body":"hello world","comment_type":"user"}`)
	req, _ := http.NewRequest(http.MethodPost, base, body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Tailscale-User-Login", "alice@example.com")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST comments: got %d, want 201", resp.StatusCode)
	}

	var created struct {
		ID          int64  `json:"id"`
		TaskID      int64  `json:"task_id"`
		Author      string `json:"author"`
		Body        string `json:"body"`
		CommentType string `json:"comment_type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode POST response: %v", err)
	}
	if created.Body != "hello world" {
		t.Errorf("body: got %q, want %q", created.Body, "hello world")
	}
	if created.CommentType != "user" {
		t.Errorf("comment_type: got %q, want %q", created.CommentType, "user")
	}
	if created.Author != "alice@example.com" {
		t.Errorf("author: got %q, want %q", created.Author, "alice@example.com")
	}
	if created.TaskID != task.ID {
		t.Errorf("task_id: got %d, want %d", created.TaskID, task.ID)
	}

	// GET — verify it shows up
	getResp, err := http.Get(base)
	if err != nil {
		t.Fatal(err)
	}
	defer getResp.Body.Close()

	var comments []struct {
		ID          int64  `json:"id"`
		Body        string `json:"body"`
		CommentType string `json:"comment_type"`
		Author      string `json:"author"`
	}
	if err := json.NewDecoder(getResp.Body).Decode(&comments); err != nil {
		t.Fatalf("decode GET response: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(comments))
	}
	if comments[0].Body != "hello world" {
		t.Errorf("GET body: got %q, want %q", comments[0].Body, "hello world")
	}
	if comments[0].Author != "alice@example.com" {
		t.Errorf("GET author: got %q, want %q", comments[0].Author, "alice@example.com")
	}
}

// TestProjectTaskComments_Create400 verifies POST with empty body returns 400.
func TestProjectTaskComments_Create400(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	proj, err := database.FindOrCreateProject("myproj", "/tmp/myproj")
	if err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "My task", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	base := ts.URL + "/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/comments"

	// Empty body string
	body := strings.NewReader(`{"body":"","comment_type":"user"}`)
	req, _ := http.NewRequest(http.MethodPost, base, body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("POST empty body: got %d, want 400", resp.StatusCode)
	}
}

// TestProjectTaskComments_TaskNotFound verifies GET and POST on a non-existent
// task return 404.
func TestProjectTaskComments_TaskNotFound(t *testing.T) {
	ts, database := newTestServerWithDB(t)
	defer ts.Close()

	if _, err := database.FindOrCreateProject("myproj", "/tmp/myproj"); err != nil {
		t.Fatalf("FindOrCreateProject: %v", err)
	}

	base := ts.URL + "/workspace/api/projects/myproj/tasks/9999/comments"

	// GET
	getResp, err := http.Get(base)
	if err != nil {
		t.Fatal(err)
	}
	getResp.Body.Close()
	if getResp.StatusCode != http.StatusNotFound {
		t.Errorf("GET missing task: got %d, want 404", getResp.StatusCode)
	}

	// POST
	body := strings.NewReader(`{"body":"hi"}`)
	req, _ := http.NewRequest(http.MethodPost, base, body)
	req.Header.Set("Content-Type", "application/json")
	postResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	postResp.Body.Close()
	if postResp.StatusCode != http.StatusNotFound {
		t.Errorf("POST missing task: got %d, want 404", postResp.StatusCode)
	}
}

// ── S03/T02: Extension UI round-trip tests ────────────────────────────────────

// uiRoundTripGSD emits agent_start, then extension_ui_request, reads one line from stdin
// (the extension_ui_response), emits agent_end, then exec-sleeps so SIGKILL closes the pipe.
const uiRoundTripGSD = "#!/bin/sh\n" +
	"echo '{\"type\":\"agent_start\"}'\n" +
	"echo '{\"type\":\"extension_ui_request\",\"id\":\"req1\",\"method\":\"select\",\"title\":\"Pick one\",\"options\":[\"a\",\"b\"]}'\n" +
	"read -r line\n" +
	"echo '{\"type\":\"agent_end\",\"messages\":[]}'\n" +
	"exec sleep 100\n"

func TestProjectTaskAgentWS_ExtensionUIRoundTrip(t *testing.T) {
	ts, srv, database, _ := newAgentTestServer(t)
	defer ts.Close()
	srv.AgentCmd = writeFakeGSD(t, uiRoundTripGSD)

	proj, err := database.FindProjectByName("myproj")
	if err != nil {
		t.Fatalf("FindProjectByName: %v", err)
	}
	task, err := database.CreateTask(proj.ID, "UIRoundTrip", "", "planning", nil, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") +
		"/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent/ws"
	conn := dialWS(t, wsURL)
	defer conn.CloseNow()

	// Expect agent_start
	msg1 := readWSEvent(t, conn, 3*time.Second)
	if msg1["type"] != "agent_start" {
		t.Errorf("want agent_start, got %q", msg1["type"])
	}

	// Expect extension_ui_request
	msg2 := readWSEvent(t, conn, 3*time.Second)
	if msg2["type"] != "extension_ui_request" {
		t.Fatalf("want extension_ui_request, got %q", msg2["type"])
	}
	if msg2["id"] != "req1" {
		t.Errorf("want id=req1, got %q", msg2["id"])
	}

	// Send extension_ui_response
	resp := map[string]any{"type": "extension_ui_response", "id": "req1", "value": "a"}
	sendCtx, sendCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer sendCancel()
	if err := wsjson.Write(sendCtx, conn, resp); err != nil {
		t.Fatalf("send response: %v", err)
	}

	// Expect agent_end within 5s
	msg3 := readWSEvent(t, conn, 5*time.Second)
	if msg3["type"] != "agent_end" {
		t.Errorf("want agent_end, got %q", msg3["type"])
	}
}

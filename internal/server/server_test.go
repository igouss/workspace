package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"workspace-manager/internal/kanban"
	"workspace-manager/internal/manager"
	"workspace-manager/internal/server"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	store, err := kanban.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	mgr := manager.New()
	srv := server.New(mgr, []byte("<html>ok</html>"), store)
	return httptest.NewServer(srv)
}

func TestServeIndex(t *testing.T) {
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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
	ts := newTestServer(t)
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

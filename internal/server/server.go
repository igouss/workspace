package server

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"workspace-manager/internal/auth"
	"workspace-manager/internal/db"
	"workspace-manager/internal/kanban"
	"workspace-manager/internal/manager"
	"workspace-manager/internal/projects"
	"workspace-manager/internal/sse"
)

// serverSlug converts a string to a lowercase tmux-safe identifier.
// Mirrors manager.slug() — inlined here since manager.slug is unexported.
var serverSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

func serverSlug(s string) string {
	return serverSlugRe.ReplaceAllString(strings.ToLower(s), "_")
}

type Server struct {
	mgr          *manager.Manager
	store        *kanban.Store
	webFS        fs.FS
	mux          *http.ServeMux
	db           *db.DB
	projectsRoot string
	broker       *sse.Broker
	activeAgents sync.Map // key: int64 taskID, value: context.CancelFunc
	AgentCmd     string   // default "gsd"; settable in tests
}

func New(mgr *manager.Manager, webFS fs.FS, store *kanban.Store, database *db.DB, projectsRoot string, broker *sse.Broker) *Server {
	s := &Server{
		mgr:          mgr,
		store:        store,
		webFS:        webFS,
		mux:          http.NewServeMux(),
		db:           database,
		projectsRoot: projectsRoot,
		broker:       broker,
		AgentCmd:     "gsd",
	}
	s.mux.HandleFunc("/workspace", s.handleWorkspace)
	s.mux.HandleFunc("/workspace/", s.handleWorkspace)

	// Legacy session routes (v1 API)
	s.mux.HandleFunc("/workspace/api/sessions", s.handleSessions)
	s.mux.HandleFunc("/workspace/api/sessions/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/workspace/api/sessions/")
		if name == "" {
			http.Error(w, "session name required", http.StatusBadRequest)
			return
		}
		s.handleSession(w, r, name)
	})

	// Legacy task routes (v1 API)
	s.mux.HandleFunc("/workspace/api/tasks", s.handleTasks)
	s.mux.HandleFunc("/workspace/api/tasks/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/workspace/api/tasks/")
		if strings.HasSuffix(rest, "/send") {
			idStr := strings.TrimSuffix(rest, "/send")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "invalid task id", http.StatusBadRequest)
				return
			}
			s.handleTaskSend(w, r, id)
			return
		}
		id, err := strconv.Atoi(rest)
		if err != nil {
			http.Error(w, "invalid task id", http.StatusBadRequest)
			return
		}
		s.handleTask(w, r, id)
	})

	// Project/session routes — Go 1.22 method+pattern syntax
	s.mux.HandleFunc("GET /workspace/api/projects", s.handleProjects)
	s.mux.HandleFunc("GET /workspace/api/projects/{name}/sessions", s.handleProjectSessions)
	s.mux.HandleFunc("POST /workspace/api/projects/{name}/sessions", s.handleProjectSessions)
	s.mux.HandleFunc("DELETE /workspace/api/projects/{name}/sessions/{session}", s.handleProjectSession)

	// SSE streaming route
	s.mux.HandleFunc("GET /workspace/api/projects/{name}/events", s.handleProjectEvents)

	// Kanban v2 routes
	s.mux.HandleFunc("GET /workspace/api/users", s.handleUsers)
	s.mux.HandleFunc("GET /workspace/api/projects/{name}/tasks", s.handleProjectTasks)
	s.mux.HandleFunc("POST /workspace/api/projects/{name}/tasks", s.handleProjectTasks)
	s.mux.HandleFunc("PUT /workspace/api/projects/{name}/tasks/{id}", s.handleProjectTask)
	s.mux.HandleFunc("DELETE /workspace/api/projects/{name}/tasks/{id}", s.handleProjectTask)
	s.mux.HandleFunc("PATCH /workspace/api/projects/{name}/tasks/{id}/position", s.handleProjectTaskPosition)
	s.mux.HandleFunc("PATCH /workspace/api/projects/{name}/tasks/{id}/status", s.handleProjectTaskStatus)
	s.mux.HandleFunc("POST /workspace/api/projects/{name}/tasks/{id}/send", s.handleProjectTaskSend)
	s.mux.HandleFunc("GET /workspace/api/projects/{name}/labels", s.handleProjectLabels)
	s.mux.HandleFunc("POST /workspace/api/projects/{name}/labels", s.handleProjectLabels)
	s.mux.HandleFunc("DELETE /workspace/api/projects/{name}/labels/{id}", s.handleProjectLabel)

	// GSD agent routes
	s.mux.HandleFunc("POST /workspace/api/projects/{name}/tasks/{id}/agent", s.handleProjectTaskAgent)
	s.mux.HandleFunc("DELETE /workspace/api/projects/{name}/tasks/{id}/agent", s.handleProjectTaskAgent)

	// GSD doc viewer routes
	s.mux.HandleFunc("GET /workspace/api/projects/{name}/gsd/files", s.handleGSDFiles)
	s.mux.HandleFunc("GET /workspace/api/projects/{name}/gsd/file", s.handleGSDFile)
	s.mux.HandleFunc("GET /workspace/api/projects/{name}/gsd/structure", s.handleGSDStructure)

	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.mux.ServeHTTP(w, r)
}

// handleWorkspace is the SPA catch-all for /workspace and /workspace/*.
// API routes registered with method+path patterns take priority (Go 1.22 mux).
// For static assets that exist in webFS, they are served directly via FileServer.
// For any other path (including /workspace itself), index.html is served so the
// client-side router can handle the URL.
func (s *Server) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	// Strip the /workspace prefix to get the relative path within webFS.
	// e.g. /workspace/assets/main-abc.js → assets/main-abc.js
	//      /workspace                     → (empty) → index.html
	//      /workspace/                    → (empty) → index.html
	rel := strings.TrimPrefix(r.URL.Path, "/workspace")
	rel = strings.TrimPrefix(rel, "/")

	if rel != "" {
		// Check whether the file exists in the embedded FS.
		f, err := s.webFS.Open(rel)
		if err == nil {
			stat, statErr := f.Stat()
			f.Close()
			if statErr == nil && !stat.IsDir() {
				// Real file found — serve it via FileServer.
				// Strip /workspace prefix so FileServer sees the path relative to webFS root.
				http.StripPrefix("/workspace/", http.FileServer(http.FS(s.webFS))).ServeHTTP(w, r)
				return
			}
		}
		// File not found or is a directory — fall through to SPA index.
		log.Printf("SPA fallback: %s not found in webFS, serving index.html", rel)
	}

	// Serve index.html for SPA routing.
	s.serveIndex(w)
}

func (s *Server) serveIndex(w http.ResponseWriter) {
	indexData, err := fs.ReadFile(s.webFS, "index.html")
	if err != nil {
		http.Error(w, "index.html not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.Write(indexData)
}

// handleProjectEvents handles GET /workspace/api/projects/{name}/events.
// It streams SSE events to the client until it disconnects or the broker
// closes the subscription channel.
func (s *Server) handleProjectEvents(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsub := s.broker.Subscribe(name)
	defer unsub()

	for {
		select {
		case evt, ok := <-ch:
			if !ok {
				return
			}
			b, _ := json.Marshal(evt)
			fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// handleProjects handles GET /workspace/api/projects.
// Discovers git repos under projectsRoot, upserts each into the DB,
// and returns [{name, path, active}] where active is true when
// the repo name matches the ?active= query param.
func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	discovered, err := projects.Discover(s.projectsRoot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	activeName := r.URL.Query().Get("active")

	type projectJSON struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Active bool   `json:"active"`
	}

	result := make([]projectJSON, 0, len(discovered))
	for _, p := range discovered {
		if _, err := s.db.FindOrCreateProject(p.Name, p.Path); err != nil {
			log.Printf("projects: FindOrCreateProject %s: %v", p.Name, err)
			// warn and continue — do not 500 the request
		}
		result = append(result, projectJSON{
			Name:   p.Name,
			Path:   p.Path,
			Active: p.Name == activeName,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleProjectSessions handles GET and POST /workspace/api/projects/{name}/sessions.
func (s *Server) handleProjectSessions(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	switch r.Method {
	case http.MethodGet:
		sessions, err := s.mgr.ListForProject(name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(sessions)

	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
			Cwd  string `json:"cwd"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if req.Name == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		// If cwd is empty, try to find the project path from discovery
		if req.Cwd == "" {
			if discovered, err := projects.Discover(s.projectsRoot); err == nil {
				for _, p := range discovered {
					if p.Name == name {
						req.Cwd = p.Path
						break
					}
				}
			}
		}
		session, err := s.mgr.CreateForProject(name, req.Name, req.Cwd)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(session)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleProjectSession handles DELETE /workspace/api/projects/{name}/sessions/{session}.
func (s *Server) handleProjectSession(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	session := r.PathValue("session")

	if err := s.mgr.DeleteForProject(name, session); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sessions, err := s.mgr.List()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(sessions)

	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
			Cwd  string `json:"cwd"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if req.Name == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		session, err := s.mgr.Create(req.Name, req.Cwd)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(session)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request, name string) {
	switch r.Method {
	case http.MethodDelete:
		if err := s.mgr.Delete(name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	case http.MethodPatch:
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if req.Name == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		if err := s.mgr.Rename(name, req.Name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.store.List())

	case http.MethodPost:
		var req struct {
			Title       string        `json:"title"`
			Description string        `json:"description"`
			Status      kanban.Status `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if req.Title == "" {
			http.Error(w, "title required", http.StatusBadRequest)
			return
		}
		if req.Status == "" {
			req.Status = kanban.StatusPlanning
		}
		task, err := s.store.Create(req.Title, req.Description, req.Status)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleTask(w http.ResponseWriter, r *http.Request, id int) {
	switch r.Method {
	case http.MethodPut:
		var req struct {
			Title       string        `json:"title"`
			Description string        `json:"description"`
			Status      kanban.Status `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		task, err := s.store.Update(id, req.Title, req.Description, req.Status)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(task)

	case http.MethodDelete:
		if err := s.store.Delete(id); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleTaskSend(w http.ResponseWriter, r *http.Request, id int) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Session string `json:"session"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if req.Session == "" {
		http.Error(w, "session required", http.StatusBadRequest)
		return
	}
	task, ok := s.store.Get(id)
	if !ok {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	text := task.Title
	if task.Description != "" {
		text += ": " + task.Description
	}
	if err := s.mgr.SendKeys(req.Session, text); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Kanban v2 handlers ────────────────────────────────────────────────────────

// userJSON is the serialized shape for user objects embedded in task responses.
type userJSON struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
}

// labelJSON is the serialized shape for label objects in task/label responses.
type labelJSON struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// taskJSON is the full task response shape.
type taskJSON struct {
	ID          int64      `json:"id"`
	ProjectID   int64      `json:"project_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Position    float64    `json:"position"`
	Assignee    *userJSON  `json:"assignee"`
	DueDate     *string    `json:"due_date"`
	CreatedBy   *int64     `json:"created_by"`
	CreatedAt   int64      `json:"created_at"`
	UpdatedAt   int64      `json:"updated_at"`
	Labels      []labelJSON `json:"labels"`
	ParentID    *int64     `json:"parent_id"`
	Archived    bool       `json:"archived"`
	ChildCount  int        `json:"child_count"`
}

// buildTaskJSON converts a db.Task + labels into the wire format.
// assignee is resolved by the caller (nil when AssigneeID is nil).
// childCount is the number of direct children (0 for new tasks; caller supplies via CountChildren or BulkCountChildren).
func buildTaskJSON(t db.Task, assignee *userJSON, labels []db.Label, childCount int) taskJSON {
	lj := make([]labelJSON, 0, len(labels))
	for _, l := range labels {
		lj = append(lj, labelJSON{ID: l.ID, Name: l.Name, Color: l.Color})
	}
	return taskJSON{
		ID:          t.ID,
		ProjectID:   t.ProjectID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		Position:    t.Position,
		Assignee:    assignee,
		DueDate:     t.DueDate,
		CreatedBy:   t.CreatedBy,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
		Labels:      lj,
		ParentID:    t.ParentID,
		Archived:    t.Archived,
		ChildCount:  childCount,
	}
}

// resolveAssignee fetches the user row for an assignee ID if non-nil.
func (s *Server) resolveAssignee(assigneeID *int64) *userJSON {
	if assigneeID == nil {
		return nil
	}
	u, err := s.db.GetUser(*assigneeID)
	if err != nil {
		log.Printf("resolveAssignee: GetUser %d: %v", *assigneeID, err)
		return nil
	}
	return &userJSON{ID: u.ID, Login: u.Login, Name: u.Name}
}

// handleUsers handles GET /workspace/api/users.
func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.db.List()
	if err != nil {
		log.Printf("handleUsers: List: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type userResp struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
	}
	result := make([]userResp, 0, len(users))
	for _, u := range users {
		result = append(result, userResp{ID: u.ID, Login: u.Login, Name: u.Name})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleProjectTasks handles GET and POST /workspace/api/projects/{name}/tasks.
func (s *Server) handleProjectTasks(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	switch r.Method {
	case http.MethodGet:
		proj, err := s.db.FindProjectByName(name)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "project not found", http.StatusNotFound)
				return
			}
			log.Printf("handleProjectTasks GET: FindProjectByName %s: %v", name, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tasks, err := s.db.ListTasks(proj.ID, r.URL.Query().Get("include_archived") == "true") // case-sensitive "true"
		if err != nil {
			log.Printf("handleProjectTasks GET: ListTasks %d: %v", proj.ID, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Bulk-load labels — single query, no N+1
		taskIDs := make([]int64, len(tasks))
		for i, t := range tasks {
			taskIDs[i] = t.ID
		}
		labelsMap, err := s.db.ListTaskLabels(taskIDs)
		if err != nil {
			log.Printf("handleProjectTasks GET: ListTaskLabels: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Bulk-load child counts — same taskIDs slice, no extra loop
		childCountMap, err := s.db.BulkCountChildren(taskIDs)
		if err != nil {
			log.Printf("handleProjectTasks GET: BulkCountChildren: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Load users map for assignee resolution
		users, err := s.db.List()
		if err != nil {
			log.Printf("handleProjectTasks GET: List users: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		userMap := make(map[int64]db.User, len(users))
		for _, u := range users {
			userMap[u.ID] = u
		}

		result := make([]taskJSON, 0, len(tasks))
		for _, t := range tasks {
			var assignee *userJSON
			if t.AssigneeID != nil {
				if u, ok := userMap[*t.AssigneeID]; ok {
					assignee = &userJSON{ID: u.ID, Login: u.Login, Name: u.Name}
				}
			}
			result = append(result, buildTaskJSON(t, assignee, labelsMap[t.ID], childCountMap[t.ID]))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)

	case http.MethodPost:
		var req struct {
			Title       string   `json:"title"`
			Description string   `json:"description"`
			Status      string   `json:"status"`
			AssigneeID  *int64   `json:"assignee_id"`
			DueDate     *string  `json:"due_date"`
			LabelIDs    []int64  `json:"label_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if req.Title == "" {
			http.Error(w, "title required", http.StatusBadRequest)
			return
		}
		if req.Status == "" {
			req.Status = "planning"
		}

		proj, err := s.db.FindProjectByName(name)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "project not found", http.StatusNotFound)
				return
			}
			log.Printf("handleProjectTasks POST: FindProjectByName %s: %v", name, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var createdBy *int64
		if user, ok := auth.UserFromContext(r.Context()); ok && user.ID != 0 {
			createdBy = &user.ID
		}

		task, err := s.db.CreateTask(proj.ID, req.Title, req.Description, req.Status, req.AssigneeID, req.DueDate, createdBy)
		if err != nil {
			log.Printf("handleProjectTasks POST: CreateTask: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if len(req.LabelIDs) > 0 {
			if err := s.db.SetTaskLabels(task.ID, req.LabelIDs); err != nil {
				log.Printf("handleProjectTasks POST: SetTaskLabels: %v", err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		// Load labels for response
		labels, err := s.db.GetTaskLabels(task.ID)
		if err != nil {
			log.Printf("handleProjectTasks POST: GetTaskLabels: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		assignee := s.resolveAssignee(task.AssigneeID)
		taskResult := buildTaskJSON(task, assignee, labels, 0) // new task always has 0 children
		s.broker.Publish(name, sse.Event{Type: "task_created", Payload: taskResult})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(taskResult)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleProjectTask handles PUT and DELETE /workspace/api/projects/{name}/tasks/{id}.
func (s *Server) handleProjectTask(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	idStr := r.PathValue("id")
	taskID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTask: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var req struct {
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Status      string  `json:"status"`
			AssigneeID  *int64  `json:"assignee_id"`
			DueDate     *string `json:"due_date"`
			LabelIDs    []int64 `json:"label_ids"`
			Archived    *bool   `json:"archived"`
			ParentID    *int64  `json:"parent_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		// Resolve archived: nil means omitted — preserve existing value to avoid
		// accidentally clearing archived status on unrelated updates.
		archived := false
		if req.Archived != nil {
			archived = *req.Archived
		} else {
			existing, err := s.db.GetTask(taskID, proj.ID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					http.Error(w, "task not found", http.StatusNotFound)
					return
				}
				log.Printf("handleProjectTask PUT: GetTask %d: %v", taskID, err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			archived = existing.Archived
		}

		task, err := s.db.UpdateTask(taskID, proj.ID, req.Title, req.Description, req.Status, req.AssigneeID, req.DueDate, archived, req.ParentID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "task not found", http.StatusNotFound)
				return
			}
			log.Printf("handleProjectTask PUT: UpdateTask %d: %v", taskID, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if req.LabelIDs != nil {
			if err := s.db.SetTaskLabels(task.ID, req.LabelIDs); err != nil {
				log.Printf("handleProjectTask PUT: SetTaskLabels: %v", err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		labels, err := s.db.GetTaskLabels(task.ID)
		if err != nil {
			log.Printf("handleProjectTask PUT: GetTaskLabels: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		childCount, err := s.db.CountChildren(task.ID)
		if err != nil {
			log.Printf("handleProjectTask PUT: CountChildren %d: %v", task.ID, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		assignee := s.resolveAssignee(task.AssigneeID)
		taskResult := buildTaskJSON(task, assignee, labels, childCount)
		s.broker.Publish(name, sse.Event{Type: "task_updated", Payload: taskResult})
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(taskResult)

	case http.MethodDelete:
		if err := s.db.DeleteTask(taskID, proj.ID); err != nil {
			log.Printf("handleProjectTask DELETE: DeleteTask %d: %v", taskID, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.broker.Publish(name, sse.Event{Type: "task_deleted", Payload: map[string]any{"id": taskID}})
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleProjectTaskPosition handles PATCH /workspace/api/projects/{name}/tasks/{id}/position.
func (s *Server) handleProjectTaskPosition(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	idStr := r.PathValue("id")
	taskID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	var req struct {
		BeforeID *int64 `json:"before_id"`
		AfterID  *int64 `json:"after_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTaskPosition: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.db.RepositionTask(taskID, proj.ID, req.BeforeID, req.AfterID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTaskPosition: RepositionTask %d: %v", taskID, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.broker.Publish(name, sse.Event{Type: "task_updated", Payload: map[string]any{"id": taskID, "project_id": proj.ID}})
	w.WriteHeader(http.StatusNoContent)
}

// handleProjectTaskStatus handles PATCH /workspace/api/projects/{name}/tasks/{id}/status.
// Accepts {"status": "..."} and updates only the status column — safe for drag-and-drop moves.
func (s *Server) handleProjectTaskStatus(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	idStr := r.PathValue("id")
	taskID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if req.Status == "" {
		http.Error(w, "status required", http.StatusBadRequest)
		return
	}

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTaskStatus: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.db.UpdateTaskStatus(taskID, proj.ID, req.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTaskStatus: UpdateTaskStatus %d: %v", taskID, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.broker.Publish(name, sse.Event{Type: "task_updated", Payload: map[string]any{"id": taskID, "project_id": proj.ID}})
	w.WriteHeader(http.StatusNoContent)
}

// handleProjectTaskSend handles POST /workspace/api/projects/{name}/tasks/{id}/send.
func (s *Server) handleProjectTaskSend(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	idStr := r.PathValue("id")
	taskID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	var req struct {
		Session string `json:"session"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if req.Session == "" {
		http.Error(w, "session required", http.StatusBadRequest)
		return
	}

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTaskSend: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	task, err := s.db.GetTask(taskID, proj.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTaskSend: GetTask %d: %v", taskID, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sessionKey := serverSlug(name) + "_" + req.Session
	if err := s.mgr.SendKeys(sessionKey, task.Title); err != nil {
		log.Printf("handleProjectTaskSend: SendKeys %s: %v", sessionKey, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleProjectLabels handles GET and POST /workspace/api/projects/{name}/labels.
func (s *Server) handleProjectLabels(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectLabels: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		labels, err := s.db.ListLabels(proj.ID)
		if err != nil {
			log.Printf("handleProjectLabels GET: ListLabels %d: %v", proj.ID, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		type labelResp struct {
			ID        int64  `json:"id"`
			ProjectID int64  `json:"project_id"`
			Name      string `json:"name"`
			Color     string `json:"color"`
		}
		result := make([]labelResp, 0, len(labels))
		for _, l := range labels {
			result = append(result, labelResp{ID: l.ID, ProjectID: l.ProjectID, Name: l.Name, Color: l.Color})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)

	case http.MethodPost:
		var req struct {
			Name  string `json:"name"`
			Color string `json:"color"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if req.Name == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		if req.Color == "" {
			req.Color = "#808080"
		}

		label, err := s.db.CreateLabel(proj.ID, req.Name, req.Color)
		if err != nil {
			if errors.Is(err, db.ErrLabelExists) {
				http.Error(w, "label already exists", http.StatusConflict)
				return
			}
			log.Printf("handleProjectLabels POST: CreateLabel: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		type labelResp struct {
			ID        int64  `json:"id"`
			ProjectID int64  `json:"project_id"`
			Name      string `json:"name"`
			Color     string `json:"color"`
		}
		createdLabel := labelResp{ID: label.ID, ProjectID: label.ProjectID, Name: label.Name, Color: label.Color}
		s.broker.Publish(name, sse.Event{Type: "label_created", Payload: createdLabel})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(createdLabel)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleProjectLabel handles DELETE /workspace/api/projects/{name}/labels/{id}.
func (s *Server) handleProjectLabel(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	idStr := r.PathValue("id")
	labelID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid label id", http.StatusBadRequest)
		return
	}

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectLabel: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.db.DeleteLabel(labelID, proj.ID); err != nil {
		log.Printf("handleProjectLabel DELETE: DeleteLabel %d: %v", labelID, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.broker.Publish(name, sse.Event{Type: "label_deleted", Payload: map[string]any{"id": labelID}})
	w.WriteHeader(http.StatusNoContent)
}

// ── GSD doc viewer handlers ───────────────────────────────────────────────────

// treeNode is one node in the .gsd/ file tree response.
type treeNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	Type     string     `json:"type"` // "file" or "dir"
	Children []treeNode `json:"children,omitempty"`
}

// readDirTree recursively reads a directory and returns a slice of treeNodes.
// root is the absolute gsdRoot; rel is the relative path within root (empty for top level).
// projPath is the project root path prefix to strip when building node paths.
func readDirTree(root, rel, projPath string) []treeNode {
	absDir := filepath.Join(root, rel)
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return nil
	}
	nodes := make([]treeNode, 0, len(entries))
	for _, e := range entries {
		nodeName := e.Name()
		nodeRel := filepath.Join(rel, nodeName)
		absPath := filepath.Join(root, nodeRel)
		// path relative to project root (strip projPath + separator prefix)
		nodePath := strings.TrimPrefix(absPath, projPath+string(os.PathSeparator))
		if e.IsDir() {
			children := readDirTree(root, nodeRel, projPath)
			if children == nil {
				children = []treeNode{}
			}
			nodes = append(nodes, treeNode{Name: nodeName, Path: nodePath, Type: "dir", Children: children})
		} else {
			nodes = append(nodes, treeNode{Name: nodeName, Path: nodePath, Type: "file"})
		}
	}
	return nodes
}

// handleGSDFiles handles GET /workspace/api/projects/{name}/gsd/files.
// Returns the recursive .gsd/ file tree as {"tree": [...]}.
func (s *Server) handleGSDFiles(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleGSDFiles: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	gsdRoot := filepath.Clean(proj.Path + "/.gsd")

	tree := readDirTree(gsdRoot, "", proj.Path)
	if tree == nil {
		// .gsd dir missing or unreadable — return empty tree, not 500
		tree = []treeNode{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"tree": tree})
}

// handleGSDFile handles GET /workspace/api/projects/{name}/gsd/file?path=...
// Returns {"path": ..., "content": ...} for a file inside .gsd/.
// Returns 400 on path traversal or missing path param; 404 on missing file.
func (s *Server) handleGSDFile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	requestedPath := r.URL.Query().Get("path")
	if requestedPath == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleGSDFile: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	gsdRoot := filepath.Clean(proj.Path + "/.gsd")
	cleanedPath := filepath.Clean(filepath.Join(proj.Path, requestedPath))

	// Security: cleaned path must be strictly under gsdRoot (trailing sep prevents prefix collision)
	if !strings.HasPrefix(cleanedPath, gsdRoot+string(os.PathSeparator)) {
		http.Error(w, "path outside .gsd", http.StatusBadRequest)
		return
	}

	bytes, err := os.ReadFile(cleanedPath)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "file not found", http.StatusNotFound)
			return
		}
		log.Printf("handleGSDFile: ReadFile %s: %v", cleanedPath, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"path":    requestedPath,
		"content": string(bytes),
	})
}

var (
	gsdMilestoneTitleRe = regexp.MustCompile(`(?m)^# (.+)$`)
	gsdSliceEntryRe     = regexp.MustCompile(`(?m)^- \[(x| )\] \*\*(S\d+): (.+?)\*\*`)
)

// gsdSlice is one slice entry in the structure response.
type gsdSlice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Done bool   `json:"done"`
}

// gsdMilestone is one milestone in the structure response.
type gsdMilestone struct {
	ID     string     `json:"id"`
	Title  string     `json:"title"`
	Slices []gsdSlice `json:"slices"`
}

// handleGSDStructure handles GET /workspace/api/projects/{name}/gsd/structure.
// Walks gsdRoot/milestones/M*/ dirs, reads *-ROADMAP.md files, parses title and slices.
func (s *Server) handleGSDStructure(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	proj, err := s.db.FindProjectByName(name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleGSDStructure: FindProjectByName %s: %v", name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	gsdRoot := filepath.Clean(proj.Path + "/.gsd")
	milestonesDir := filepath.Join(gsdRoot, "milestones")

	milestoneEntries, err := os.ReadDir(milestonesDir)
	if err != nil {
		if os.IsNotExist(err) {
			// No milestones dir — return empty structure
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"milestones": []gsdMilestone{}})
			return
		}
		log.Printf("handleGSDStructure: ReadDir milestones %s: %v", milestonesDir, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	milestones := make([]gsdMilestone, 0)
	mDirRe := regexp.MustCompile(`^M\d+$`)

	for _, me := range milestoneEntries {
		if !me.IsDir() || !mDirRe.MatchString(me.Name()) {
			continue
		}
		mID := me.Name()
		mDir := filepath.Join(milestonesDir, mID)

		innerEntries, err := os.ReadDir(mDir)
		if err != nil {
			log.Printf("handleGSDStructure: ReadDir %s: %v", mDir, err)
			continue
		}

		var roadmapPath string
		for _, ie := range innerEntries {
			if !ie.IsDir() && strings.HasSuffix(ie.Name(), "-ROADMAP.md") {
				roadmapPath = filepath.Join(mDir, ie.Name())
				break
			}
		}
		if roadmapPath == "" {
			continue
		}

		content, err := os.ReadFile(roadmapPath)
		if err != nil {
			log.Printf("handleGSDStructure: ReadFile %s: %v", roadmapPath, err)
			continue
		}

		// Extract title from first H1 heading
		title := mID
		if m := gsdMilestoneTitleRe.FindSubmatch(content); m != nil {
			title = string(m[1])
		}

		// Extract slice entries
		sliceMatches := gsdSliceEntryRe.FindAllSubmatch(content, -1)
		slices := make([]gsdSlice, 0, len(sliceMatches))
		for _, sm := range sliceMatches {
			done := string(sm[1]) == "x"
			slices = append(slices, gsdSlice{
				ID:   string(sm[2]),
				Name: string(sm[3]),
				Done: done,
			})
		}

		milestones = append(milestones, gsdMilestone{
			ID:     mID,
			Title:  title,
			Slices: slices,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"milestones": milestones})
}

// ── GSD Agent handlers ────────────────────────────────────────────────────────

// nextStatus returns the next kanban column after s.
// Returns s unchanged if already "done" or unknown.
func nextStatus(s string) string {
	switch s {
	case "planning":
		return "in_progress"
	case "in_progress":
		return "testing"
	case "testing":
		return "done"
	default:
		return s // already done or unknown — no advance
	}
}

// handleProjectTaskAgent dispatches POST and DELETE on the agent sub-resource.
func (s *Server) handleProjectTaskAgent(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleProjectTaskAgentPost(w, r)
	case http.MethodDelete:
		s.handleProjectTaskAgentDelete(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleProjectTaskAgentPost handles POST /workspace/api/projects/{name}/tasks/{id}/agent.
// Spawns gsd in the project directory, streams stdout as agent_log SSE events,
// and auto-advances the task status on agent_end.
func (s *Server) handleProjectTaskAgentPost(w http.ResponseWriter, r *http.Request) {
	projectName := r.PathValue("name")
	idStr := r.PathValue("id")
	taskID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	gsdPath, err := exec.LookPath(s.AgentCmd)
	if err != nil {
		log.Printf("handleProjectTaskAgent POST: LookPath %s: %v", s.AgentCmd, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": "gsd not in PATH"})
		return
	}

	proj, err := s.db.FindProjectByName(projectName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTaskAgent POST: FindProjectByName %s: %v", projectName, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	task, err := s.db.GetTask(taskID, proj.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
		log.Printf("handleProjectTaskAgent POST: GetTask %d: %v", taskID, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 409 if agent already running for this task.
	if _, ok := s.activeAgents.Load(taskID); ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": "agent already running"})
		return
	}

	// Use Background context so the agent isn't tied to the HTTP request lifetime.
	ctx, cancel := context.WithCancel(context.Background())

	cmd := exec.CommandContext(ctx, gsdPath, "--mode", "rpc", "--no-session")
	cmd.Dir = proj.Path
	cmd.Env = append(os.Environ())
	cmd.WaitDelay = 10 * time.Second // safety net: force-close pipes if process outlives kill

	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		log.Printf("handleProjectTaskAgent POST: StdinPipe: %v", err)
		http.Error(w, "failed to create stdin pipe", http.StatusInternalServerError)
		return
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		log.Printf("handleProjectTaskAgent POST: StdoutPipe: %v", err)
		http.Error(w, "failed to create stdout pipe", http.StatusInternalServerError)
		return
	}

	// Store cancel BEFORE Start to prevent abort-start race.
	s.activeAgents.Store(taskID, cancel)

	if err := cmd.Start(); err != nil {
		s.activeAgents.Delete(taskID)
		cancel()
		log.Printf("handleProjectTaskAgent POST: cmd.Start: %v", err)
		http.Error(w, "failed to start agent", http.StatusInternalServerError)
		return
	}

	// Write prompt to stdin and close so the agent sees EOF.
	prompt := task.Title
	if task.Description != "" {
		prompt += "\n" + task.Description
	}
	json.NewEncoder(stdin).Encode(map[string]string{"type": "prompt", "message": prompt}) //nolint:errcheck
	stdin.Close()                                                                          //nolint:errcheck

	go s.runAgentGoroutine(projectName, proj.ID, taskID, cmd, stdout, cancel)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]any{"task_id": taskID}) //nolint:errcheck
}

// handleProjectTaskAgentDelete handles DELETE /workspace/api/projects/{name}/tasks/{id}/agent.
// Idempotent — returns 204 whether or not an agent is running.
func (s *Server) handleProjectTaskAgentDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	taskID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	if v, ok := s.activeAgents.Load(taskID); ok {
		v.(context.CancelFunc)()
	}
	w.WriteHeader(http.StatusNoContent)
}

// runAgentGoroutine reads agent stdout, publishes agent_log SSE events for each line,
// watches for the agent_end sentinel, then publishes agent_done and auto-advances
// the task status on success.
func (s *Server) runAgentGoroutine(projectName string, projectID int64, taskID int64, cmd *exec.Cmd, stdout io.ReadCloser, cancel context.CancelFunc) {
	defer s.activeAgents.Delete(taskID)
	defer cancel()
	defer cmd.Wait() //nolint:errcheck

	scanner := bufio.NewScanner(stdout)
	sawAgentEnd := false

	for scanner.Scan() {
		line := scanner.Text()
		s.broker.Publish(projectName, sse.Event{
			Type: "agent_log",
			Payload: map[string]any{
				"task_id": taskID,
				"line":    line,
			},
		})
		if strings.Contains(line, `"agent_end"`) {
			sawAgentEnd = true
			cancel() // send SIGKILL via CommandContext
			break
		}
	}

	s.broker.Publish(projectName, sse.Event{
		Type: "agent_done",
		Payload: map[string]any{
			"task_id": taskID,
			"success": sawAgentEnd,
		},
	})

	if !sawAgentEnd {
		return
	}

	// Auto-advance: GET then PUT with next status.
	task, err := s.db.GetTask(taskID, projectID)
	if err != nil {
		log.Printf("runAgentGoroutine: GetTask %d: %v", taskID, err)
		return
	}
	ns := nextStatus(task.Status)
	if ns == task.Status {
		return // already done or unknown — skip PUT
	}
	updated, err := s.db.UpdateTask(taskID, projectID, task.Title, task.Description, ns,
		task.AssigneeID, task.DueDate, task.Archived, task.ParentID)
	if err != nil {
		log.Printf("runAgentGoroutine: UpdateTask %d: %v", taskID, err)
		return
	}
	s.broker.Publish(projectName, sse.Event{
		Type:    "task_updated",
		Payload: map[string]any{"id": updated.ID, "status": updated.Status},
	})
}

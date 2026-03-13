package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"workspace-manager/internal/db"
	"workspace-manager/internal/kanban"
	"workspace-manager/internal/manager"
	"workspace-manager/internal/projects"
)

type Server struct {
	mgr          *manager.Manager
	store        *kanban.Store
	indexHTML    []byte
	mux          *http.ServeMux
	db           *db.DB
	projectsRoot string
}

func New(mgr *manager.Manager, indexHTML []byte, store *kanban.Store, database *db.DB, projectsRoot string) *Server {
	s := &Server{
		mgr:          mgr,
		store:        store,
		indexHTML:    indexHTML,
		mux:          http.NewServeMux(),
		db:           database,
		projectsRoot: projectsRoot,
	}
	s.mux.HandleFunc("/workspace", s.handleIndex)
	s.mux.HandleFunc("/workspace/", s.handleWorkspace)

	// Project/session routes — Go 1.22 method+pattern syntax
	s.mux.HandleFunc("GET /workspace/api/projects", s.handleProjects)
	s.mux.HandleFunc("GET /workspace/api/projects/{name}/sessions", s.handleProjectSessions)
	s.mux.HandleFunc("POST /workspace/api/projects/{name}/sessions", s.handleProjectSessions)
	s.mux.HandleFunc("DELETE /workspace/api/projects/{name}/sessions/{session}", s.handleProjectSession)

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

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.serveIndex(w)
}

func (s *Server) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if path == "/workspace/" {
		s.serveIndex(w)
		return
	}

	if path == "/workspace/api/sessions" {
		s.handleSessions(w, r)
		return
	}

	if strings.HasPrefix(path, "/workspace/api/sessions/") {
		name := strings.TrimPrefix(path, "/workspace/api/sessions/")
		if name == "" {
			http.Error(w, "session name required", http.StatusBadRequest)
			return
		}
		s.handleSession(w, r, name)
		return
	}

	if path == "/workspace/api/tasks" {
		s.handleTasks(w, r)
		return
	}

	if strings.HasPrefix(path, "/workspace/api/tasks/") {
		rest := strings.TrimPrefix(path, "/workspace/api/tasks/")
		// Check for /send suffix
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
		return
	}

	http.NotFound(w, r)
}

func (s *Server) serveIndex(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html")
	w.Write(s.indexHTML)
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

package kanban

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Status string

const (
	StatusPlanning   Status = "planning"
	StatusInProgress Status = "in_progress"
	StatusTesting    Status = "testing"
	StatusDone       Status = "done"
)

var validStatuses = map[Status]bool{
	StatusPlanning: true, StatusInProgress: true, StatusTesting: true, StatusDone: true,
}

type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      Status `json:"status"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

type Store struct {
	mu     sync.RWMutex
	path   string
	tasks  []Task
	nextID int
}

func NewStore(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("mkdir %s: %w", dataDir, err)
	}
	s := &Store{path: filepath.Join(dataDir, "tasks.json"), nextID: 1}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", s.path, err)
	}
	if err := json.Unmarshal(data, &s.tasks); err != nil {
		return fmt.Errorf("parse tasks: %w", err)
	}
	for _, t := range s.tasks {
		if t.ID >= s.nextID {
			s.nextID = t.ID + 1
		}
	}
	return nil
}

func (s *Store) save() error {
	data, err := json.Marshal(s.tasks)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Task, len(s.tasks))
	copy(out, s.tasks)
	return out
}

func (s *Store) Get(id int) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.tasks {
		if t.ID == id {
			return t, true
		}
	}
	return Task{}, false
}

func (s *Store) Create(title, description string, status Status) (Task, error) {
	if !validStatuses[status] {
		return Task{}, fmt.Errorf("invalid status %q", status)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().Unix()
	t := Task{
		ID:          s.nextID,
		Title:       title,
		Description: description,
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.nextID++
	s.tasks = append(s.tasks, t)
	if err := s.save(); err != nil {
		s.tasks = s.tasks[:len(s.tasks)-1]
		s.nextID--
		return Task{}, err
	}
	return t, nil
}

func (s *Store) Update(id int, title, description string, status Status) (Task, error) {
	if !validStatuses[status] {
		return Task{}, fmt.Errorf("invalid status %q", status)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks[i].Title = title
			s.tasks[i].Description = description
			s.tasks[i].Status = status
			s.tasks[i].UpdatedAt = time.Now().Unix()
			if err := s.save(); err != nil {
				s.tasks[i] = t // rollback
				return Task{}, err
			}
			return s.tasks[i], nil
		}
	}
	return Task{}, fmt.Errorf("task %d not found", id)
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			if err := s.save(); err != nil {
				s.tasks = append(s.tasks[:i], append([]Task{t}, s.tasks[i:]...)...)
				return err
			}
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

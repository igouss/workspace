package manager

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var nonAlphanumRe = regexp.MustCompile(`[^a-z0-9]+`)

// Slug converts s to a lowercase tmux-safe identifier: any run of
// non-alphanumeric characters is replaced by a single underscore.
func Slug(s string) string {
	return nonAlphanumRe.ReplaceAllString(strings.ToLower(s), "_")
}

type Session struct {
	Name     string `json:"name"`
	Created  int64  `json:"created"`
	Attached bool   `json:"attached"`
	Cwd      string `json:"cwd,omitempty"`
}

type Manager struct{}

func New() *Manager {
	return &Manager{}
}

func (m *Manager) List() ([]Session, error) {
	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_name}:#{session_created}:#{session_attached}")
	out, err := cmd.CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "no server running") || strings.Contains(string(out), "no current") {
			return []Session{}, nil
		}
		return nil, fmt.Errorf("tmux list-sessions: %s", strings.TrimSpace(string(out)))
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	sessions := make([]Session, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}
		created, _ := strconv.ParseInt(parts[1], 10, 64)
		attached := parts[2] == "1"
		sessions = append(sessions, Session{
			Name:     parts[0],
			Created:  created,
			Attached: attached,
		})
	}
	return sessions, nil
}

func (m *Manager) Create(name, cwd string) (Session, error) {
	sessions, err := m.List()
	if err != nil {
		return Session{}, err
	}
	for _, s := range sessions {
		if s.Name == name {
			return Session{}, fmt.Errorf("session %q already exists", name)
		}
	}

	args := []string{"new-session", "-d", "-s", name}
	if cwd != "" {
		args = append(args, "-c", cwd)
	}
	cmd := exec.Command("tmux", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return Session{}, fmt.Errorf("tmux new-session: %s", strings.TrimSpace(string(out)))
	}

	return Session{Name: name, Cwd: cwd}, nil
}

func (m *Manager) Delete(name string) error {
	cmd := exec.Command("tmux", "kill-session", "-t", name)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("tmux kill-session: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func (m *Manager) Rename(oldName, newName string) error {
	cmd := exec.Command("tmux", "rename-session", "-t", oldName, newName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("tmux rename-session: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func (m *Manager) SendKeys(session, text string) error {
	cmd := exec.Command("tmux", "send-keys", "-t", session, text, "Enter")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("tmux send-keys: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// ListForProject returns all tmux sessions belonging to projectName.
// Sessions are identified by the "{slug}_" prefix; the prefix is stripped
// from the Name field of each returned Session.
func (m *Manager) ListForProject(projectName string) ([]Session, error) {
	all, err := m.List()
	if err != nil {
		return nil, err
	}
	prefix := Slug(projectName) + "_"
	var result []Session
	for _, s := range all {
		if strings.HasPrefix(s.Name, prefix) {
			s.Name = strings.TrimPrefix(s.Name, prefix)
			result = append(result, s)
		}
	}
	return result, nil
}

// CreateForProject creates a tmux session named "{slug(projectName)}_{sessionName}"
// at the given working directory. The returned Session has Name set to sessionName
// (the un-prefixed user-visible name).
func (m *Manager) CreateForProject(projectName, sessionName, cwd string) (Session, error) {
	fullName := Slug(projectName) + "_" + sessionName
	s, err := m.Create(fullName, cwd)
	if err != nil {
		return Session{}, err
	}
	s.Name = sessionName
	return s, nil
}

// DeleteForProject kills the tmux session named "{Slug(projectName)}_{sessionName}".
func (m *Manager) DeleteForProject(projectName, sessionName string) error {
	return m.Delete(Slug(projectName) + "_" + sessionName)
}

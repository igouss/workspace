package manager

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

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

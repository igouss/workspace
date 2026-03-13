package projects

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Project represents a git repository discovered on disk.
type Project struct {
	Name string
	Path string
}

// Discover scans root for top-level directories that contain a .git entry.
// Results are returned in os.ReadDir (alphabetical) order.
// Non-directory entries and directories without .git are silently skipped.
func Discover(root string) ([]Project, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("projects.Discover: readdir %s: %w", root, err)
	}

	var projects []Project
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		fullPath := filepath.Join(root, entry.Name())
		gitPath := filepath.Join(fullPath, ".git")
		if _, err := os.Stat(gitPath); err != nil {
			continue // no .git — skip
		}
		projects = append(projects, Project{Name: entry.Name(), Path: fullPath})
	}

	log.Printf("projects: discovered %d git repos in %s", len(projects), root)
	return projects, nil
}

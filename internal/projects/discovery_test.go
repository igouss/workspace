package projects

import (
	"os"
	"path/filepath"
	"testing"
)

// makeDir creates a directory (and optionally a .git subdir) inside root.
func makeDir(t *testing.T, root, name string, withGit bool) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	if withGit {
		if err := os.Mkdir(filepath.Join(dir, ".git"), 0755); err != nil {
			t.Fatalf("mkdir .git in %s: %v", name, err)
		}
	}
}

// TestDiscoverReturnsGitDirs verifies that Discover returns only dirs that
// contain a .git entry, in alphabetical order.
func TestDiscoverReturnsGitDirs(t *testing.T) {
	root := t.TempDir()

	makeDir(t, root, "alpha", true)   // has .git — should appear
	makeDir(t, root, "beta", false)   // no .git — excluded
	makeDir(t, root, "gamma", true)   // has .git — should appear
	makeDir(t, root, "zeta", false)   // no .git — excluded

	// Also create a plain file to ensure non-dirs are skipped.
	if err := os.WriteFile(filepath.Join(root, "readme.txt"), []byte("hi"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	projects, err := Discover(root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	if len(projects) != 2 {
		t.Fatalf("expected 2 projects, got %d: %v", len(projects), projects)
	}
	if projects[0].Name != "alpha" {
		t.Errorf("projects[0].Name: got %q, want %q", projects[0].Name, "alpha")
	}
	if projects[1].Name != "gamma" {
		t.Errorf("projects[1].Name: got %q, want %q", projects[1].Name, "gamma")
	}
	// Verify paths are absolute and correct.
	if projects[0].Path != filepath.Join(root, "alpha") {
		t.Errorf("projects[0].Path: got %q", projects[0].Path)
	}
}

// TestDiscoverExcludesNonGitDirs ensures that dirs without .git are excluded.
func TestDiscoverExcludesNonGitDirs(t *testing.T) {
	root := t.TempDir()
	makeDir(t, root, "nogit", false)

	projects, err := Discover(root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("expected 0 projects, got %d", len(projects))
	}
}

// TestDiscoverEmptyRoot verifies that an empty directory returns an empty
// slice without error.
func TestDiscoverEmptyRoot(t *testing.T) {
	root := t.TempDir()

	projects, err := Discover(root)
	if err != nil {
		t.Fatalf("Discover on empty root: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("expected empty slice, got %d projects", len(projects))
	}
}

// TestDiscoverAlphabeticalOrder verifies that results respect os.ReadDir order
// (alphabetical) even when dirs were created in reverse order.
func TestDiscoverAlphabeticalOrder(t *testing.T) {
	root := t.TempDir()
	// Create in reverse alpha order.
	makeDir(t, root, "zzz", true)
	makeDir(t, root, "aaa", true)
	makeDir(t, root, "mmm", true)

	projects, err := Discover(root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(projects) != 3 {
		t.Fatalf("expected 3 projects, got %d", len(projects))
	}
	names := []string{projects[0].Name, projects[1].Name, projects[2].Name}
	want := []string{"aaa", "mmm", "zzz"}
	for i, n := range names {
		if n != want[i] {
			t.Errorf("projects[%d].Name: got %q, want %q", i, n, want[i])
		}
	}
}

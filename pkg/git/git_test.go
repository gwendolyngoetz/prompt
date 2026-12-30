package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestIsRepo(t *testing.T) {
	got := IsRepo()
	want := true

	if got != want {
		t.Errorf("failed")
	}
}

func TestIsInWorkTree(t *testing.T) {
	got := IsInWorkTree()
	want := true

	if got != want {
		t.Errorf("failed")
	}
}

func TestGetRepoName(t *testing.T) {
	got := GetRepoName()
	want := "prompt"

	if got != want {
		t.Errorf("got '%s' want '%s'", got, want)
	}
}

func TestGetCloneType(t *testing.T) {
	got := GetCloneType()
	want := NonBareWorkTree

	if got != want {
		t.Errorf("got '%v' want '%v'", got, want)
	}
}

func changeDir(t *testing.T, dir string) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(wd); err != nil {
			t.Fatal(err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PWD", dir)
}

func TestSymlinkedCheckout(t *testing.T) {
	root := t.TempDir()
	checkout := filepath.Join(root, "checkout")
	if out, err := exec.Command("git", "init", checkout).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(checkout, link); err != nil {
		t.Skipf("cannot create directory symlink: %v", err)
	}
	changeDir(t, link)

	if got := GetCloneType(); got != NonBareWorkTree {
		t.Errorf("GetCloneType() = %v, want NonBareWorkTree", got)
	}
}

func TestSeparateGitDir(t *testing.T) {
	// Like a submodule, this checkout has a .git file but is not a linked worktree.
	root := t.TempDir()
	checkout := filepath.Join(root, "nested repo")
	cmd := exec.Command("git", "init", "--separate-git-dir", filepath.Join(root, "metadata"), checkout)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	subdir := filepath.Join(checkout, "src")
	if err := os.Mkdir(subdir, 0755); err != nil {
		t.Fatal(err)
	}

	changeDir(t, subdir)

	if got := GetCloneType(); got != NonBareWorkTree {
		t.Errorf("GetCloneType() = %v, want NonBareWorkTree", got)
	}
	if got := GetRepoName(); got != "nested repo" {
		t.Errorf("GetRepoName() = %q, want nested repo", got)
	}
}

func TestGetRepoRelativePath(t *testing.T) {
	got := GetRepoRelativePath()
	want := ":pkg/git"

	if got != want {
		t.Errorf("got '%s' want '%s'", got, want)
	}
}

func TestHasStatusChanges(t *testing.T) {
	got := HasStatusChanges()
	want := true

	if got != want {
		t.Errorf("got %t want %t", got, want)
	}
}

func TestHasStashes(t *testing.T) {
	got := HasStashes()
	want := true

	if got != want {
		t.Errorf("got %t want %t", got, want)
	}
}

func TestHasChanges(t *testing.T) {
	got := HasChanges()
	want := true

	if got != want {
		t.Errorf("got %t want %t", got, want)
	}
}

func TestGetBranchName(t *testing.T) {
	got := GetBranchName()
	want := "master"

	if got != want {
		t.Errorf("got '%s' want '%s'", got, want)
	}
}

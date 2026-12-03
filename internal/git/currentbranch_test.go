package git

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCurrentBranch(t *testing.T) {
	t.Run("reads the branch from .git/HEAD", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, ".git", "HEAD"), "ref: refs/heads/feat/nested-name\n")

		branch, ok := CurrentBranch(dir)
		if !ok || branch != "feat/nested-name" {
			t.Fatalf("got %q, %v; want feat/nested-name, true", branch, ok)
		}
	})

	t.Run("follows a worktree .git file", func(t *testing.T) {
		dir := t.TempDir()
		worktreeGitDir := filepath.Join(dir, "main", ".git", "worktrees", "wt")
		writeFile(t, filepath.Join(worktreeGitDir, "HEAD"), "ref: refs/heads/review\n")
		writeFile(t, filepath.Join(dir, "wt", ".git"), "gitdir: "+worktreeGitDir+"\n")

		branch, ok := CurrentBranch(filepath.Join(dir, "wt"))
		if !ok || branch != "review" {
			t.Fatalf("got %q, %v; want review, true", branch, ok)
		}
	})

	t.Run("reports a detached HEAD as no branch", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, ".git", "HEAD"), "38fca36a1b2c3d4e5f60718293a4b5c6d7e8f901\n")

		if branch, ok := CurrentBranch(dir); ok {
			t.Fatalf("got %q, true; want no branch", branch)
		}
	})

	t.Run("reports a folder outside git as no branch", func(t *testing.T) {
		if branch, ok := CurrentBranch(t.TempDir()); ok {
			t.Fatalf("got %q, true; want no branch", branch)
		}
	})
}

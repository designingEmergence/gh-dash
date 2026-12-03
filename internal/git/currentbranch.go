package git

import (
	"os"
	"path/filepath"
	"strings"
)

// CurrentBranch returns the branch checked out in the repository at dir, read
// straight from its HEAD file so it is cheap enough to call on every render.
// It follows the ".git" file that git worktrees and submodules use. It returns
// false when dir is not a repository or HEAD is detached.
func CurrentBranch(dir string) (string, bool) {
	gitDir := filepath.Join(dir, ".git")
	info, err := os.Stat(gitDir)
	if err != nil {
		return "", false
	}
	if !info.IsDir() {
		content, err := os.ReadFile(gitDir)
		if err != nil {
			return "", false
		}
		target, ok := strings.CutPrefix(strings.TrimSpace(string(content)), "gitdir:")
		if !ok {
			return "", false
		}
		target = strings.TrimSpace(target)
		if !filepath.IsAbs(target) {
			target = filepath.Join(dir, target)
		}
		gitDir = target
	}

	head, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return "", false
	}
	branch, ok := strings.CutPrefix(strings.TrimSpace(string(head)), "ref: refs/heads/")
	if !ok || branch == "" {
		return "", false
	}
	return branch, true
}

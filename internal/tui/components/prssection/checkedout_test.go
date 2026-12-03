package prssection

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/data"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/prrow"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/section"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

func newCheckedOutModel(t *testing.T, branch string) Model {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0o755))
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/"+branch+"\n"), 0o644,
	))
	return Model{BaseModel: section.BaseModel{Ctx: &context.ProgramContext{
		Config: &config.Config{RepoPaths: map[string]string{"owner/repo": dir}},
	}}}
}

func prOn(repo, branch string) prrow.Data {
	pr := &data.PullRequestData{HeadRefName: branch}
	pr.Repository.NameWithOwner = repo
	return prrow.Data{Primary: pr}
}

func TestIsCheckedOut(t *testing.T) {
	m := newCheckedOutModel(t, "feat/review-me")

	tests := []struct {
		name string
		pr   prrow.Data
		want bool
	}{
		{"branch matches the local checkout", prOn("owner/repo", "feat/review-me"), true},
		{"another branch of the same repo", prOn("owner/repo", "main"), false},
		{"same branch name in a repo with no local path", prOn("other/repo", "feat/review-me"), false},
		{"PR with no data", prrow.Data{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, m.isCheckedOut(tt.pr, map[string]string{}))
		})
	}
}

func TestIsCheckedOut_ReadsEachRepositoryOncePerRender(t *testing.T) {
	m := newCheckedOutModel(t, "feat/review-me")
	branches := map[string]string{}

	require.True(t, m.isCheckedOut(prOn("owner/repo", "feat/review-me"), branches))
	require.Equal(t, map[string]string{"owner/repo": "feat/review-me"}, branches)

	// A cached branch is used as is for the rest of the render.
	branches["owner/repo"] = "main"
	require.False(t, m.isCheckedOut(prOn("owner/repo", "feat/review-me"), branches))
}

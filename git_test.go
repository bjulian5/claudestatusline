package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetGitBranch(t *testing.T) {
	t.Run("branch ref in HEAD", func(t *testing.T) {
		tmpDir := t.TempDir()
		gitDir := filepath.Join(tmpDir, ".git")
		require.NoError(t, os.Mkdir(gitDir, 0755))

		headFile := filepath.Join(gitDir, "HEAD")
		err := os.WriteFile(headFile, []byte("ref: refs/heads/main\n"), 0644)
		require.NoError(t, err)

		branch, err := GetGitBranch(tmpDir)
		assert.NoError(t, err)
		assert.Equal(t, "main", branch)
	})

	t.Run("detached HEAD with long commit hash", func(t *testing.T) {
		tmpDir := t.TempDir()
		gitDir := filepath.Join(tmpDir, ".git")
		require.NoError(t, os.Mkdir(gitDir, 0755))

		headFile := filepath.Join(gitDir, "HEAD")
		err := os.WriteFile(headFile, []byte("abc123456789def\n"), 0644)
		require.NoError(t, err)

		branch, err := GetGitBranch(tmpDir)
		assert.NoError(t, err)
		assert.Equal(t, "abc1234...", branch)
	})

	t.Run("detached HEAD with short commit hash", func(t *testing.T) {
		tmpDir := t.TempDir()
		gitDir := filepath.Join(tmpDir, ".git")
		require.NoError(t, os.Mkdir(gitDir, 0755))

		headFile := filepath.Join(gitDir, "HEAD")
		err := os.WriteFile(headFile, []byte("abc123\n"), 0644)
		require.NoError(t, err)

		branch, err := GetGitBranch(tmpDir)
		assert.NoError(t, err)
		assert.Equal(t, "abc123", branch)
	})

	t.Run("finds git directory in parent", func(t *testing.T) {
		tmpDir := t.TempDir()
		gitDir := filepath.Join(tmpDir, ".git")
		require.NoError(t, os.Mkdir(gitDir, 0755))

		headFile := filepath.Join(gitDir, "HEAD")
		err := os.WriteFile(headFile, []byte("ref: refs/heads/develop\n"), 0644)
		require.NoError(t, err)

		subDir := filepath.Join(tmpDir, "subdir", "deep")
		require.NoError(t, os.MkdirAll(subDir, 0755))

		branch, err := GetGitBranch(subDir)
		assert.NoError(t, err)
		assert.Equal(t, "develop", branch)
	})

	t.Run("not a git repository", func(t *testing.T) {
		tmpDir := t.TempDir()
		
		branch, err := GetGitBranch(tmpDir)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not a git repository")
		assert.Empty(t, branch)
	})

	t.Run("worktree with absolute gitdir path", func(t *testing.T) {
		tmpDir := t.TempDir()

		// Set up the main repo's worktree gitdir
		worktreeGitDir := filepath.Join(tmpDir, "main-repo", ".git", "worktrees", "my-worktree")
		require.NoError(t, os.MkdirAll(worktreeGitDir, 0755))
		err := os.WriteFile(filepath.Join(worktreeGitDir, "HEAD"), []byte("ref: refs/heads/feature-branch\n"), 0644)
		require.NoError(t, err)

		// Set up the worktree directory with .git file
		worktreeDir := filepath.Join(tmpDir, "my-worktree")
		require.NoError(t, os.Mkdir(worktreeDir, 0755))
		err = os.WriteFile(filepath.Join(worktreeDir, ".git"), []byte("gitdir: "+worktreeGitDir+"\n"), 0644)
		require.NoError(t, err)

		branch, err := GetGitBranch(worktreeDir)
		assert.NoError(t, err)
		assert.Equal(t, "feature-branch", branch)
	})

	t.Run("worktree with relative gitdir path", func(t *testing.T) {
		tmpDir := t.TempDir()

		// Set up the main repo's worktree gitdir relative to the worktree
		mainGitDir := filepath.Join(tmpDir, "repo", ".git", "worktrees", "wt")
		require.NoError(t, os.MkdirAll(mainGitDir, 0755))
		err := os.WriteFile(filepath.Join(mainGitDir, "HEAD"), []byte("ref: refs/heads/dev\n"), 0644)
		require.NoError(t, err)

		// Set up the worktree directory with .git file using relative path
		worktreeDir := filepath.Join(tmpDir, "repo", "wt-dir")
		require.NoError(t, os.Mkdir(worktreeDir, 0755))
		err = os.WriteFile(filepath.Join(worktreeDir, ".git"), []byte("gitdir: ../.git/worktrees/wt\n"), 0644)
		require.NoError(t, err)

		branch, err := GetGitBranch(worktreeDir)
		assert.NoError(t, err)
		assert.Equal(t, "dev", branch)
	})

	t.Run("HEAD file unreadable", func(t *testing.T) {
		tmpDir := t.TempDir()
		gitDir := filepath.Join(tmpDir, ".git")
		require.NoError(t, os.Mkdir(gitDir, 0755))

		headFile := filepath.Join(gitDir, "HEAD")
		require.NoError(t, os.WriteFile(headFile, []byte("ref: refs/heads/main\n"), 0000))

		branch, err := GetGitBranch(tmpDir)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to read HEAD file")
		assert.Empty(t, branch)
	})
}
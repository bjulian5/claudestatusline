package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func GetGitBranch(dir string) (string, error) {
	for {
		gitDir := filepath.Join(dir, ".git")
		info, err := os.Stat(gitDir)
		if err == nil {
			actualGitDir := gitDir
			if !info.IsDir() {
				// Worktree: .git is a file containing "gitdir: <path>"
				content, err := os.ReadFile(gitDir)
				if err != nil {
					return "", fmt.Errorf("failed to read .git file: %w", err)
				}
				line := strings.TrimSpace(string(content))
				if !strings.HasPrefix(line, "gitdir: ") {
					return "", fmt.Errorf("invalid .git file format")
				}
				target := strings.TrimPrefix(line, "gitdir: ")
				if !filepath.IsAbs(target) {
					target = filepath.Join(dir, target)
				}
				actualGitDir = target
			}

			headFile := filepath.Join(actualGitDir, "HEAD")
			content, err := os.ReadFile(headFile)
			if err != nil {
				return "", fmt.Errorf("failed to read HEAD file: %w", err)
			}

			ref := strings.TrimSpace(string(content))
			if strings.HasPrefix(ref, "ref: refs/heads/") {
				return strings.TrimPrefix(ref, "ref: refs/heads/"), nil
			}

			if len(ref) >= 7 {
				return ref[:7] + "...", nil
			}
			return ref, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir || parent == "/" {
			return "", fmt.Errorf("not a git repository")
		}
		dir = parent
	}
}

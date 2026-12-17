// Copyright 2026 flc1125
// SPDX-License-Identifier: Apache-2.0

package prerelease

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func (p *releasePlan) prepareBranch(root string, skipTidy bool, output io.Writer) error {
	if _, err := runGit(root, "check-ref-format", "--branch", p.branch); err != nil {
		return err
	}
	existing, err := runGit(root, "branch", "--list", p.branch)
	if err != nil {
		return err
	}
	if existing != "" {
		return fmt.Errorf("branch %s already exists", p.branch)
	}

	hash, err := p.commitInWorktree(root, skipTidy)
	if err != nil {
		return err
	}
	if hash == "" {
		_, err := fmt.Fprintln(output, "No changes to commit.")
		return err
	}
	// Publish the local branch only after the commit and cleanup succeed.
	// Git also rejects a branch created by someone else since our first check.
	if _, err := runGit(root, "branch", "--no-track", p.branch, hash); err != nil {
		return fmt.Errorf("create branch %s at %s: %w", p.branch, hash, err)
	}
	_, err = fmt.Fprintf(output, "Created branch %s at %s\n", p.branch, hash)
	return err
}

func (p *releasePlan) commitInWorktree(root string, skipTidy bool) (hash string, err error) {
	dir, err := os.MkdirTemp("", "multimod-prerelease-*")
	if err != nil {
		return "", err
	}
	// Even a failing post-checkout hook can leave a registered worktree.
	defer func() {
		var cleanupErr error
		if _, statErr := os.Lstat(filepath.Join(dir, ".git")); errors.Is(statErr, os.ErrNotExist) {
			cleanupErr = os.Remove(dir)
		} else {
			_, cleanupErr = runGit(root, "worktree", "remove", "--force", dir)
		}
		if cleanupErr != nil && !errors.Is(cleanupErr, os.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("remove temporary worktree %s: %w", dir, cleanupErr))
		}
	}()

	if _, err := runGit(root, "worktree", "add", "--detach", dir, "HEAD"); err != nil {
		return "", err
	}
	status, err := runGit(dir, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return "", err
	}
	if status != "" {
		return "", fmt.Errorf("temporary working tree not clean after checkout: %s", status)
	}
	if err := p.apply(dir, skipTidy); err != nil {
		return "", err
	}
	if _, err := runGit(dir, "add", "--all"); err != nil {
		return "", err
	}
	// Tidy can remove the only requirement that changed.
	files, err := runGit(dir, "diff", "--cached", "--name-only")
	if err != nil || files == "" {
		return "", err
	}
	if _, err := runGit(dir, "commit", "-m", "Prepare "+strings.Join(p.sets, ", ")); err != nil {
		return "", err
	}
	return runGit(dir, "rev-parse", "HEAD")
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	// A caller such as a Git hook may export paths to its own checkout.
	cmd.Env = slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE":
			return true
		}
		return false
	})
	out, err := cmd.Output()
	if err != nil {
		if e, ok := errors.AsType[*exec.ExitError](err); ok {
			return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(e.Stderr)))
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

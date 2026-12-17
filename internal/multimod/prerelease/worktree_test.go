// Copyright 2026 flc1125
// SPDX-License-Identifier: Apache-2.0

package prerelease

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	coreBranch = "prerelease_core_v1.2.0"
	bothBranch = coreBranch + "_tools_v0.4.0"
)

func testGit(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

func initReleaseRepo(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	testGit(t, "init", "-q", "-b", "main")
	testGit(t, "config", "user.name", "Test")
	testGit(t, "config", "user.email", "test@example.com")
	require.NoError(t, os.Mkdir("cli", 0o755))
	for path, data := range map[string]string{
		"versions.yaml": `module-sets:
  core:
    version: v1.2.0
    modules: [example.com/app]
  tools:
    version: v0.4.0
    modules: [example.com/app/cli]
`,
		"go.mod":         "module example.com/app\n\ngo 1.26.0\n",
		"version.go":     "package app\n\nconst Version = \"1.0.0\"\n",
		"cli/version.go": "package cli\n\nimport _ \"example.com/app\"\n\nconst Version = \"0.1.0\"\n",
		"cli/go.mod": `module example.com/app/cli

go 1.26.0

require example.com/app v1.0.0
require example.com/unused v1.0.0

replace example.com/app => ..
`,
	} {
		require.NoError(t, os.WriteFile(path, []byte(data), 0o600))
	}
	testGit(t, "add", ".")
	testGit(t, "commit", "-qm", "initial")
}

func TestPrepareRelease(t *testing.T) {
	initReleaseRepo(t)
	base := testGit(t, "rev-parse", "HEAD")
	worktrees := testGit(t, "worktree", "list", "--porcelain")
	var output bytes.Buffer
	require.NoError(t, Run("versions.yaml", nil, Options{}, &output))

	require.Contains(t, output.String(), "Update cli/go.mod")
	require.Contains(t, output.String(), bothBranch)
	require.Contains(t, output.String(), testGit(t, "rev-parse", bothBranch))
	require.Equal(t, base, testGit(t, "rev-parse", bothBranch+"^"))
	require.Equal(t, "main", testGit(t, "branch", "--show-current"))
	require.Equal(t, worktrees, testGit(t, "worktree", "list", "--porcelain"))
	require.Empty(t, testGit(t, "status", "--porcelain"))
	require.Empty(t, testGit(t, "tag"))
	require.Contains(t, testGit(t, "show", bothBranch+":version.go"), `"1.2.0"`)
	require.Contains(t, testGit(t, "show", bothBranch+":cli/version.go"), `"0.4.0"`)
	mod := testGit(t, "show", bothBranch+":cli/go.mod")
	require.Contains(t, mod, "example.com/app v1.2.0")
	require.NotContains(t, mod, "example.com/unused")
}

func TestDirtyWorktree(t *testing.T) {
	initReleaseRepo(t)
	require.NoError(t, os.WriteFile("notes", []byte("untracked"), 0o600))
	require.ErrorContains(t, Run("versions.yaml", nil, Options{}, io.Discard), "working tree not clean")

	var preview bytes.Buffer
	require.NoError(t, Run("versions.yaml", []string{"core"}, Options{DryRun: true}, &preview))
	require.Contains(t, preview.String(), "Update cli/go.mod")
	require.NotContains(t, preview.String(), "Update cli/version.go")
	require.Equal(t, "?? notes", testGit(t, "status", "--porcelain"))

	require.NoError(t, Run("versions.yaml", []string{"core"}, Options{InPlace: true}, io.Discard))
	diff := testGit(t, "diff")
	require.Contains(t, diff, "+require example.com/app v1.2.0")
	require.NotContains(t, diff, "cli/version.go")
	mod, err := os.ReadFile("cli/go.mod")
	require.NoError(t, err)
	require.NotContains(t, string(mod), "example.com/unused")
	require.Equal(t, "main", testGit(t, "branch", "--format=%(refname:short)"))
	require.Empty(t, testGit(t, "diff", "--cached"))
}

func TestSkipTaggedSetsAndTidy(t *testing.T) {
	initReleaseRepo(t)
	testGit(t, "tag", "cli/v0.4.0")
	var output bytes.Buffer
	require.NoError(t, Run("versions.yaml", nil, Options{SkipGoModTidy: true}, &output))
	require.Contains(t, output.String(), "tools v0.4.0 (already tagged)")
	require.Contains(t, testGit(t, "show", coreBranch+":cli/go.mod"), "example.com/unused")
	require.Contains(t, testGit(t, "show", coreBranch+":cli/version.go"), `"0.1.0"`)

	testGit(t, "tag", "v1.2.0")
	output.Reset()
	require.NoError(t, Run("versions.yaml", nil, Options{}, &output))
	require.Contains(t, output.String(), "No files to update")
	require.Equal(t, "2", testGit(t, "rev-list", "--all", "--count"))
}

func TestNoVersionChanges(t *testing.T) {
	initReleaseRepo(t)
	opts := Options{InPlace: true, SkipGoModTidy: true}
	require.NoError(t, Run("versions.yaml", nil, opts, io.Discard))
	testGit(t, "commit", "-qam", "already prepared")
	before := testGit(t, "show-ref")
	var output bytes.Buffer
	require.NoError(t, Run("versions.yaml", nil, Options{}, &output))
	require.Contains(t, output.String(), "No files to update")
	require.Equal(t, before, testGit(t, "show-ref"))
	require.Empty(t, testGit(t, "status", "--porcelain"))
}

func TestInvalidVersionReferences(t *testing.T) {
	for _, tt := range []struct {
		ref  string
		want string
	}{
		{"../../outside.go", "outside working tree"},
		{"../.git/config", "inside Git metadata"},
		{"../version.go", "conflicting version changes"},
	} {
		t.Run(tt.want, func(t *testing.T) {
			initReleaseRepo(t)
			config, err := os.ReadFile("versions.yaml")
			require.NoError(t, err)
			config = append(config, "modules:\n  example.com/app/cli:\n    version-refs: ["+tt.ref+"]\n"...)
			require.NoError(t, os.WriteFile("versions.yaml", config, 0o600))
			// The shared file already matches core, but tools would overwrite it.
			require.NoError(t, os.WriteFile("version.go", []byte("package app\nconst Version = \"1.2.0\"\n"), 0o600))
			testGit(t, "commit", "-qam", "custom version references")
			require.ErrorContains(t, Run("versions.yaml", nil, Options{InPlace: true}, io.Discard), tt.want)
			require.Empty(t, testGit(t, "status", "--porcelain"))
		})
	}
}

func TestPrepareFailureLeavesCheckoutIntact(t *testing.T) {
	for _, tt := range []struct {
		name  string
		setup func(*testing.T)
		want  string
	}{
		{"existing branch", func(t *testing.T) {
			testGit(t, "branch", bothBranch)
		}, "already exists"},
		{"checkout hook", func(t *testing.T) {
			hooks := t.TempDir()
			testGit(t, "config", "core.hooksPath", filepath.ToSlash(hooks))
			require.NoError(t, os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte("#!/bin/sh\nexit 1\n"), 0o700))
		}, "git worktree"},
		{"tidy", func(t *testing.T) {
			require.NoError(t, os.WriteFile("missing.go", []byte("package app\nimport _ \"example.invalid/missing\"\n"), 0o600))
			testGit(t, "add", "missing.go")
			testGit(t, "commit", "-qm", "missing dependency")
		}, "go mod tidy"},
		{"commit", func(t *testing.T) {
			testGit(t, "config", "commit.gpgSign", "true")
			testGit(t, "config", "gpg.program", "nonexistent-signing-program")
		}, "git commit"},
		{"partial tags", func(t *testing.T) {
			config := "module-sets:\n  core:\n    version: v1.2.0\n    modules: [example.com/app, example.com/app/cli]\n"
			require.NoError(t, os.WriteFile("versions.yaml", []byte(config), 0o600))
			testGit(t, "commit", "-qam", "one set")
			testGit(t, "tag", "v1.2.0")
		}, "git tags inconsistent"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			initReleaseRepo(t)
			tt.setup(t)
			refs := testGit(t, "show-ref")
			worktrees := testGit(t, "worktree", "list", "--porcelain")
			require.ErrorContains(t, Run("versions.yaml", nil, Options{}, io.Discard), tt.want)
			require.Equal(t, refs, testGit(t, "show-ref"))
			require.Equal(t, worktrees, testGit(t, "worktree", "list", "--porcelain"))
			require.Empty(t, testGit(t, "status", "--porcelain"))
		})
	}
}

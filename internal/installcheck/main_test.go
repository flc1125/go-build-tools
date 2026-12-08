// Copyright 2026 flc1125
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/zip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/mod/module"
)

func TestFileURL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "module proxy")
	u, err := url.Parse(fileURL(path))
	require.NoError(t, err)
	require.Equal(t, "file", u.Scheme)
	require.Empty(t, u.Host)
	require.Equal(t, "/"+strings.TrimPrefix(filepath.ToSlash(path), "/"), u.Path)
	require.Contains(t, u.String(), "%20")
}

func TestVersionedInstallFromRootModule(t *testing.T) {
	root := t.TempDir()
	const modulePath = "example.com/BuildTools"
	files := map[string]string{
		".gitignore":                "ignored.txt\n",
		"go.mod":                    "module " + modulePath + "\n\ngo 1.26.0\n",
		"internal/shared/shared.go": "package shared\n\nfunc Print() {}\n",
		"internal/tools/go.mod":     "module " + modulePath + "/internal/tools\n\ngo 1.26.0\n",
		"internal/tools/tool.go":    "package tools\n",
		"obsolete.txt":              "will be removed\n",
		"ignored.txt":               "not a release file\n",
	}
	for _, dir := range []string{"crosslink", "gotmpl", "multimod"} {
		files["cmd/"+dir+"/main.go"] = "package main\n\nimport \"" + modulePath + "/internal/shared\"\n\nfunc main() { shared.Print() }\n"
	}
	for name, contents := range files {
		path := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "go.mod", "obsolete.txt"}} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = root
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", output)
	}
	require.NoError(t, os.Remove(filepath.Join(root, "obsolete.txt")))

	proxy := t.TempDir()
	path, err := writeModule(root, proxy)
	require.NoError(t, err)
	require.Equal(t, modulePath, path)
	assertZipFiles(t, proxy, modulePath)

	tmp := t.TempDir()
	env, err := installEnvironment("go", tmp, proxy, modulePath)
	require.NoError(t, err)
	env = append(env, "GOPROXY="+fileURL(proxy))
	for _, name := range []string{"crosslink", "gotmpl", "multimod"} {
		cmd := exec.CommandContext(t.Context(), "go", "install", "-modcacherw", modulePath+"/cmd/"+name+"@latest")
		cmd.Dir = tmp
		cmd.Env = env
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", output)
	}
}

func assertZipFiles(t *testing.T, proxy, modulePath string) {
	t.Helper()
	escaped, err := module.EscapePath(modulePath)
	require.NoError(t, err)
	reader, err := zip.OpenReader(filepath.Join(proxy, escaped, "@v", fixtureVersion+".zip"))
	require.NoError(t, err)
	defer func() { require.NoError(t, reader.Close()) }()
	names := make([]string, 0, len(reader.File))
	for _, file := range reader.File {
		names = append(names, strings.TrimPrefix(file.Name, modulePath+"@"+fixtureVersion+"/"))
	}
	require.ElementsMatch(t, []string{
		".gitignore", "go.mod", "internal/shared/shared.go",
		"cmd/crosslink/main.go", "cmd/gotmpl/main.go", "cmd/multimod/main.go",
	}, names)
}

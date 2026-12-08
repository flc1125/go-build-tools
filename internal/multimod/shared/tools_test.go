// Copyright The OpenTelemetry Authors
// Modified by flc1125 for github.com/flc1125/go-build-tools.
// SPDX-License-Identifier: Apache-2.0

package shared

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flc1125/go-build-tools/internal/multimod/shared/sharedtest"
)

func TestIsStableVersion(t *testing.T) {
	testCases := []struct {
		Version  string
		Expected bool
	}{
		{Version: "v1.0.0", Expected: true},
		{Version: "v1.2.3", Expected: true},
		{Version: "v1.0.0-RC1", Expected: true},
		{Version: "v1.0.0-RC2+MetaData", Expected: true},
		{Version: "v10.10.10", Expected: true},
		{Version: "v0.0.0", Expected: false},
		{Version: "v0.1.2", Expected: false},
		{Version: "v0.20.0", Expected: false},
		{Version: "v0.0.0-RC1", Expected: false},
		{Version: "not-valid-semver", Expected: false},
	}

	for _, tc := range testCases {
		actual := IsStableVersion(tc.Version)

		assert.Equal(t, tc.Expected, actual)
	}
}

func TestUpdateGoModVersions(t *testing.T) {
	tmpRootDir := t.TempDir()
	modFiles := map[string][]byte{
		filepath.Join(tmpRootDir, "test", "test1", "go.mod"): []byte("module github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1\n\n" +
			"go 1.16\n\n" +
			"require (\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2 v1.2.3-OLD\n\t" +
			"go.opentelemetry.io/other/test/test1 v1.0.0\n\t" +
			"go.opentelemetry.io/other/testroot/v2 v2.2.2\n" +
			")"),
		filepath.Join(tmpRootDir, "test", "test2", "go.mod"): []byte("module github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2\n\n" +
			"go 1.16\n\n" +
			"require (\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1 v1.2.3-OLD\n\t" +
			"go.opentelemetry.io/other/test/test1 v1.0.0\n\t" +
			"go.opentelemetry.io/other/testroot/v2 v2.2.2\n" +
			")"),
		filepath.Join(tmpRootDir, "test", "go.mod"): []byte("module github.com/flc1125/go-build-tools/multimod/internal/prerelease/test3\n\n" +
			"go 1.16\n\n" +
			"require (\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1 v1.2.3-OLD\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2 v1.2.3-OLD\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/testroot v0.1.0-shouldBe2\n\t" +
			"go.opentelemetry.io/other/test2 v0.1.0\n" +
			")"),
		filepath.Join(tmpRootDir, "go.mod"): []byte("module github.com/flc1125/go-build-tools/multimod/internal/prerelease/testroot\n\n" +
			"go 1.16\n\n" +
			"require (\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1 v1.2.3-OLD\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2 v1.2.3-OLD\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test3 v0.1.0-OLD\n\t" +
			"go.opentelemetry.io/other/test/test1 v1.0.0\n" +
			")"),
	}

	require.NoError(t, sharedtest.WriteTempFiles(modFiles), "could not create go mod file tree")

	modFilePaths := make([]ModuleFilePath, 0, len(modFiles))
	for modFilePath := range modFiles {
		modFilePaths = append(modFilePaths, ModuleFilePath(modFilePath))
	}

	expectedModFiles := map[string][]byte{
		filepath.Join(tmpRootDir, "test", "test1", "go.mod"): []byte("module github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1\n\n" +
			"go 1.16\n\n" +
			"require (\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2 v1.2.3-RC1+meta\n\t" +
			"go.opentelemetry.io/other/test/test1 v1.0.0\n\t" +
			"go.opentelemetry.io/other/testroot/v2 v2.2.2\n" +
			")"),
		filepath.Join(tmpRootDir, "test", "test2", "go.mod"): []byte("module github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2\n\n" +
			"go 1.16\n\n" +
			"require (\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1 v1.2.3-RC1+meta\n\t" +
			"go.opentelemetry.io/other/test/test1 v1.0.0\n\t" +
			"go.opentelemetry.io/other/testroot/v2 v2.2.2\n" +
			")"),
		filepath.Join(tmpRootDir, "test", "go.mod"): []byte("module github.com/flc1125/go-build-tools/multimod/internal/prerelease/test3\n\n" +
			"go 1.16\n\n" +
			"require (\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1 v1.2.3-RC1+meta\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2 v1.2.3-RC1+meta\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/testroot v0.1.0-shouldBe2\n\t" +
			"go.opentelemetry.io/other/test2 v0.1.0\n" +
			")"),
		filepath.Join(tmpRootDir, "go.mod"): []byte("module github.com/flc1125/go-build-tools/multimod/internal/prerelease/testroot\n\n" +
			"go 1.16\n\n" +
			"require (\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1 v1.2.3-RC1+meta\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2 v1.2.3-RC1+meta\n\t" +
			"github.com/flc1125/go-build-tools/multimod/internal/prerelease/test3 v0.1.0-OLD\n\t" +
			"go.opentelemetry.io/other/test/test1 v1.0.0\n" +
			")"),
	}

	newVersion := "v1.2.3-RC1+meta"
	newModRefs := []ModuleRef{
		{Path: "github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test1", Version: newVersion},
		{Path: "github.com/flc1125/go-build-tools/multimod/internal/prerelease/test/test2", Version: newVersion},
	}

	require.NoError(t, UpdateGoModFiles(modFilePaths, newModRefs))
	for modFilePath, expectedByteOutput := range expectedModFiles {
		actual, err := os.ReadFile(filepath.Clean(modFilePath))
		require.NoError(t, err)

		assert.Equal(t, bytes.TrimSpace(expectedByteOutput), bytes.TrimSpace(actual))
	}
}

func TestUpdateGoModVersionsReadError(t *testing.T) {
	path := ModuleFilePath(filepath.Join(t.TempDir(), "go.mod"))
	err := UpdateGoModFiles([]ModuleFilePath{path}, []ModuleRef{{Path: "example.com/lib", Version: "v1.2.4"}})
	assert.ErrorContains(t, err, string(path))
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestGetModuleSetNotFound(t *testing.T) {
	versioningFile := filepath.Join(testDataDir, "read_versioning_filename/versions_valid.yaml")

	_, err := GetModuleSet("missing-module-set", versioningFile)

	assert.ErrorContains(t, err, `module set "missing-module-set" not found`)
}

func TestGoModChangesPreservesRequireComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "go.mod")
	original := []byte(`module example.com/project

go 1.26.0

// example.com/direct v1.2.3
require example.com/direct v1.2.3 // required by another feature

require example.com/indirect v1.2.3 // indirect
replace example.com/direct => example.com/fork v1.2.3
`)
	require.NoError(t, os.WriteFile(path, original, 0o600))
	changes, err := GoModChanges([]ModuleFilePath{ModuleFilePath(path)}, []ModuleRef{
		{Path: "example.com/direct", Version: "v1.2.4"},
		{Path: "example.com/indirect", Version: "v1.2.4"},
		{Path: "example.com/absent", Version: "v1.2.4"},
	})
	require.NoError(t, err)
	require.Len(t, changes, 1)
	result := string(changes[0].After)
	assert.Contains(t, result, "// example.com/direct v1.2.3")
	assert.Contains(t, result, "require example.com/direct v1.2.4 // required by another feature")
	assert.Contains(t, result, "require example.com/indirect v1.2.4 // indirect")
	assert.Contains(t, result, "replace example.com/direct => example.com/fork v1.2.3")
	assert.NotContains(t, result, "example.com/absent")
}

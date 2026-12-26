// Copyright The OpenTelemetry Authors
// Modified by flc1125 for github.com/flc1125/go-build-tools.
// SPDX-License-Identifier: Apache-2.0

package crosslink

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/mod/modfile"
)

func TestCrosslink(t *testing.T) {
	lg, _ := zap.NewDevelopment()

	tests := []struct {
		testName string
		mockDir  string
		config   RunConfig
		expected map[string][]byte
	}{
		{
			testName: "testSimple",
			mockDir:  "testSimple",
			config:   DefaultRunConfig(),
			expected: map[string][]byte{
				"go.mod": []byte("module github.com/flc1125/go-build-tools/crosslink/testroot\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testA => ./testA\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testY => ./testY\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testZ => ./testZ\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ./testB"),
				filepath.Join("testA", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testA\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ../testB"),
				filepath.Join("testB", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testB\n\n" +
					"go 1.20\n\n"),
			},
		},
		{
			testName: "testCyclic",
			mockDir:  "testCyclic",
			config:   DefaultRunConfig(),
			expected: map[string][]byte{
				"go.mod": []byte("module github.com/flc1125/go-build-tools/crosslink/testroot\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testA => ./testA\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ./testB"),
				filepath.Join("testA", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testA\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ../testB\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot => ../"),
				// b has req on root but not necessary to write out with current comparison logic
				filepath.Join("testB", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testB\n\n" +
					"go 1.20\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testA => ../testA\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot => ../\n\n"),
			},
		},
		{
			testName: "testSimpleWithPrune",
			mockDir:  "testSimple",
			config: RunConfig{
				Prune:  true,
				Logger: lg,
			},
			expected: map[string][]byte{
				"go.mod": []byte("module github.com/flc1125/go-build-tools/crosslink/testroot\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testA => ./testA\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ./testB"),
				filepath.Join("testA", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testA\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ../testB"),
				filepath.Join("testB", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testB\n\n" +
					"go 1.20\n\n"),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			tmpRootDir := createTempTestDir(t, test.mockDir)
			err := renameGoMod(tmpRootDir)
			require.NoError(t, err, "error renaming gomod files")

			test.config.RootPath = tmpRootDir

			err = Crosslink(test.config)
			require.NoError(t, err, "error executing crosslink")

			for modFilePath, modFilesExpected := range test.expected {
				modFileActual, err := os.ReadFile(filepath.Clean(filepath.Join(tmpRootDir, modFilePath)))
				require.NoError(t, err, "error reading actual mod file %q", modFilePath)

				actual, err := modfile.Parse("go.mod", modFileActual, nil)
				require.NoError(t, err, "error decoding actual mod file %q", modFilePath)
				actual.Cleanup()

				expected, err := modfile.Parse("go.mod", modFilesExpected, nil)
				require.NoError(t, err, "error decoding expected mod file %q", modFilePath)
				expected.Cleanup()

				// replace structs need to be assorted to avoid flaky fails in test
				replaceSortFunc := func(x, y *modfile.Replace) bool {
					return x.Old.Path < y.Old.Path
				}

				diff := cmp.Diff(expected, actual, cmpopts.IgnoreFields(modfile.Replace{}, "Syntax"),
					cmpopts.IgnoreFields(modfile.File{}, "Require", "Exclude", "Retract", "Syntax"),
					cmpopts.SortSlices(replaceSortFunc),
				)
				assert.Empty(t, diff, "mod file %q: Replace{} mismatch (-want +got)", modFilePath)
			}
		})
	}
}

func TestCrosslinkUsesModuleDirectory(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "lib")
	require.NoError(t, os.Mkdir(nested, 0o755))
	rootFile := filepath.Join(root, "go.mod")
	require.NoError(t, os.WriteFile(rootFile, []byte("module example.com/mono\n\ngo 1.26.0\n\nrequire example.com/mono/lib/v2 v2.0.0\n"), 0o600))
	libFile := filepath.Join(nested, "go.mod")
	libContents := []byte("module example.com/mono/lib/v2\n\n\ngo 1.26.0\n")
	require.NoError(t, os.WriteFile(libFile, libContents, 0o600))

	config := DefaultRunConfig()
	config.RootPath = root
	require.NoError(t, Crosslink(config))
	output, err := os.ReadFile(rootFile)
	require.NoError(t, err)
	assert.Contains(t, string(output), "replace example.com/mono/lib/v2 => ./lib\n")
	actualLib, err := os.ReadFile(libFile)
	require.NoError(t, err)
	assert.Equal(t, libContents, actualLib)

	withOverride := string(output) + "\nreplace example.com/mono/lib/v2 v2.0.0 => ./wrong\n"
	require.NoError(t, os.WriteFile(rootFile, []byte(withOverride), 0o600))
	config.Overwrite = true
	require.NoError(t, Crosslink(config))
	actual, err := os.ReadFile(rootFile)
	require.NoError(t, err)
	assert.Equal(t, output, actual)
}

func TestCrosslinkVersionedRoot(t *testing.T) {
	config := DefaultRunConfig()
	config.RootPath = t.TempDir()
	writeModule := func(dir, contents string) string {
		t.Helper()
		path := filepath.Join(config.RootPath, dir, "go.mod")
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))
		return path
	}
	root := writeModule(".", `module example.com/mono/v4

require example.com/mono/cache/redis/v4 v4.0.0

replace example.com/mono/unused/v4 => ./unused
replace example.com/mono-extra/lib/v4 => ../lib
`)
	redis := writeModule("cache/redis", `module example.com/mono/cache/redis/v4

require example.com/mono/cache/v4 v4.0.0
`)
	writeModule("cache", "module example.com/mono/cache/v4\n")
	writeModule("external", "module example.com/mono-extra/lib/v4\n")

	config.Prune = true
	require.NoError(t, Crosslink(config))
	output, err := os.ReadFile(root)
	require.NoError(t, err)
	assert.Contains(t, string(output), "example.com/mono/cache/redis/v4 => ./cache/redis\n")
	assert.Contains(t, string(output), "example.com/mono/cache/v4 => ./cache\n")
	assert.NotContains(t, string(output), "example.com/mono/unused/v4")
	assert.Contains(t, string(output), "example.com/mono-extra/lib/v4 => ../lib")
	nested, err := os.ReadFile(redis)
	require.NoError(t, err)
	assert.Contains(t, string(nested), "example.com/mono/cache/v4 => ../\n")

	schedule := filepath.Join(config.RootPath, "schedule.txt")
	config.Validate = true
	require.NoError(t, TidyList(config, schedule))
	order, err := os.ReadFile(schedule)
	require.NoError(t, err)
	assert.Equal(t, "cache\ncache/redis\n.", string(order))
}

func TestCrosslinkReportsInvalidModuleBeforeWriting(t *testing.T) {
	root := t.TempDir()
	libFile := filepath.Join(root, "lib", "go.mod")
	badFile := filepath.Join(root, "broken", "go.mod")
	require.NoError(t, os.Mkdir(filepath.Dir(libFile), 0o755))
	require.NoError(t, os.Mkdir(filepath.Dir(badFile), 0o755))
	rootFile := filepath.Join(root, "go.mod")
	original := []byte("module example.com/mono\n\ngo 1.26.0\n\nrequire example.com/mono/lib v0.1.0\n")
	require.NoError(t, os.WriteFile(rootFile, original, 0o600))
	require.NoError(t, os.WriteFile(libFile, []byte("module example.com/mono/lib\n"), 0o600))
	require.NoError(t, os.WriteFile(badFile, []byte("module example.com/mono/broken\ninvalid directive\n"), 0o600))

	config := DefaultRunConfig()
	config.RootPath = root
	err := Crosslink(config)
	require.ErrorContains(t, err, badFile)
	require.ErrorContains(t, err, "unknown directive")
	actual, err := os.ReadFile(rootFile)
	require.NoError(t, err)
	assert.Equal(t, original, actual)
}

func TestCrosslinkReportsPartialWrite(t *testing.T) {
	root := t.TempDir()
	rootFile := filepath.Join(root, "go.mod")
	libDir := filepath.Join(root, "lib")
	libFile := filepath.Join(libDir, "go.mod")
	require.NoError(t, os.Mkdir(libDir, 0o755))
	require.NoError(t, os.WriteFile(rootFile, []byte("module example.com/mono\n\nrequire example.com/mono/lib v0.1.0\n"), 0o600))
	require.NoError(t, os.WriteFile(libFile, []byte("module example.com/mono/lib\n\nrequire example.com/mono v0.1.0\n"), 0o600))
	require.NoError(t, os.Chmod(libFile, 0o444))
	t.Cleanup(func() { assert.NoError(t, os.Chmod(libFile, 0o600)) })

	config := DefaultRunConfig()
	config.RootPath = root
	err := Crosslink(config)
	require.ErrorIs(t, err, os.ErrPermission)
	require.ErrorContains(t, err, libFile)
	assert.ErrorContains(t, err, "already updated: "+rootFile)
}

func TestOverwrite(t *testing.T) {
	lg, _ := zap.NewDevelopment()

	tests := []struct {
		testName string
		config   RunConfig
		expected map[string][]byte
	}{
		{
			testName: "testOverwrite",
			config: RunConfig{
				Verbose:       true,
				Overwrite:     true,
				ExcludedPaths: map[string]struct{}{},
				Logger:        lg,
			},
			expected: map[string][]byte{
				"go.mod": []byte("module github.com/flc1125/go-build-tools/crosslink/testroot\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testA => ./testA\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ./testB"),
				filepath.Join("testA", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testA\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ../testB"),
				filepath.Join("testB", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testB\n\n" +
					"go 1.20\n\n"),
			},
		},
		{
			testName: "testNoOverwrite",
			config: RunConfig{
				ExcludedPaths: map[string]struct{}{},
				Verbose:       true,
				Logger:        lg,
			},
			expected: map[string][]byte{
				"go.mod": []byte("module github.com/flc1125/go-build-tools/crosslink/testroot\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testA => ../testA\n\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ./testB"),
				filepath.Join("testA", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testA\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ../testB"),
				filepath.Join("testB", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testB\n\n" +
					"go 1.20\n\n"),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			tmpRootDir := createTempTestDir(t, test.testName)
			err := renameGoMod(tmpRootDir)
			require.NoError(t, err, "error renaming gomod files")

			test.config.RootPath = tmpRootDir

			err = Crosslink(test.config)
			require.NoError(t, err, "error executing crosslink")

			// a mock_test_data_expected folder could be built instead of building expected files by hand.

			for modFilePath, modFilesExpected := range test.expected {
				modFileActual, err := os.ReadFile(filepath.Clean(filepath.Join(tmpRootDir, modFilePath)))
				require.NoError(t, err, "error reading actual mod file %q", modFilePath)

				actual, err := modfile.Parse("go.mod", modFileActual, nil)
				require.NoError(t, err, "error decoding actual mod file %q", modFilePath)
				actual.Cleanup()

				expected, err := modfile.Parse("go.mod", modFilesExpected, nil)
				require.NoError(t, err, "error decoding expected mod file %q", modFilePath)
				expected.Cleanup()

				// replace structs need to be assorted to avoid flaky fails in test
				replaceSortFunc := func(x, y *modfile.Replace) bool {
					return x.Old.Path < y.Old.Path
				}

				diff := cmp.Diff(expected, actual, cmpopts.IgnoreFields(modfile.Replace{}, "Syntax"),
					cmpopts.IgnoreFields(modfile.File{}, "Require", "Exclude", "Retract", "Syntax"),
					cmpopts.SortSlices(replaceSortFunc),
				)
				assert.Empty(t, diff, "mod file %q: Replace{} mismatch (-want +got)", modFilePath)
			}
		})
	}
	err := lg.Sync()
	if err != nil {
		fmt.Printf("failed to sync logger:  %v", err)
	}
}

// Testing exclude functionality for prune, overwrite, and no overwrite.
func TestExclude(t *testing.T) {
	testName := "testExclude"
	lg, _ := zap.NewDevelopment()
	tests := []struct {
		testCase string
		config   RunConfig
	}{
		{
			testCase: "Overwrite off",
			config: RunConfig{
				Prune: true,
				ExcludedPaths: map[string]struct{}{
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB": {},
					"github.com/flc1125/go-build-tools/excludeme":                {},
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA": {},
				},
				Verbose: true,
				Logger:  lg,
			},
		},
		{
			testCase: "Overwrite on",
			config: RunConfig{
				Overwrite: true,
				Prune:     true,
				ExcludedPaths: map[string]struct{}{
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB": {},
					"github.com/flc1125/go-build-tools/excludeme":                {},
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA": {},
				},
				Logger:  lg,
				Verbose: true,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testCase, func(t *testing.T) {
			tmpRootDir := createTempTestDir(t, testName)
			err := renameGoMod(tmpRootDir)
			require.NoError(t, err, "error renaming gomod files")

			test.config.RootPath = tmpRootDir

			err = Crosslink(test.config)
			require.NoError(t, err, "error executing crosslink")

			// a mock_test_data_expected folder could be built instead of building expected files by hand.
			modFilesExpected := map[string][]byte{
				filepath.Join(tmpRootDir, "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testA => ../testA\n\n" +
					"replace github.com/flc1125/go-build-tools/excludeme => ../excludeme\n\n"),
				filepath.Join(tmpRootDir, "testA", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testA\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ../testB"),
				filepath.Join(tmpRootDir, "testB", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testB\n\n" +
					"go 1.20\n\n"),
			}

			for modFilePath, modFilesExpected := range modFilesExpected {
				modFileActual, err := os.ReadFile(filepath.Clean(modFilePath))
				require.NoError(t, err, "test case %q: error reading actual mod file %q", test.testCase, modFilePath)

				actual, err := modfile.Parse("go.mod", modFileActual, nil)
				require.NoError(t, err, "test case %q: error decoding actual mod file %q", test.testCase, modFilePath)
				actual.Cleanup()

				expected, err := modfile.Parse("go.mod", modFilesExpected, nil)
				require.NoError(t, err, "test case %q: error decoding expected mod file %q", test.testCase, modFilePath)
				expected.Cleanup()

				// replace structs need to be assorted to avoid flaky fails in test
				replaceSortFunc := func(x, y *modfile.Replace) bool {
					return x.Old.Path < y.Old.Path
				}

				diff := cmp.Diff(expected, actual, cmpopts.IgnoreFields(modfile.Replace{}, "Syntax"),
					cmpopts.IgnoreFields(modfile.File{}, "Require", "Exclude", "Retract", "Syntax"),
					cmpopts.SortSlices(replaceSortFunc),
				)
				assert.Empty(t, diff, "test case %q, mod file %q: Replace{} mismatch (-want +got)", test.testCase, modFilePath)
			}
		})
	}
}

func TestBadRootPath(t *testing.T) {
	lg, _ := zap.NewDevelopment()
	tests := []struct {
		testName      string
		setConfigPath bool
		config        RunConfig
	}{
		{
			testName:      "noGoMod",
			setConfigPath: true,
			config: RunConfig{
				Logger: lg,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			tmpRootDir := t.TempDir()
			if test.setConfigPath {
				test.config.RootPath = tmpRootDir
			}

			err := Crosslink(test.config)
			assert.Error(t, err)
			err = Prune(test.config)
			assert.Error(t, err)
		})
	}
}

// Testing skipping specified go modules.
func TestSkip(t *testing.T) {
	testName := "testSkip"
	lg, _ := zap.NewDevelopment()
	tests := []struct {
		testCase string
		config   RunConfig
	}{
		{
			testCase: "No skipped go.mod",
			config: RunConfig{
				Prune:   true,
				Verbose: true,
				Logger:  lg,
			},
		},
		{
			testCase: "Include skipped go.mod",
			config: RunConfig{
				Prune: true,
				SkippedPaths: map[string]struct{}{
					"testA/go.mod": {},
				},
				Logger:  lg,
				Verbose: true,
			},
		},
		{
			testCase: "Include non-existent go.mod",
			config: RunConfig{
				Prune: true,
				SkippedPaths: map[string]struct{}{
					"non-existent/go.mod": {},
				},
				Logger:  lg,
				Verbose: true,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testCase, func(t *testing.T) {
			tmpRootDir := createTempTestDir(t, testName)
			err := renameGoMod(tmpRootDir)
			require.NoError(t, err, "error renaming gomod files")

			test.config.RootPath = tmpRootDir

			err = Crosslink(test.config)
			require.NoError(t, err, "error message on execution %s")

			modFilesExpected := map[string][]byte{
				filepath.Join(tmpRootDir, "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testA v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testA => ./testA\n\n" +
					"replace github.com/flc1125/go-build-tools/excludeme => ../excludeme\n\n"),
				filepath.Join(tmpRootDir, "testA", "go.mod"): []byte("module github.com/flc1125/go-build-tools/crosslink/testroot/testA\n\n" +
					"go 1.20\n\n" +
					"require (\n\t" +
					"github.com/flc1125/go-build-tools/crosslink/testroot/testB v1.0.0\n" +
					")\n" +
					"replace github.com/flc1125/go-build-tools/crosslink/testroot/testB => ../testB"),
			}

			for modFilePath, modFilesExpected := range modFilesExpected {
				shouldDiffer := false
				for path := range test.config.SkippedPaths {
					if strings.HasSuffix(modFilePath, path) {
						shouldDiffer = true
					}
				}
				modFileActual, err := os.ReadFile(filepath.Clean(modFilePath))
				require.NoError(t, err, "test case %q: error reading actual mod file %q", test.testCase, modFilePath)

				actual, err := modfile.Parse("go.mod", modFileActual, nil)
				require.NoError(t, err, "test case %q: error decoding actual mod file %q", test.testCase, modFilePath)
				actual.Cleanup()

				expected, err := modfile.Parse("go.mod", modFilesExpected, nil)
				require.NoError(t, err, "test case %q: error decoding expected mod file %q", test.testCase, modFilePath)
				expected.Cleanup()

				// replace structs need to be assorted to avoid flaky fails in test
				replaceSortFunc := func(x, y *modfile.Replace) bool {
					return x.Old.Path < y.Old.Path
				}

				diff := cmp.Diff(expected, actual, cmpopts.IgnoreFields(modfile.Replace{}, "Syntax"),
					cmpopts.IgnoreFields(modfile.File{}, "Require", "Exclude", "Retract", "Syntax"),
					cmpopts.SortSlices(replaceSortFunc),
				)
				if shouldDiffer {
					assert.Empty(t, diff, "test case %q, mod file %q: Replace{} mismatch (-want +got)", test.testCase, modFilePath)
				}
			}
		})
	}
}

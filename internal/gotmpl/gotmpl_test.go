// Copyright The OpenTelemetry Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gotmpl

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	bodyPath = "testdata/in.go.tmpl"
	jsonData = `{ "pkg": "myname" }`
)

func Test(t *testing.T) {
	want, err := os.ReadFile("testdata/want.go")
	require.NoError(t, err)
	wantText := string(want)

	destPath := filepath.Join(t.TempDir(), "out.go")

	err = Render(bodyPath, jsonData, destPath)
	require.NoError(t, err)

	got, err := os.ReadFile(destPath) //nolint:gosec // It is a safe test temp filepath.
	require.NoError(t, err)
	gotText := string(got)

	assert.Equal(t, wantText, gotText)
}

func TestReplacesExistingOutput(t *testing.T) {
	want, err := os.ReadFile("testdata/want.go")
	require.NoError(t, err)

	destPath := filepath.Join(t.TempDir(), "out.go")
	require.NoError(t, os.WriteFile(destPath, []byte("old output"), 0o600))

	err = Render(bodyPath, jsonData, destPath)
	require.NoError(t, err)

	got, err := os.ReadFile(destPath) //nolint:gosec // It is a safe test temp filepath.
	require.NoError(t, err)
	assert.Equal(t, want, got)

	if runtime.GOOS != "windows" {
		info, err := os.Stat(destPath)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}
}

func TestEmptyOut(t *testing.T) {
	err := Render(bodyPath, jsonData, "")

	assert.ErrorContains(t, err, "gotmpl: output filepath must be set")
}

func TestMissingData(t *testing.T) {
	destPath := filepath.Join(t.TempDir(), "out.go")
	original := []byte("original output")
	require.NoError(t, os.WriteFile(destPath, original, 0o600))

	err := Render(bodyPath, `{ "badkey": "val" }`, destPath)

	assert.ErrorContains(t, err, "gotmpl: execution failed")
	actual, readErr := os.ReadFile(destPath) //nolint:gosec // It is a safe test temp filepath.
	require.NoError(t, readErr)
	assert.Equal(t, original, actual)
}

func TestDataIsNotJSON(t *testing.T) {
	destPath := filepath.Join(t.TempDir(), "out.go")

	err := Render(bodyPath, "{ bad[]", destPath)

	assert.ErrorContains(t, err, "gotmpl: data must be in JSON format")
}

func TestEmptyBodyPath(t *testing.T) {
	destPath := filepath.Join(t.TempDir(), "out.go")

	err := Render("", jsonData, destPath)

	assert.ErrorContains(t, err, "gotmpl: template body filepath must be set")
}

func TestNotExistingBody(t *testing.T) {
	destPath := filepath.Join(t.TempDir(), "out.go")

	err := Render("testdata/non-exiting.go", jsonData, destPath)

	assert.ErrorContains(t, err, "gotmpl: cannot parse template body file")
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestComplex(t *testing.T) {
	wantText := `myapp v2.1.0`
	destPath := filepath.Join(t.TempDir(), "complex.txt")

	bodyPath := filepath.Join(t.TempDir(), "complex.txt.tmpl")
	body := `{{.app.name}} v{{.app.version.major}}.{{.app.version.minor}}.{{.app.version.patch}}`
	jsonData := `{"app":{"name": "myapp", "version": {"major": 2, "minor": 1, "patch": 0}}}`
	err := os.WriteFile(bodyPath, ([]byte)(body), 0o600)
	require.NoError(t, err)

	err = Render(bodyPath, jsonData, destPath)
	require.NoError(t, err)

	got, err := os.ReadFile(destPath) //nolint:gosec // It is a safe test temp filepath.
	require.NoError(t, err)
	gotText := string(got)

	assert.Equal(t, wantText, gotText)
}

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

package crosslink

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"
)

// Attempts to identify a go module at the root path. If no
// go.mod file is present an error is returned.
func identifyRootModule(rootPath string) (string, error) {
	rootModPath := filepath.Clean(filepath.Join(rootPath, "go.mod"))
	rootModFile, err := os.ReadFile(rootModPath)
	if err != nil {
		return "", fmt.Errorf("failed to read go.mod file at root dir: %w", err)
	}
	path := modfile.ModulePath(rootModFile)
	if path == "" {
		return "", fmt.Errorf("%s: missing module directive", rootModPath)
	}
	return path, nil
}

// forGoModules iterates the fn for all Go modules under rootPath.
// The path argument of fn function is the path to the go.mod file
// relative to rootPath (e.g. go.mod, submodule/go.mod).
func forGoModules(rootPath string, fn func(path string) error) error {
	return fs.WalkDir(os.DirFS(rootPath), ".", func(path string, dir fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// find Go module
		if dir.IsDir() || dir.Name() != "go.mod" {
			return nil
		}

		return fn(path)
	})
}

func forGoModFiles(rc RunConfig, fn func(path string, parsed *modfile.File, original []byte) error) error {
	return forGoModules(rc.RootPath, func(path string) error {
		if _, ok := rc.SkippedPaths[path]; ok {
			return nil
		}
		fullPath := filepath.Join(rc.RootPath, path)
		modFile, err := os.ReadFile(filepath.Clean(fullPath))
		if err != nil {
			return err
		}

		modContents, err := modfile.Parse(fullPath, modFile, nil)
		if err != nil {
			return err
		}
		if modContents.Module == nil {
			return fmt.Errorf("%s: missing module directive", fullPath)
		}
		return fn(path, modContents, modFile)
	})
}

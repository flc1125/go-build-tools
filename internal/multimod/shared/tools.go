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

package shared

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"

	"github.com/flc1125/go-build-tools/internal/fileedit"
)

// IsStableVersion returns true if modSet.Version is stable (i.e. version major greater than
// or equal to v1), else false.
func IsStableVersion(v string) bool {
	return semver.Compare(semver.Major(v), "v1") >= 0
}

// GetAllModuleSetNames returns the name of all module sets given in a versioningFile.
func GetAllModuleSetNames(versioningFile, repoRoot string) ([]string, error) {
	modVersioning, err := NewModuleVersioning(versioningFile, repoRoot)
	if err != nil {
		return nil, fmt.Errorf("call failed to NewModuleVersioning: %w", err)
	}

	var modSetNames []string

	for modSetName := range modVersioning.ModSetMap {
		modSetNames = append(modSetNames, modSetName)
	}

	slices.Sort(modSetNames)
	return modSetNames, nil
}

// GetModuleSet returns the module set with the given name from the versioning file.
func GetModuleSet(modSetName, versioningFilename string) (ModuleSet, error) {
	vCfg, err := readVersioningFile(versioningFilename)
	if err != nil {
		return ModuleSet{}, fmt.Errorf("error reading versioning file %v: %w", versioningFilename, err)
	}

	modSetMap := vCfg.buildModuleSetsMap()
	modSet, ok := modSetMap[modSetName]
	if !ok {
		return ModuleSet{}, fmt.Errorf("module set %q not found in versioning file %v", modSetName, versioningFilename)
	}
	return modSet, nil
}

// GoModChanges prepares updates to existing require directives.
func GoModChanges(paths []ModuleFilePath, refs []ModuleRef) ([]fileedit.Change, error) {
	if len(refs) == 0 {
		return nil, nil
	}
	versions := make(map[string]string, len(refs))
	for _, ref := range refs {
		versions[string(ref.Path)] = ref.Version
	}

	var changes []fileedit.Change
	for _, path := range paths {
		change, err := goModChange(string(path), versions)
		if err != nil {
			return nil, fmt.Errorf("update dependencies in %s: %w", path, err)
		}
		if !bytes.Equal(change.Before, change.After) {
			changes = append(changes, change)
		}
	}
	return changes, nil
}

func goModChange(path string, versions map[string]string) (fileedit.Change, error) {
	if filepath.Base(path) != "go.mod" {
		return fileedit.Change{}, fmt.Errorf("expected a go.mod file")
	}
	before, err := os.ReadFile(path)
	if err != nil {
		return fileedit.Change{}, err
	}
	file, err := modfile.Parse(path, before, func(_, version string) (string, error) {
		if !semver.IsValid(version) {
			return "", fmt.Errorf("invalid module version %q", version)
		}
		return version, nil
	})
	if err != nil {
		return fileedit.Change{}, err
	}
	if file.Module == nil {
		return fileedit.Change{}, fmt.Errorf("missing module directive")
	}
	change := fileedit.Change{Path: path, Before: before, After: before}
	changed := false
	for _, req := range file.Require {
		path := req.Mod.Path
		version, ok := versions[path]
		if !ok || version == req.Mod.Version {
			continue
		}
		if err := file.AddRequire(path, version); err != nil {
			return fileedit.Change{}, err
		}
		changed = true
	}
	if changed {
		file.Cleanup()
		change.After, err = file.Format()
	}
	return change, err
}

// UpdateGoModFiles applies the requested dependency updates.
func UpdateGoModFiles(paths []ModuleFilePath, refs []ModuleRef) error {
	changes, err := GoModChanges(paths, refs)
	if err != nil {
		return err
	}
	return fileedit.Apply(changes)
}

// RunGoModTidy takes a ModulePathMap and runs "go mod tidy" at each module file path.
func RunGoModTidy(modPathMap ModulePathMap) error {
	for _, modFilePath := range modPathMap {
		cmd := exec.Command("go", "mod", "tidy", "-compat=1.17")
		cmd.Dir = filepath.Dir(string(modFilePath))

		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("go mod tidy failed [%v]: %w", string(out), err)
		}
	}

	return nil
}

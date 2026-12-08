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
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"go.uber.org/zap"
	"golang.org/x/mod/modfile"

	"github.com/flc1125/go-build-tools/internal/fileedit"
)

// Crosslink updates local replacements for dependencies within a repository.
func Crosslink(rc RunConfig) error {
	return updateReplacements(rc, true)
}

func updateReplacements(rc RunConfig, add bool) error {
	rc.Logger.Debug("Crosslink run config", zap.Any("run_config", rc))

	rootModulePath, err := identifyRootModule(rc.RootPath)
	if err != nil {
		return err
	}
	graph, err := buildDependencyGraph(rc, rootModulePath)
	if err != nil {
		return err
	}

	changes := make([]fileedit.Change, 0, len(graph))
	for _, name := range slices.Sorted(maps.Keys(graph)) {
		info := graph[name]
		if add {
			if err := insertReplace(info, graph, rc); err != nil {
				return fmt.Errorf("%s: %w", info.moduleContents.Syntax.Name, err)
			}
		}
		if rc.Prune {
			if err := pruneReplace(rootModulePath, info, rc); err != nil {
				return fmt.Errorf("%s: %w", info.moduleContents.Syntax.Name, err)
			}
		}
		if info.changed {
			updated, err := info.moduleContents.Format()
			if err != nil {
				return fmt.Errorf("format %s: %w", info.moduleContents.Syntax.Name, err)
			}
			changes = append(changes, fileedit.Change{
				Path: info.moduleContents.Syntax.Name, Before: info.original, After: updated,
			})
		}
	}
	return fileedit.Apply(changes)
}

func insertReplace(info *moduleInfo, graph map[string]*moduleInfo, rc RunConfig) error {
	mod := &info.moduleContents
	for _, required := range slices.Sorted(maps.Keys(info.requiredReplaceStatements)) {
		if _, excluded := rc.ExcludedPaths[required]; excluded {
			continue
		}
		target := graph[required].moduleContents.Syntax.Name
		local, err := filepath.Rel(filepath.Dir(mod.Syntax.Name), filepath.Dir(target))
		if err != nil {
			return fmt.Errorf("compute relative path to %s: %w", target, err)
		}
		local = filepath.ToSlash(local)
		switch {
		case local == "..":
			local = "../"
		case !strings.HasPrefix(local, "../"):
			local = "./" + local
		}
		if !rc.Overwrite && hasReplace(mod.Replace, required) {
			continue
		}
		if err := mod.AddReplace(required, "", local, ""); err != nil {
			return fmt.Errorf("add replace for %s: %w", required, err)
		}
		info.changed = true
	}
	return nil
}

func hasReplace(replacements []*modfile.Replace, name string) bool {
	for _, replacement := range replacements {
		if replacement.Old.Path == name {
			return true
		}
	}
	return false
}

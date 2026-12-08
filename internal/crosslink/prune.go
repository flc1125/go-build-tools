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

	"go.uber.org/zap"
)

// Prune removes unused local replacements.
func Prune(rc RunConfig) error {
	rc.Prune = true
	return updateReplacements(rc, false)
}

func pruneReplace(rootModulePath string, info *moduleInfo, rc RunConfig) error {
	mod := &info.moduleContents
	for _, replacement := range mod.Replace {
		name := replacement.Old.Path
		_, excluded := rc.ExcludedPaths[name]
		_, required := info.requiredReplaceStatements[name]
		if excluded || required || !inModuleNamespace(name, rootModulePath) {
			continue
		}
		rc.Logger.Debug("Pruning replace statement", zap.String("module", mod.Module.Mod.Path), zap.String("dependency", name))
		if err := mod.DropReplace(name, replacement.Old.Version); err != nil {
			return fmt.Errorf("drop replace for %s: %w", name, err)
		}
		info.changed = true
	}
	return nil
}

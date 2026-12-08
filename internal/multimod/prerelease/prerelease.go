// Copyright The OpenTelemetry Authors
// Modified by flc1125 for github.com/flc1125/go-build-tools.
// SPDX-License-Identifier: Apache-2.0

package prerelease

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/go-git/go-git/v5"

	"github.com/flc1125/go-build-tools/internal/fileedit"
	"github.com/flc1125/go-build-tools/internal/multimod/shared"
	"github.com/flc1125/go-build-tools/internal/repo"
)

// Run previews release changes and applies them only if requested.
func Run(versioningFile string, moduleSetNames []string, apply bool, output io.Writer) error {
	root, err := repo.FindRoot()
	if err != nil {
		return fmt.Errorf("find repository root: %w", err)
	}
	repository, err := git.PlainOpen(root)
	if err != nil {
		return fmt.Errorf("open repository %s: %w", root, err)
	}
	if len(moduleSetNames) == 0 {
		moduleSetNames, err = shared.GetAllModuleSetNames(versioningFile, root)
		if err != nil {
			return err
		}
	}
	changes, summary, err := plan(versioningFile, root, moduleSetNames, repository)
	if err != nil {
		return err
	}
	if err := printPlan(output, root, summary, changes); err != nil {
		return err
	}
	if apply {
		return fileedit.Apply(changes)
	}
	return nil
}

func plan(versioningFile, root string, names []string, repository *git.Repository) ([]fileedit.Change, []string, error) {
	var refs []shared.ModuleRef
	var modFiles shared.ModulePathMap
	summary := make([]string, 0, len(names))
	versionChanges := make(map[string]fileedit.Change)

	for _, name := range names {
		p, err := newPrerelease(versioningFile, name, root)
		if err != nil {
			return nil, nil, err
		}
		label := fmt.Sprintf("%s %s", name, p.ModSetVersion())
		if err := p.CheckGitTagsAlreadyExist(repository); err != nil {
			if _, tagged := errors.AsType[shared.ErrGitTagsAlreadyExist](err); tagged {
				summary = append(summary, label+" (already tagged)")
				continue
			}
			return nil, nil, fmt.Errorf("check tags for %s: %w", label, err)
		}

		summary = append(summary, label)
		modFiles = p.AllModPathMap
		for _, path := range p.ModSetPaths() {
			refs = append(refs, shared.ModuleRef{Path: path, Version: p.ModSetVersion()})
		}

		changes, err := p.versionFileChanges()
		if err != nil {
			return nil, nil, err
		}
		for _, change := range changes {
			if previous, ok := versionChanges[change.Path]; ok && !bytes.Equal(previous.After, change.After) {
				return nil, nil, fmt.Errorf("conflicting version changes for %s", change.Path)
			}
			versionChanges[change.Path] = change
		}
	}

	changes, err := shared.GoModChanges(slices.Sorted(maps.Values(modFiles)), refs)
	if err != nil {
		return nil, nil, err
	}
	changes = append(changes, slices.Collect(maps.Values(versionChanges))...)
	slices.SortFunc(changes, func(a, b fileedit.Change) int { return strings.Compare(a.Path, b.Path) })
	return changes, summary, nil
}

func printPlan(output io.Writer, root string, summary []string, changes []fileedit.Change) error {
	var plan strings.Builder
	for _, line := range summary {
		fmt.Fprintf(&plan, "Module set %s\n", line)
	}
	if len(changes) == 0 {
		plan.WriteString("No files to update.\n")
	}
	for _, change := range changes {
		path, err := filepath.Rel(root, change.Path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&plan, "Update %s\n", filepath.ToSlash(path))
	}
	_, err := io.WriteString(output, plan.String())
	return err
}

type prerelease struct {
	shared.ModuleSetRelease
}

func newPrerelease(versioningFile, name, root string) (prerelease, error) {
	release, err := shared.NewModuleSetRelease(versioningFile, name, root)
	if err != nil {
		return prerelease{}, fmt.Errorf("prepare module set %s: %w", name, err)
	}
	return prerelease{release}, nil
}

func (p prerelease) versionFileChanges() ([]fileedit.Change, error) {
	var changes []fileedit.Change

	for _, path := range p.ModSetPaths() {
		root := filepath.Dir(string(p.ModPathMap[path]))
		refs := p.ModInfoMap[path].VersionRefs(root)
		if len(refs) == 0 {
			fallback := filepath.Join(root, "version.go")
			if _, err := os.Stat(fallback); errors.Is(err, os.ErrNotExist) {
				continue
			} else if err != nil {
				return nil, err
			}
			refs = []string{fallback}
		}
		for _, ref := range refs {
			change, err := versionFileChange(ref, p.ModSetVersion())
			if err != nil {
				return nil, err
			}
			if !bytes.Equal(change.Before, change.After) {
				changes = append(changes, change)
			}
		}
	}
	return changes, nil
}

var verRegex = regexp.MustCompile(shared.SemverRegexNumberOnly)

func versionFileChange(path, version string) (fileedit.Change, error) {
	before, err := os.ReadFile(path)
	if err != nil {
		return fileedit.Change{}, fmt.Errorf("read version references: %w", err)
	}
	after := verRegex.ReplaceAll(before, []byte(strings.TrimPrefix(version, "v")))
	return fileedit.Change{Path: path, Before: before, After: after}, nil
}

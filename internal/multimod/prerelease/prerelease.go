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

// Options controls how to apply the plan. The default prepares a local branch.
type Options struct {
	DryRun        bool
	InPlace       bool
	SkipGoModTidy bool
}

// Run plans all selected sets together before writing any files.
func Run(versioningFile string, moduleSetNames []string, opts Options, output io.Writer) error {
	root, err := repo.FindRoot()
	if err != nil {
		return fmt.Errorf("find repository root: %w", err)
	}
	repository, err := git.PlainOpenWithOptions(root, &git.PlainOpenOptions{EnableDotGitCommonDir: true})
	if err != nil {
		return fmt.Errorf("open repository %s: %w", root, err)
	}
	if !opts.DryRun && !opts.InPlace {
		if err := shared.VerifyWorkingTreeClean(repository); err != nil {
			return err
		}
	}
	if len(moduleSetNames) == 0 {
		moduleSetNames, err = shared.GetAllModuleSetNames(versioningFile, root)
		if err != nil {
			return err
		}
	}
	p, err := plan(versioningFile, root, moduleSetNames, repository)
	if err != nil {
		return err
	}
	if err := p.print(output); err != nil {
		return err
	}
	if opts.DryRun || len(p.changes) == 0 {
		return nil
	}
	if opts.InPlace {
		return p.apply(root, opts.SkipGoModTidy)
	}
	return p.prepareBranch(root, opts.SkipGoModTidy, output)
}

// File paths are relative to the checkout so the same plan can be applied in
// a separate worktree. Tagged sets appear only in the summary.
type releasePlan struct {
	summary []string
	sets    []string
	branch  string
	changes []fileedit.Change
	tidy    shared.ModulePathMap
}

func plan(versioningFile, root string, names []string, repository *git.Repository) (*releasePlan, error) {
	var refs []shared.ModuleRef
	var modFiles shared.ModulePathMap
	result := &releasePlan{branch: "prerelease", tidy: make(shared.ModulePathMap)}
	versionChanges := make(map[string]fileedit.Change)

	for i, name := range names {
		if slices.Contains(names[:i], name) {
			continue
		}
		p, err := newPrerelease(versioningFile, name, root)
		if err != nil {
			return nil, err
		}
		label := fmt.Sprintf("%s %s", name, p.ModSetVersion())
		if err := p.CheckGitTagsAlreadyExist(repository); err != nil {
			if _, tagged := errors.AsType[shared.ErrGitTagsAlreadyExist](err); tagged {
				result.summary = append(result.summary, label+" (already tagged)")
				continue
			}
			return nil, fmt.Errorf("check tags for %s: %w", label, err)
		}

		result.summary = append(result.summary, label)
		result.sets = append(result.sets, label)
		result.branch += "_" + name + "_" + p.ModSetVersion()
		modFiles = p.AllModPathMap
		for _, path := range p.ModSetPaths() {
			refs = append(refs, shared.ModuleRef{Path: path, Version: p.ModSetVersion()})
			result.tidy[path] = modFiles[path]
		}

		changes, err := p.versionFileChanges()
		if err != nil {
			return nil, err
		}
		for _, change := range changes {
			if previous, ok := versionChanges[change.Path]; ok && !bytes.Equal(previous.After, change.After) {
				return nil, fmt.Errorf("conflicting version changes for %s", change.Path)
			}
			versionChanges[change.Path] = change
		}
	}

	modChanges, err := shared.GoModChanges(slices.Sorted(maps.Values(modFiles)), refs)
	if err != nil {
		return nil, err
	}
	for _, change := range modChanges {
		if _, ok := versionChanges[change.Path]; ok {
			return nil, fmt.Errorf("conflicting version changes for %s", change.Path)
		}
		versionChanges[change.Path] = change
	}
	if err := result.collectFiles(root, modFiles, versionChanges); err != nil {
		return nil, err
	}
	return result, nil
}

func (p *releasePlan) collectFiles(root string, modFiles shared.ModulePathMap, files map[string]fileedit.Change) error {
	// Include consumers of the selected modules, even outside the selected sets.
	for path, file := range modFiles {
		_, selected := p.tidy[path]
		_, changed := files[string(file)]
		if !selected && !changed {
			continue
		}
		rel, err := relativePath(root, string(file))
		if err != nil {
			return err
		}
		p.tidy[path] = shared.ModuleFilePath(rel)
	}
	for _, path := range slices.Sorted(maps.Keys(files)) {
		change := files[path]
		if bytes.Equal(change.Before, change.After) {
			continue
		}
		rel, err := relativePath(root, path)
		if err != nil {
			return err
		}
		change.Path = rel
		p.changes = append(p.changes, change)
	}
	return nil
}

// A path copied to another checkout must not resolve outside that checkout.
func relativePath(root, path string) (string, error) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}
	if !filepath.IsLocal(rel) {
		return "", fmt.Errorf("path outside working tree: %s", path)
	}
	for part := range strings.SplitSeq(filepath.ToSlash(rel), "/") {
		if strings.EqualFold(part, ".git") {
			return "", fmt.Errorf("path inside Git metadata: %s", path)
		}
		root = filepath.Join(root, part)
		info, err := os.Lstat(root)
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("unexpected symlink in release path: %s", root)
		}
	}
	return rel, nil
}

func (p *releasePlan) print(output io.Writer) error {
	var plan strings.Builder
	for _, line := range p.summary {
		fmt.Fprintf(&plan, "Module set %s\n", line)
	}
	if len(p.changes) == 0 {
		plan.WriteString("No files to update.\n")
	}
	for _, change := range p.changes {
		fmt.Fprintf(&plan, "Update %s\n", filepath.ToSlash(change.Path))
	}
	_, err := io.WriteString(output, plan.String())
	return err
}

func (p *releasePlan) apply(root string, skipTidy bool) error {
	changes := slices.Clone(p.changes)
	for i := range changes {
		changes[i].Path = filepath.Join(root, changes[i].Path)
	}
	if err := fileedit.Apply(changes); err != nil {
		return err
	}
	if skipTidy {
		return nil
	}
	modules := make(shared.ModulePathMap, len(p.tidy))
	for path, file := range p.tidy {
		modules[path] = shared.ModuleFilePath(filepath.Join(root, string(file)))
	}
	return shared.RunGoModTidy(modules)
}

type prerelease struct {
	shared.ModuleSetRelease
	repoRoot string
}

func newPrerelease(versioningFile, name, root string) (prerelease, error) {
	release, err := shared.NewModuleSetRelease(versioningFile, name, root)
	if err != nil {
		return prerelease{}, fmt.Errorf("prepare module set %s: %w", name, err)
	}
	return prerelease{release, root}, nil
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
			if _, err := relativePath(p.repoRoot, ref); err != nil {
				return nil, err
			}
			change, err := versionFileChange(ref, p.ModSetVersion())
			if err != nil {
				return nil, err
			}
			// Even an unchanged reference can conflict with another set's version.
			changes = append(changes, change)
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

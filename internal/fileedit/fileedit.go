// Copyright 2026 flc1125
// SPDX-License-Identifier: Apache-2.0

package fileedit

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Change replaces the contents of an existing file.
type Change struct {
	Path          string
	Before, After []byte
}

// Apply writes the changes in order and reports files already updated if a write fails.
func Apply(changes []Change) error {
	written := make([]string, 0, len(changes))
	for _, change := range changes {
		if bytes.Equal(change.Before, change.After) {
			continue
		}
		if err := write(change); err != nil {
			if len(written) != 0 {
				return fmt.Errorf("could not update %s (already updated: %s): %w", change.Path, strings.Join(written, ", "), err)
			}
			return fmt.Errorf("could not update %s: %w", change.Path, err)
		}
		written = append(written, change.Path)
	}
	return nil
}

func write(change Change) error {
	info, err := os.Lstat(change.Path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected a regular file")
	}
	if info.Mode().Perm()&0o222 == 0 {
		return fs.ErrPermission
	}
	current, err := os.ReadFile(change.Path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, change.Before) {
		return fmt.Errorf("file changed since it was read")
	}

	out, err := os.CreateTemp(filepath.Dir(change.Path), ".go-build-tools-*")
	if err != nil {
		return err
	}
	defer func() {
		_ = out.Close()
		_ = os.Remove(out.Name())
	}()
	if err := out.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if _, err := out.Write(change.After); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(out.Name(), change.Path)
}

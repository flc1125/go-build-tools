// Copyright 2026 flc1125
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrereleaseFlags(t *testing.T) {
	cmd := newPrereleaseCommand()
	for _, name := range []string{"dry-run", "in-place", "skip-go-mod-tidy"} {
		flag := cmd.Flags().Lookup(name)
		require.NotNil(t, flag)
		require.Equal(t, "false", flag.DefValue)
	}
	require.Equal(t, "s", cmd.Flags().Lookup("skip-go-mod-tidy").Shorthand)
	require.Equal(t, "m", cmd.Flags().Lookup("module-set-names").Shorthand)

	t.Chdir(t.TempDir())
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--apply"}, "unknown flag: --apply"},
		{[]string{"--dry-run", "--in-place"}, "none of the others can be"},
	} {
		cmd := newPrereleaseCommand()
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(tt.args)
		require.ErrorContains(t, cmd.Execute(), tt.want)
	}
}

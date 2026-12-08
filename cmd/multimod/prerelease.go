// Copyright The OpenTelemetry Authors
// Modified by flc1125 for github.com/flc1125/go-build-tools.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"github.com/spf13/cobra"

	"github.com/flc1125/go-build-tools/internal/multimod/prerelease"
)

func init() {
	var moduleSetNames []string
	var apply bool
	cmd := &cobra.Command{
		Use:   "prerelease",
		Short: "Preview or apply module version updates",
		Long: `Preview updates to module dependencies and version reference files.
Use --apply to write the listed changes to the current working tree.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return prerelease.Run(versioningFile, moduleSetNames, apply, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringSliceVarP(&moduleSetNames, "module-set-names", "m", nil, "module sets to update (defaults to all sets)")
	cmd.Flags().BoolVar(&apply, "apply", false, "write the planned changes")
	rootCmd.AddCommand(cmd)
}

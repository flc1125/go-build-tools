// Copyright The OpenTelemetry Authors
// Modified by flc1125 for github.com/flc1125/go-build-tools.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"github.com/spf13/cobra"

	"github.com/flc1125/go-build-tools/internal/multimod/prerelease"
)

func init() {
	rootCmd.AddCommand(newPrereleaseCommand())
}

func newPrereleaseCommand() *cobra.Command {
	var moduleSetNames []string
	var options prerelease.Options
	cmd := &cobra.Command{
		Use:   "prerelease",
		Short: "Prepare one local release branch and commit for the selected module sets",
		Long: `Update module dependencies and version references, run go mod tidy and
commit the changes on a new local branch using a temporary Git worktree.
Start with a clean working tree, including a committed versions.yaml.

Use --dry-run to preview the plan or --in-place to edit the current working
tree without creating a branch or commit. Neither mode requires a clean tree.`,
		Args:          cobra.NoArgs,
		SilenceErrors: true, // The root command reports the returned error.
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			return prerelease.Run(versioningFile, moduleSetNames, options, cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringSliceVarP(&moduleSetNames, "module-set-names", "m", nil, "module sets to update (defaults to all sets)")
	cmd.Flags().BoolVar(&options.DryRun, "dry-run", false, "preview updates without writing files or running go mod tidy")
	cmd.Flags().BoolVar(&options.InPlace, "in-place", false, "update the current working tree without committing")
	cmd.Flags().BoolVarP(&options.SkipGoModTidy, "skip-go-mod-tidy", "s", false, "skip go mod tidy")
	cmd.MarkFlagsMutuallyExclusive("dry-run", "in-place")
	return cmd
}

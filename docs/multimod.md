# multimod

`multimod` checks version configuration and prepares releases for repositories
with multiple Go modules. A module set groups modules that share one version.
Different sets can use different versions.

This document describes the commands for a target repository. For releases of
`go-build-tools` itself, use [RELEASING.md](../RELEASING.md).

## Installation

```sh
go install github.com/flc1125/go-build-tools/cmd/multimod@latest
```

Run this command from any directory. See the
[repository installation guide](../README.md#installation) for Go requirements
and [source installation](../README.md#source-installation).

## Version configuration

Create `versions.yaml` in the target Git repository's root directory. Run
`multimod` commands from that repository.

```yaml
module-sets:
  app:
    version: v0.2.0
    modules:
      - example.com/project
      - example.com/project/cli
excluded-modules:
  - example.com/project/internal/tools
```

Follow these rules:

- Give each set a name, a valid semantic version, and a list of module import paths.
- Use import paths, not filesystem paths, in `modules` and `excluded-modules`.
- Put each module in exactly one set unless you exclude it.
- Excluded modules do not receive release tags, but their dependencies can receive version updates.
- Update set versions or module groupings when you prepare a release.

The [extended example](./versions-example.yaml) also shows custom version
file references. All commands accept `--versioning-file` to select another
configuration file. The default is `versions.yaml` in the target repository's
root directory.

## Check version configuration

```sh
multimod verify
```

The command checks these conditions:

1. Each module belongs to exactly one set, unless you exclude it.
2. Every configured module exists in the repository.
3. Each set has a valid semantic version.
4. No two sets share the same nonzero major version.

It also warns when a stable module depends on an unstable module in the
repository. These warnings do not cause the command to fail.

For this check, a major version of `v1` or higher is stable. A major version
of `v0` is unstable. Dependencies come from the `require` directives in
`go.mod` files.

## Prepare a release branch

**Breaking change for v0.2.0 users.** A plain `multimod prerelease` now
creates a local branch and commit. Add `--dry-run` to existing preview scripts.
Replace `--apply` with `--in-place --skip-go-mod-tidy` to keep the old
file-only behavior.

Scripts upgrading from `v0.1.0` can keep `--skip-go-mod-tidy`. Omit
`--all-module-sets` to select all sets. Replace
`--commit-to-different-branch=false` with `--in-place` and commit the changes
yourself.

1. Update the intended versions in `versions.yaml`. Check the configuration
   and preview the selected module sets and files.

   ```sh
   multimod verify
   multimod prerelease --dry-run -m app
   ```

2. Commit the version configuration on your base branch and start from a
   clean working tree. Run the command with Git and Go on your path and a
   Git identity configured for commits.

   ```sh
   multimod prerelease -m app
   ```

3. Review the branch and commit printed by the command. For the example
   above, inspect the changes with the following command.

   ```sh
   git diff HEAD...prerelease_app_v0.2.0
   ```

4. Test the preparation branch and merge it through your normal review
   process. The command never pushes, opens a pull request or creates tags.

Omit `-m` (`--module-set-names`) to select all sets in alphabetical order.
Use `-m stable,experimental` to prepare both sets in one commit on a single
branch such as `prerelease_stable_v1.5.0_experimental_v0.8.0`. Run the command
separately for each set if you want separate branches.

The command skips sets with all their local release tags and stops if only
some tags exist for a set. It updates version references and matching
`require` directives across the repository. Keep version references inside
the repository and avoid symbolic links in their paths.

When there are updates, the command runs `go mod tidy` once in each selected,
untagged module and in any other module whose requirements changed.
Use `-s` (`--skip-go-mod-tidy`) to skip this step.

By default, preparation happens in a temporary Git worktree. An existing
target branch stops the command before it writes files. A failed update,
tidy or commit leaves the original checkout intact. If there are no changes,
the command exits successfully without creating a branch or an empty commit.

### Preview or edit the current working tree

Both modes below allow uncommitted changes. Choose one mode per invocation.

- `--dry-run` prints the planned versions and file paths. It skips all writes
  and does not run or predict the effects of `go mod tidy`.
- `--in-place` writes the changes and runs tidy in the current working tree
  without staging or committing files. If a step fails, review any changes
  already written. Use this mode to commit `versions.yaml` together with
  the updates yourself.

```sh
multimod prerelease --in-place -m app
git diff
```

## Preview and create release tags

Update your local release base after the release pull request merges.
Check that `versions.yaml` contains the intended release version.

Preview the tags without creating or deleting them:

```sh
multimod tag --module-set-name <set-name> --preview-tags
```

Preview mode does not require `--commit-hash`. Tags for submodules include the
module directory prefix, such as `cli/v0.2.0`.

Create signed tags on the merged release commit:

```sh
multimod tag --module-set-name <set-name> --commit-hash <release-commit> --print-tags
```

The command runs `git tag -a -s`. Configure Git's signing backend and signing
key before you run this command. See the
[signing requirements](../RELEASING.md#requirements).

`--print-tags` writes one tag name per line to standard output. Progress
messages go to standard error. The command does not push tags.

1. Check each tag's signature with `git tag -v <tag>`.
2. Check its commit with `git rev-list -n 1 <tag>`.
3. Push each intended tag explicitly:

   ```sh
   git push origin <tag>
   ```

Do not reuse a published tag name for a different commit. Consumers and Go
module proxies can retain the original version.

## Delete local tags

**Caution:** This command deletes local tags for the configured set and
version. It does not check whether those tags exist on a remote.

Check the release remote before you delete tags. For example:

```sh
git ls-remote --tags origin
```

Do not delete or recreate tags that consumers can already access.

To undo an unpublished local tagging mistake:

```sh
multimod tag --module-set-name <set-name> --commit-hash <tagged-commit> --delete-module-set-tags
```

Provide `--commit-hash` in deletion mode. Every tag in the configured set
must exist as an annotated tag and point to that commit. The command only
deletes local tags. It does not delete remote tags.

## Release notes

Create the GitHub releases after you push the tags. Include the changes from
the release pull request in the release notes.

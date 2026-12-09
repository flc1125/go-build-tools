# Release process

A single Git tag publishes the Go module containing `crosslink`, `gotmpl`,
and `multimod`.

## Requirements

Use the development requirements in [CONTRIBUTING.md](./CONTRIBUTING.md) and
a Git signing key configured for `git tag -s`. Pushing the tag requires write
access to the release remote.

## Prepare the release

1. Update `main` and create a release preparation branch.
2. Move the relevant `Unreleased` entries in [CHANGELOG.md](./CHANGELOG.md) to a
   dated release section and update the version links.
3. Run `make check` and `make test-race` with the latest patch release of Go 1.26
   or 1.27.
4. Commit the changelog and merge the release pull request.

## Tag the release

From the repository root, substitute your version and merged release commit.

```sh
git switch main
git pull --ff-only origin main
git tag -s v0.2.0 <release-commit> -m "Release v0.2.0"
git tag -v v0.2.0
git push origin refs/tags/v0.2.0
```

Create one GitHub release for that tag using the corresponding changelog entry.

## Verify installation

From outside the repository, install each command at the published tag. Replace
`v0.2.0` in the examples with your release tag.

```sh
go install github.com/flc1125/go-build-tools/cmd/crosslink@v0.2.0
go install github.com/flc1125/go-build-tools/cmd/gotmpl@v0.2.0
go install github.com/flc1125/go-build-tools/cmd/multimod@v0.2.0
```

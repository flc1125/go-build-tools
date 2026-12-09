# Repository Guidelines

## Project Structure & Module Organization

The root Go module ships three CLIs. Entry points live in `cmd/crosslink/`,
`cmd/multimod/`, and `cmd/gotmpl/`. Keep CLI wiring in `cmd/` and implementation
in the corresponding `internal/` packages. `internal/repo/` handles repository
and module discovery, and `internal/installcheck/` verifies versioned installs.
Tests sit beside the code. User guides live in `docs/`, README artwork in
`internal/arts/`, and pinned development tools in `internal/tools/go.mod`.

## Build, Test, and Development Commands

Use Go 1.26.0 or newer, Git, and GNU Make with a POSIX-compatible shell. Run
these commands from the repository root.

- `make build` compiles all three commands.
- `go run ./cmd/crosslink --help` runs a CLI directly from source.
- `go test ./...` runs the root module's package tests.
- `make check` checks module metadata, lint, tests, and versioned installation.
- `make test-race` runs the test suite with the race detector.

## Coding Style & Naming Conventions

Use Go's standard tab indentation and capitalization rules. Keep package names
lowercase and use MixedCaps for multiword identifiers. `make lint` runs the
pinned GolangCI-Lint with the `gofumpt` and `goimports` formatters defined in
`.golangci.yml`. `make fix` applies lint and formatting fixes and tidies both
module manifests.

## Testing Guidelines

Use Go's `testing` package and follow nearby Testify `assert` and `require`
examples. Put tests in `*_test.go` files and name them `Test<Behavior>`. Run
`go test ./internal/gotmpl -run '^TestReplacesExistingOutput$'` to focus on one
test, or `go test -cover ./...` to inspect coverage. CI runs `make check` and
`make test-race` on Linux and Windows with Go 1.26 and 1.27.

## Commit & Pull Request Guidelines

Follow the Conventional Commit style in Git history, such as
`fix(deps): update golang.org/x` or `chore(release): prepare v0.2.0`. Explain
changes to CLI behavior, configuration, or installation in the PR and list the
checks you ran. Record
notable changes under `Unreleased` in [CHANGELOG.md](./CHANGELOG.md). See
[CONTRIBUTING.md](./CONTRIBUTING.md) and [RELEASING.md](./RELEASING.md) for details.

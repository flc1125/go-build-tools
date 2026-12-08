# Contributing

## Requirements

Use Go 1.26.0 or newer, Git, and GNU Make with a POSIX-compatible shell.
Network access is needed for uncached dependencies and vulnerability data.

## Development

Run these commands from the repository root.

| Command | Purpose |
| --- | --- |
| `go test ./...` | Test all packages and commands. |
| `go run ./cmd/crosslink --help` | Run a local command directly from source. |
| `make fix` | Format Go files, tidy dependencies, and apply lint and spelling fixes. |
| `make check` | Check formatting, dependencies, static analysis, spelling, vulnerabilities, tests, license headers, and versioned installation. |
| `make test-race` | Run the tests with the race detector. |

The Makefile pins third-party check tools and installs them into `.tools/`.
CI runs the same checks and the race tests on Linux and Windows.

### Installation checks

`make install-check` packages the current checkout as a temporary root module.
It uses the tracked files and the non-ignored additions present in the working
tree. From outside the repository, it installs each command with `@latest`
through the temporary Go module proxy. It disables workspaces and uses a
temporary binary directory and module cache.

The check reuses cached downloads where possible. Published dependencies use
the configured Go proxy and checksum settings.

## Pull requests

Describe changes to command behavior, configuration, or installation and list
the checks you ran. Record notable changes in the `Unreleased` section of
[CHANGELOG.md](./CHANGELOG.md).

See [RELEASING.md](./RELEASING.md) for this repository's release workflow.

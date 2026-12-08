# go-build-tools

Reusable build tools for Go projects.

This repository provides `crosslink`, `multimod`, and `gotmpl` under the
`github.com/flc1125/go-build-tools` module path.

The three commands ship in one Go module and share a release tag.

See [CHANGELOG.md](./CHANGELOG.md) for release notes.

## Tools

### [`crosslink`](./docs/crosslink.md)

Adds local `replace` directives for dependencies between Go modules in one
repository. It also removes unused replacements, manages `go.work`, and
generates a dependency-aware order for `go mod tidy`.

### [`multimod`](./docs/multimod.md)

Checks version configuration and prepares releases for sets of Go modules in
one repository.

### [`gotmpl`](./docs/gotmpl.md)

Generates files from Go templates and JSON data.

## Installation

The tools require Go 1.26.0 or newer. Use the latest patch release of Go 1.26
or 1.27 for development and security checks.

Once the `cmd/` packages are released, install them from any directory.

```sh
go install github.com/flc1125/go-build-tools/cmd/crosslink@latest
go install github.com/flc1125/go-build-tools/cmd/multimod@latest
go install github.com/flc1125/go-build-tools/cmd/gotmpl@latest
```

Use the tag of a published release in place of `@latest` to pin it. Go installs
the executables in `GOBIN`, or in the first `GOPATH` entry's `bin` directory
when `GOBIN` is empty.

Add the installation directory to your `PATH`.

### Source installation

Install the current checkout from the repository root.

```sh
go install ./cmd/...
```

## Development

Run the tests with `go test ./...` and the full checks with `make check`.
CI checks Go 1.26 and 1.27 on Linux and Windows.

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development commands.
See [RELEASING.md](./RELEASING.md) for this repository's release process.

## License

This project is licensed under the [Apache License 2.0](./LICENSE).

The tools are derived from OpenTelemetry's Go build tools, Copyright The
OpenTelemetry Authors. See [NOTICE](./NOTICE) for attribution and
[UPSTREAM.md](./UPSTREAM.md) for provenance.

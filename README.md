<div align="center">

<img src="./internal/arts/logo.png" width="300" alt="Go gopher with a toolbox">

# Go Build Tools

Reusable build tools for Go projects.

[![CI](https://github.com/flc1125/go-build-tools/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/flc1125/go-build-tools/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/flc1125/go-build-tools)](https://github.com/flc1125/go-build-tools/releases/latest)
[![Go 1.26 or newer](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](#installation)
[![Apache 2.0 license](https://img.shields.io/github/license/flc1125/go-build-tools)](./LICENSE)

</div>

<a name="tools"></a>

## 🛠️ Tools

The three commands ship in one Go module and share a release tag.

| Command | Use it to |
| --- | --- |
| <a name="crosslink"></a>[`crosslink`](./docs/crosslink.md) | Add and prune local `replace` directives, manage `go.work`, and order `go mod tidy` across modules by dependency. |
| <a name="multimod"></a>[`multimod`](./docs/multimod.md) | Validate version configuration and prepare releases for sets of Go modules. |
| <a name="gotmpl"></a>[`gotmpl`](./docs/gotmpl.md) | Generate files from Go templates and JSON data. |

<a name="installation"></a>

## 📦 Installation

The tools require **Go 1.26.0 or newer**.

### From a release

Install the tools from any directory.

```sh
go install github.com/flc1125/go-build-tools/cmd/crosslink@latest
go install github.com/flc1125/go-build-tools/cmd/multimod@latest
go install github.com/flc1125/go-build-tools/cmd/gotmpl@latest
```

Replace `@latest` with a published tag to pin the version. When upgrading from
`v0.1.0`, add `cmd/` before the command name in your install scripts. The previous
paths with `@latest` still select the `v0.1.0` submodules.

### Source installation

Install the current checkout from the repository root.

```sh
go install ./cmd/...
```

Add `GOBIN` to your `PATH`. When `GOBIN` is empty, add the `bin` directory of the
first `GOPATH` entry.

<a name="development"></a>

## 🧪 Development

Use the latest patch release of Go 1.26 or 1.27 for development. CI tests both
versions on Linux and Windows.

- `go test ./...` runs the package tests.
- `make check` also checks module metadata, lint, and versioned installation.

See [Contributing](./CONTRIBUTING.md) for development commands, the
[Changelog](./CHANGELOG.md) for release notes, and the [release process](./RELEASING.md)
for publishing instructions.

<a name="license"></a>

## 📄 License

This project is licensed under the [Apache License 2.0](./LICENSE).

The tools are derived from OpenTelemetry's Go build tools, Copyright The
OpenTelemetry Authors. See [NOTICE](./NOTICE) for attribution and
[UPSTREAM.md](./UPSTREAM.md) for provenance.

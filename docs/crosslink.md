# crosslink

`crosslink` manages local dependencies in repositories with multiple Go
modules. It adds `replace` directives, removes unused replacements, manages
`go.work`, and generates an order for `go mod tidy`.

## Installation

```sh
go install github.com/flc1125/go-build-tools/cmd/crosslink@latest
```

Run this command from any directory. See the
[repository installation guide](../README.md#installation) for Go requirements
and [source installation](../README.md#source-installation).

## Before you run crosslink

The default command writes `go.mod` files. It adds missing replacements but
keeps existing replacements unless you specify `--overwrite`. It keeps unused
replacements unless you specify `--prune`.

Commit or save your existing changes before you run a command that changes
files. Review `git diff` after the command finishes.

## Root directory

`--root` selects the directory to scan. All commands accept this flag.

Without `--root`, `crosslink` searches the current directory and its parents
for a Git repository. It returns an error if it cannot find one.

The default command, `prune`, and `tidylist` require a `go.mod` file in the root
directory. `work` scans the selected directory for Go modules.

### Module paths and major versions

`crosslink`, `prune`, and `tidylist` use the root module path to identify
modules in the repository. If the path ends in a Go major version suffix
such as `/v2` or `/v4`, they drop that suffix when matching the namespace.
No extra flags are needed.

For example, a root module named `example.com/project/v4` uses the namespace
`example.com/project`. It includes `example.com/project/cache/v4` and
`example.com/project/codec/v2`. It excludes `example.com/project-extra/v4`.
Only a final `/vN` with N at least 2 qualifies. Paths ending in `/v1` or
using the `gopkg.in` form `.vN` keep their original namespace.

New replacements keep the full module path and point to a local directory
without a version number. If the root requires `example.com/project/cache/v4`
and its module file is at `cache/go.mod`, `crosslink` adds the following directive.

```go
replace example.com/project/cache/v4 => ./cache
```

## Add local replacements

Run the default command to add missing replacements for direct and transitive
dependencies within the root module namespace:

```sh
crosslink --root=.
```

Only dependencies with matching modules in the scanned repository receive
local replacements. The command does not add replacements for every module
in the repository.

### Overwrite existing replacements

**Caution:** `--overwrite` changes existing replacement paths and removes
their module versions.

```sh
crosslink --root=. --overwrite
```

## Remove unused replacements

**Caution:** Pruning removes unused `replace` directives from `go.mod` files.
It does not remove module directories or files.

Run `prune` to remove replacements without adding new ones:

```sh
crosslink prune --root=.
```

Use `--prune` or `-p` with the default command to add missing replacements and
remove unused replacements:

```sh
crosslink --root=. --prune
```

Pruning only removes replacements within the root module namespace. It keeps
replacements for direct and transitive dependencies. It also keeps
replacements outside that namespace.

For a versioned root, pruning covers the entire
[module namespace](#module-paths-and-major-versions), including modules with
other major versions. Use `--exclude` to protect a specific replacement.

## Exclude replacements or skip files

### `--exclude`

The default command and `prune` accept `--exclude`. Its values are module
import paths, not filesystem paths.

The flag protects replacement entries whose old module path matches a listed
value. It does not prevent changes inside the listed modules.

Use a comma-separated list without spaces:

```sh
crosslink --root=. --prune --exclude=example.com/project/a,example.com/project/b
```

You can repeat the flag instead:

```sh
crosslink --root=. --prune \
  --exclude=example.com/project/a \
  --exclude=example.com/project/b
```

### `--skip`

The default command and `tidylist` accept `--skip`. Its values are paths to
`go.mod` files, relative to `--root`.

The default command does not change these files. `tidylist` omits these files
from its dependency graph.

Use a comma-separated list without spaces:

```sh
crosslink --root=. --skip=cmd/example/go.mod,cmd/other/go.mod
```

You can repeat the flag instead:

```sh
crosslink --root=. \
  --skip=cmd/example/go.mod \
  --skip=cmd/other/go.mod
```

## Generate a workspace

`work` creates or updates `go.work`. It adds `use` directives for all Go
modules below the selected root directory.

It removes stale `use` paths that start with `./`. It keeps other existing
`use` paths and `replace` directives.

```sh
crosslink work --root=. --go=1.26.0
```

`--go` sets the Go version only when the command creates a new `go.work` file.
Its default is `1.23.0`. It does not change the version in an existing file.

Use a workspace version that supports all selected modules. The command
checks version syntax, not the modules' minimum Go versions.

## Generate a tidy order

`tidylist` writes module directories in dependency order. Each directory is
relative to `--root`, with one directory per line.

```sh
crosslink tidylist tidy-order.txt --root=.
```

The command overwrites the output file if it exists. It does not run
`go mod tidy` itself.

Run this shell example from the selected root directory to apply the order:

```sh
while IFS= read -r dir || [ -n "$dir" ]; do
  go -C "$dir" mod tidy || exit
done < tidy-order.txt
```

Modules with circular dependencies can appear more than once in the output.
Use `--allow-circular` to provide a list of directories with permitted cycles:

```sh
crosslink tidylist tidy-order.txt --root=. --allow-circular=circular.txt
```

The allowlist uses paths relative to `--root`, not module import paths.
For example:

```text
module-a
module-b
```

The file can contain empty lines and comments that start with `#`.
The command fails if the detected cycles do not match the allowlist.

Use `--validate` to check the generated order against the dependency graph:

```sh
crosslink tidylist tidy-order.txt --root=. --validate
```

## Verbose output

All commands accept `--verbose` or `-v`. Verbose output is off by default.
`--overwrite` enables it unless you explicitly set `--verbose`.

```sh
crosslink --root=. --verbose
```

To overwrite replacements without verbose output:

```sh
crosslink --root=. --overwrite --verbose=false
```

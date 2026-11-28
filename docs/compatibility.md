# The Go 1 Compatibility Promise

Version 1.0.0. This document holds the Go 1 promise for each Kibtab package.

Read [the Go 1 compatibility document](https://go.dev/doc/go1compat) first.
Read [the conventions guide](conventions.md) for the code rules.
Read [the migration guide](migration.md) for a version change.

## The Promise

The Go 1 compatibility document holds one rule.
Code that builds with Go 1 keeps building with each later Go release.

Kibtab gives the same promise to each package.
A package that builds with Go 1.22 builds with each later Go release.
The public interface of Kibtab does not change for a Go release.

## The Module

`go.mod` holds `go 1.22`.
A release keeps that line.
A language feature or a standard package from a later Go release needs a
raise of the line first.
Read [the conventions guide](conventions.md) for the rule.

## Each Package

Each package below holds the promise.
No package imports `unsafe`.
No package holds an assembly file.
No package holds a cgo file.
No package uses a compiler directive that points at an internal name.

| Package | Role |
| --- | --- |
| `client` | The folder for each spreadsheet client. |
| `cmd/kibtab` | The wiring, the routes, and the exit codes. |
| `internal/adapters/driven` | The folder for each database engine. |
| `internal/adapters/driven/contracttest` | The shared contract suites. |
| `internal/adapters/driven/postgres` | The PostgreSQL engine. |
| `internal/adapters/driver` | The folder for each transport. |
| `internal/adapters/driver/client` | The suite of the client payload. It holds tests only. |
| `internal/adapters/driver/http` | The REST transport. |
| `internal/core/domain` | The models. |
| `internal/core/metrics` | The counters at `/metrics`. |
| `internal/core/ports` | The interfaces. |
| `internal/core/services` | The use cases. |

The packages use the standard library and the dependencies in `go.mod`.
Each dependency holds the Go 1 promise for itself.

## The Check

Run each command before a release.

```bash
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go test ./...
go list -f '{{.ImportPath}} {{.CgoFiles}}' ./...
```

The last command prints one line for each package.
The line ends with `[]` when the package holds no cgo file.
An empty list for each package confirms the promise.

Run one more command to find a package that imports `unsafe`.

```bash
go list -f '{{.ImportPath}}:{{range .Imports}} {{.}}{{end}}' ./...
```

The output holds no `unsafe` entry when the promise holds.

## Next Steps

* Read [the conventions guide](conventions.md) for the code rules.
* Read [the releasing guide](releasing.md) for the release gate.
* Read [the architecture guide](architecture.md) for the tree.

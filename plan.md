# Kibtab Implementation Plan

Version 0.0.0-plan. This document holds the plan for Kibtab.
It splits the work into releases.
Each release has one version number.
The version number follows semantic versioning.

Read the sections in order.
Do not start work on a later release before the earlier release works.

## How To Use This Plan

Every task in this plan is a markdown check box.
A check box holds work that is not done.

* Mark a box with `- [x]` when the code and the release note exist.
* Never mark a box done before the code compiles and the test passes.
* Remove the checked boxes when the changelog for the version states each
  item and each deliverable exists.
* Put one line in the place of the boxes.

```markdown
Implemented, see [vX.Y.Z changelog](docs/changelogs/vX.Y.Z.md).
```

The plan holds no status field.
The check box holds the status of open work.
The replacement line holds the status of a shipped release.

Each release needs a file at `docs/changelogs/vX.Y.Z.md`.
The format is in `docs/changelogs/README.md`.
The template is in `docs/changelogs/TEMPLATE.md`.

## 1. Release Milestones

This plan holds the work, not the rules.
The rules live in [the contributing guide](CONTRIBUTING.md).
The gate for a release lives in [the releasing guide](docs/releasing.md).

| Version | Theme | Result |
| --- | --- | --- |
| v0.1.0 | Skeleton | Kibtab starts. It answers a health check. |
| v0.2.0 | Domain and ports | The pure Go logic exists. It has tests. |
| v0.3.0 | PostgreSQL adapter | Kibtab reads and writes rows. |
| v0.4.0 | Write path | A cell change writes in a transaction. |
| v0.5.0 | HTTP API | A client reads and writes over REST. |
| v0.6.0 | Office.js client | A user edits a cell in Excel. |
| v0.7.0 | Audit and locking | Kibtab records each change. It blocks a stale write. |
| v0.8.0 | Packaging | GoReleaser ships binaries. Air runs the instance. |
| v0.9.0 | Hardening | The instance survives load. It reports its health. |
| v1.0.0 | Stable | The interface freezes. |
| v1.1.0 and later | Growth | New adapters and new features. |

Every version keeps the Go 1 compatibility promise.
Read [the Go 1 compatibility document](https://go.dev/doc/go1compat)
before you change the code.
Code that builds on Go 1.22 keeps building on each later release.
The [conventions guide](docs/conventions.md) holds each rule for the code.

## 2. Release v0.1.0 - Skeleton

**Goal:** Kibtab starts and it answers a health check.

### Scope

Implemented, see [v0.1.0 changelog](docs/changelogs/v0.1.0.md).

### Out Of Scope

This release holds no database access.
This release holds no write path.

## 3. Release v0.2.0 - Domain And Ports

**Goal:** The pure domain exists and it has tests.

### Scope

Implemented, see [v0.2.0 changelog](docs/changelogs/v0.2.0.md).

### Out Of Scope

This release holds no PostgreSQL.
This release holds no HTTP.

### Done When

* [x] `CGO_ENABLED=0 go test ./internal/core/...` passes with no database.
* [x] The CI step finds no driver import in `internal/core/`.
* [x] `docs/changelogs/v0.2.0.md` exists.

## 4. Release v0.3.0 - PostgreSQL Adapter

**Goal:** Kibtab reads and writes rows in PostgreSQL.

### Scope

Implemented, see [v0.3.0 changelog](docs/changelogs/v0.3.0.md).

### Out Of Scope

This release holds no cell write path.

### Done When

* [x] The integration test writes a row and reads it back.
* [x] A second start runs the migrations again with no error.
* [x] No query in the adapter uses a string concatenation for a value.
* [x] `make notice-check` passes.
* [x] `docs/changelogs/v0.3.0.md` exists.

## 5. Release v0.4.0 - Write Path

**Goal:** A cell change writes to the database in a transaction.

### Scope

Implemented, see [v0.4.0 changelog](docs/changelogs/v0.4.0.md).

### Out Of Scope

This release holds no audit log.
This release holds no REST API.

### Done When

* [x] The race test passes. One write wins.
* [x] The rollback test passes. The other groups stay.
* [x] `docs/changelogs/v0.4.0.md` exists.

## 6. Release v0.5.0 - HTTP API

**Goal:** A client can read and write over REST.

### Scope

Implemented, see [v0.5.0 changelog](docs/changelogs/v0.5.0.md).

### Out Of Scope

This release holds no Office.js taskpane.

### Done When

* [x] Each route has a passing contract test.
* [x] The OpenAPI file matches each handler.
* [x] `make cover-verify` reports 100% for the whole module.
* [x] A change that lowers the coverage fails the gate.
* [x] `docs/changelogs/v0.5.0.md` exists.

## 7. Release v0.6.0 - Office.js Client

**Goal:** A user edits a cell in Excel and Kibtab stores it.

### Scope

Implemented, see [v0.6.0 changelog](docs/changelogs/v0.6.0.md).

### Out Of Scope

This release holds no Google Sheets code.
This release holds no store submission.

### Done When

* [ ] A manual test edits a cell in Excel. `psql` shows the new value.
* [x] The build produces the `kibtab-taskpane.zip` file.
* [x] `docs/changelogs/v0.6.0.md` exists.

## 8. Release v0.7.0 - Audit And Locking

**Goal:** Kibtab records each change and it blocks a stale write.

### Scope

Implemented, see [v0.7.0 changelog](docs/changelogs/v0.7.0.md).

### Out Of Scope

This release holds no export of an audit row.

### Done When

* [x] The test writes a cell and finds the audit row.
* [x] A stale write returns the conflict code. It writes nothing.
* [x] `docs/changelogs/v0.7.0.md` exists.

## 9. Release v0.8.0 - Packaging

**Goal:** GoReleaser ships binaries. Air runs the instance in development.

### Scope

Implemented, see [v0.8.0 changelog](docs/changelogs/v0.8.0.md).

### Out Of Scope

The default job does not push an image to a registry.
This section holds no Kubernetes guide.

### Done When

* [x] `goreleaser check` passes.
* [x] A dry run produces an archive for each target.
* [x] The image starts and answers the health check.
* [x] `ldd` reports no dynamic library for the Linux binary.
* [x] A unit test reads each deploy file. It needs no Docker.
* [x] The end-to-end test writes a row through the stack.
* [x] The image test checks the container itself.
* [x] The release test runs the binary behind Caddy.
* [x] `docs/changelogs/v0.8.0.md` exists.

## 10. Release v0.9.0 - Hardening

**Goal:** The instance survives load and it reports its health.

### Scope

* [x] Make `make test` reach 100% coverage. It starts the database.
* [x] Reuse a database that already answers on the test port.
* [x] Start the database in each coverage target.
* [x] Add the connection pool settings. Read them from the environment.
* [x] Add the rate limit. Caddy sets the limit at the edge.
* [x] Add the route `GET /metrics`. It uses the Prometheus text format.
* [x] Set a timeout on each query. It uses `KIBTAB_DB_QUERY_TIMEOUT`.
* [x] Add the metric labels. They are the route, the status, and the time.
* [x] Add the load test. It uses `k6`.
* [x] Add `docs/runbook.md`.
* [x] Add the row for the metrics library to
      `docs/THIRD_PARTY_NOTICES.md`.

### Out Of Scope

This release holds no horizontal scale.

### Done When

* [x] The load test shows no error at the target rate.
* [x] The metrics route shows the query count and the error count.
* [x] `docs/changelogs/v0.9.0.md` exists.

## 11. Release v1.0.0 - Stable

**Goal:** The public interface freezes.

### Scope

* [x] Freeze the REST paths and the JSON field names.
* [x] Freeze the CLI flags and the exit codes.
* [x] Confirm the Go 1 compatibility promise for each package.
      Read [the Go 1 compatibility document](https://go.dev/doc/go1compat).
* [x] Write the migration guide for each earlier version.
      One guide holds the steps for each version.
* [x] Confirm the Apache License 2.0 covers every file that Kibtab wrote.
      `make licence-check` holds the confirmation.
      The licence does not change at this version.
* [ ] Sign the release artefact.
* [ ] Publish the announcement.
* [x] Add the contract test suite. It runs against the frozen interface.

### Out Of Scope

This release adds no feature.

### Done When

* [x] The contract test suite passes against the frozen interface.
* [x] `docs/changelogs/v1.0.0.md` lists each change that breaks an interface
      from v0.x.
* [x] Each migration guide exists.

## 12. Releases After v1.0.0

These releases are the expected direction.
The boxes stay open until the work starts.

### v1.1.0 - Google Sheets Adapter

* [ ] Add a second inbound adapter. It uses Apps Script.
* [ ] Send the same REST payload from the adapter.

### v1.2.0 - Google Sheets Add-On

* [ ] Publish the add-on to the Google Workspace Marketplace.
* [ ] Move the taskpane code to a shared package.

### v1.3.0 - Schema Discovery

* [ ] Read the database schema. Build the table registry from it.
* [ ] Drop the need for a table list in the environment.

### v1.4.0 - Value Types

* [ ] Support the date type, the boolean type, the decimal type, and the
      enum type.
* [ ] Validate a value against the column type before the write.

### v1.5.0 - Live Sync

* [ ] Add a WebSocket channel.
* [ ] Push each change to each open taskpane.

### v1.6.0 - Offline Queue

* [ ] Store a change in the taskpane when the network fails.
* [ ] Send the change when the network returns.

### v1.7.0 - Row Security

* [ ] Read the user claims in the core.
* [ ] Add a row filter to each query.

### v1.8.0 - Multi-Database

* [ ] Add a driven adapter for DuckDB.
* [ ] Keep the core package free of a change.
* [ ] Run the `RowRepository` contract suite against DuckDB. It passes with
      no change to the suite.
* [ ] Measure the engine swap. Record the build time and the query time for
      each engine.

### v1.9.0 - Query Views

* [ ] Store a named filter with a table.
* [ ] Show the view in the taskpane.

### v2.0.0 - New Public Interface

* [ ] Replace the JSON body of the write route with a versioned envelope.
* [ ] Remove the field names from v1.
* [ ] Publish a migration guide for each v1 route.

### v3.0.0 - External Ports

* [ ] Open the port interfaces to an external module.
* [ ] Load a module at start.
* [ ] Let a module add a driven adapter.

## 13. Risk And Mitigation

| Risk | Effect | Mitigation |
| --- | --- | --- |
| A write race loses data | High | The version check runs in the transaction. |
| A large table slows the page | Medium | The page size has a limit. The key has an index. |
| Caddy holds a certificate rate limit | Medium | The stack supports a test domain first. |
| A query appears in the core layer | High | CI fails the build on a driver import. |
| A dependency needs CGO | High | The build sets `CGO_ENABLED=0`. The build then fails. |
| The interface changes after v1.0.0 | High | The contract test suite freezes the interface. |
| An upstream skill change alters the docs | Medium | The skill is vendored at a pinned commit. |

## 14. When A Release Is Done

A release is done when each check in [the releasing guide](docs/releasing.md)
passes. Read that guide before you tag a release.

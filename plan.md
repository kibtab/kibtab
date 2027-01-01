# PLAN

Kibtab turns a spreadsheet into a client for a PostgreSQL database. Releases
v0.1.0 to v0.9.0 shipped. v1.0.0 freezes the REST and CLI interface but still
needs the signed artefact and the announcement. The next priority is a Windows
machine that runs both the binary and Excel, then a Windows client with a
separate server, the admin backup, then Caddy. Risks: a write race loses data,
a large table slows the page, Caddy holds a certificate rate limit, a
dependency needs CGO, and the interface changes after v1.0.0. The quality gate
is `make check`.

## v0.1.0

### feat: Start the instance and answer a health check

Files:
- create `cmd/kibtab/main.go`
- create `docs/install.md`

- [x] Implemented, see the [v0.1.0 changelog](docs/changelogs/v0.1.0.md).

## v0.2.0

### feat: Add the domain and the ports

Files:
- create `internal/core/domain/doc.go`
- create `internal/core/ports/doc.go`
- create `docs/architecture.md`

- [x] Implemented, see the [v0.2.0 changelog](docs/changelogs/v0.2.0.md).

## v0.3.0

### feat: Add the PostgreSQL adapter

Files:
- create `internal/adapters/driven/postgres/engine.go`
- create `internal/adapters/driven/postgres/row_repository.go`

- [x] Implemented, see the [v0.3.0 changelog](docs/changelogs/v0.3.0.md).

## v0.4.0

### feat: Add the write path

Files:
- create `internal/core/services/sync.go`
- create `internal/core/domain/cell_delta.go`

- [x] Implemented, see the [v0.4.0 changelog](docs/changelogs/v0.4.0.md).

## v0.5.0

### feat: Add the HTTP API

Files:
- create `internal/adapters/driver/http/handler.go`
- create `docs/openapi.yaml`

- [x] Implemented, see the [v0.5.0 changelog](docs/changelogs/v0.5.0.md).

## v0.6.0

### feat: Add the Office.js client

Files:
- create `client/excel/src/index.ts`
- create `client/excel/manifest.xml`

- [x] Implemented, see the [v0.6.0 changelog](docs/changelogs/v0.6.0.md).

## v0.7.0

### feat: Add the audit and the locking

Files:
- create `internal/adapters/driver/http/audit.go`
- create `internal/core/domain/conflict_error.go`

- [x] Implemented, see the [v0.7.0 changelog](docs/changelogs/v0.7.0.md).

## v0.8.0

### feat: Package the release

Files:
- create `docker-compose.yml`
- create `Caddyfile`
- create `.goreleaser.yaml`
- create `docs/self-hosting/README.md`

- [x] Implemented, see the [v0.8.0 changelog](docs/changelogs/v0.8.0.md).

## v0.9.0

### feat: Harden the instance

Files:
- create `docs/runbook.md`

- [x] Implemented, see the [v0.9.0 changelog](docs/changelogs/v0.9.0.md).

## v1.0.0

### feat: Freeze the public interface

Files:
- edit `docs/openapi.yaml`
- edit `docs/compatibility.md`
- edit `docs/migration.md`
- edit `docs/cli.md`

- [x] Freeze the REST paths and the JSON field names.
- [x] Freeze the CLI flags and the exit codes.
- [x] Confirm the Go 1 compatibility promise for each package. Read the
      Go 1 compatibility document before you change the code.
- [x] Write the migration guide for each earlier version. One guide holds
      the steps for each version.
- [x] Confirm the Apache License 2.0 covers every file that Kibtab wrote.
      `make licence-check` holds the confirmation. The licence does not
      change at this version.
- [x] Add the contract test suite. It runs against the frozen interface.
- [x] The contract test suite passes against the frozen interface.
- [x] `docs/changelogs/v1.0.0.md` lists each change that breaks an
      interface from v0.x.
- [x] Each migration guide exists.

### chore: Close the v1.0.0 release

Files:
- edit `docs/changelogs/v1.0.0.md`
- edit `.goreleaser.yaml`

- [ ] Sign the release artefact.
- [ ] Publish the announcement.
- [ ] The release waits for the top-priority Windows e2e verification in
      v1.1.0. The v1.0.0 announcement goes out after that feature passes.

## v1.1.0

The top priority is a Windows device that runs both the kibtab binary and
Excel. The same device is the client and the server. Running this first shows
that a cell change in Excel is stored in PostgreSQL end to end. The repository
cannot test an Office.js host on Linux, because the host needs Windows and
Excel. Each item below depends on a real Windows machine.

### feat(client-excel): Load the taskpane on the host Windows device

The Windows device runs the kibtab binary from `cmd/kibtab` and Excel from
`client/excel`. The taskpane reaches the instance on the loopback address.

Files:
- edit `client/excel/manifest.xml`
- edit `client/excel/src/index.ts`
- edit `cmd/kibtab/main.go`

- [ ] Start the instance with `cmd/kibtab` on the Windows device. The health
      route answers on the loopback address.
- [ ] Load `manifest.xml` in Microsoft Excel on the same Windows device.
- [ ] The taskpane connects to the taskpane URL on the loopback address.
- [ ] Note that the repository tests no Office.js host, because the host
      needs Windows and Excel.

### feat(client-excel): Verify a cell edit is stored on the same device

Files:
- edit `client/excel/src/index.ts`
- edit `internal/adapters/driver/http/cells.go`

- [ ] Edit a cell in the taskpane. `psql` shows the new value on the same
      device.
- [ ] Edit one cell from two taskpanes. The second write gets the conflict
      code and the message.
- [ ] Close Excel and reopen the taskpane. The stored value is still there.

### docs: Add the same-device Windows e2e guide

Files:
- create `docs/windows-e2e.md`
- edit `docs/index.md`

Check: make docs-check

- [ ] Write the guide that runs the kibtab binary and Excel on one Windows
      device.
- [ ] Link the guide from the docs index.

## v1.2.0

A Windows device is the client. A separate device runs the kibtab binary as
the server. The Go build abstracts the difference between Windows, macOS, and
Linux servers, so the same binary runs on each platform.

### feat(build): Ship the instance for Windows, macOS, and Linux

The release archive lists the three targets. Confirm each one works as a
server that the Windows client reaches over the network.

Files:
- edit `.goreleaser.yaml`
- edit `cmd/kibtab/main.go`
- edit `docs/releasing.md`

- [ ] Confirm the release archive builds for Windows, macOS, and Linux with
      `CGO_ENABLED=0`.
- [ ] Run the instance binary as a server on a separate Windows, macOS, or
      Linux device.
- [ ] Let the Windows Excel client reach the server over the network.
- [ ] Keep no platform-specific code. Go abstracts the difference between
      the devices.

### docs: Add the cross-platform client and server guide

Files:
- create `docs/self-hosting/cross-platform.md`
- edit `docs/self-hosting/README.md`
- edit `docs/index.md`

Check: make docs-check

- [ ] Write the guide that runs the Office.js client on Windows and the server
      on a separate device.
- [ ] Document the platform differences that the Go build abstracts.
- [ ] Link the guide from the self-hosting index.
- [ ] Link the guide from the docs index.

## v1.3.0

The admin backup lets a user try Kibtab with real spreadsheet data. The admin
logs in and sets the folder that the backup reads. The initial format batch
keeps only the spreadsheet formats. The ODF format stays out of the batch, as
a lower-priority item.

### feat(admin): Add the backup interface with a login

Files:
- create `internal/core/ports/backup_service.go`
- create `internal/core/services/backup.go`
- create `internal/core/services/backup_test.go`
- create `internal/adapters/driver/http/admin.go`
- create `internal/adapters/driver/http/admin_test.go`
- edit `internal/adapters/driver/http/handler.go`
- edit `cmd/kibtab/main.go`
- edit `docs/openapi.yaml`
- edit `docs/self-hosting/configuration.md`

Check: make check

- [ ] Add a login route for the admin interface. It writes a signed session
      cookie.
- [ ] Add a route that sets the folder that the backup reads.
- [ ] Add a route that starts a backup of the folder.
- [ ] Add the backup service in the core. It scans the folder for files.
- [ ] Reject a file whose extension is not a spreadsheet format.
- [ ] Add a test for the folder scan and a test for the login route.
- [ ] Name the admin and backup settings in the configuration guide.
- [ ] Define the admin and backup routes in the REST interface.

### feat(admin): Back up only the spreadsheet formats

The initial batch holds the common spreadsheet formats. It leaves the ODF
format for a later, lower-priority item.

Files:
- edit `internal/core/services/backup.go`
- edit `internal/core/services/backup_test.go`
- edit `docs/self-hosting/configuration.md`

Check: make check

- [ ] Keep only the spreadsheet formats when the backup runs. The initial
      formats are .xlsx, .xlsm, .xls, and .csv.
- [ ] Leave the ODF format out of the initial batch.
- [ ] Add a test for the format filter.

## v1.4.0

The backup device scope sits after the cross-platform work, because the
scope overlaps with the client-and-server story. A backup can connect to one
device, to many devices, or to the current device that hosts Kibtab. The
cross-platform address knowledge helps a backup reach another device.

### feat(admin): Add the backup device scope

Files:
- edit `internal/core/ports/backup_service.go`
- edit `internal/core/services/backup.go`
- create `internal/core/services/device_scope_test.go`
- edit `internal/adapters/driver/http/admin.go`
- edit `docs/openapi.yaml`
- edit `docs/self-hosting/configuration.md`

Check: make check

- [ ] Let the admin choose the backup scope: one device, many devices, or
      the current device that hosts Kibtab.
- [ ] Store the device list with the backup settings.
- [ ] Default the scope to the current device that hosts Kibtab.
- [ ] Reuse the cross-platform device address knowledge when a backup reaches
      another device.

## v1.5.0

Caddy fronts the instance from the edge. The set-up guide joins the
self-hosting guides. An Alpine image serves Kibtab behind Caddy in the
compose stack.

### docs: Add the Caddy setup guide

Files:
- create `docs/self-hosting/caddy.md`
- edit `docs/self-hosting/README.md`
- edit `docs/index.md`

Check: make docs-check

- [ ] Write the Caddy guide. It names the domain, the TLS certificate, the
      reverse proxy, the WebSocket upgrade, and the rate limit.
- [ ] Link the guide from the self-hosting index.
- [ ] Link the guide from the docs index.

### feat(build): Serve Kibtab with an Alpine image behind Caddy

Files:
- edit `Dockerfile`
- edit `docker-compose.yml`
- edit `Caddyfile`
- edit `docs/self-hosting/deployment.md`

Check: make check

- [ ] Serve the instance from an Alpine image at the edge with Caddy.
- [ ] Confirm the compose stack runs Caddy, the Alpine-served instance, and
      PostgreSQL.
- [ ] Document the Alpine image in the deployment guide.

## v1.6.0

### feat: Add the Google Sheets adapter

Files:
- create `client/sheets/src/index.js`
- create `client/sheets/package.json`
- edit `internal/core/services/sync.go`
- edit `docs/self-hosting/configuration.md`

- [ ] Add a second inbound adapter. It uses Apps Script.
- [ ] Send the same REST payload from the adapter.

## v1.7.0

### feat: Publish the Google Sheets add-on

Files:
- create `client/shared/src/logic.ts`
- move `client/excel/src/index.ts` -> `client/shared/src/taskpane.ts`
- create `client/sheets/src/add_on.ts`

- [ ] Publish the add-on to the Google Workspace Marketplace.
- [ ] Move the taskpane code to a shared package.

## v1.8.0

### feat: Discover the schema

Files:
- create `internal/core/services/schema.go`
- create `internal/core/services/schema_test.go`
- edit `internal/adapters/driven/postgres/table_registry.go`
- edit `cmd/kibtab/main.go`

- [ ] Read the database schema. Build the table registry from it.
- [ ] Drop the need for a table list in the environment.

## v1.9.0

### feat: Support more value types

Files:
- edit `internal/core/domain/cell_value.go`
- edit `internal/core/services/validation.go`
- edit `internal/core/services/validation_test.go`

- [ ] Support the date type, the boolean type, the decimal type, and the
      enum type.
- [ ] Validate a value against the column type before the write.

## v1.10.0

### feat: Add live sync over WebSocket

Files:
- create `internal/adapters/driver/http/ws.go`
- create `internal/adapters/driver/http/ws_test.go`
- edit `internal/adapters/driver/http/handler.go`
- edit `client/excel/src/index.ts`
- edit `docs/self-hosting/configuration.md`

- [ ] Add a WebSocket channel.
- [ ] Push each change to each open taskpane.

## v1.11.0

### feat: Queue an offline change in the taskpane

Files:
- edit `client/excel/src/index.ts`
- edit `client/excel/src/index.test.ts`

- [ ] Store a change in the taskpane when the network fails.
- [ ] Send the change when the network returns.

## v1.12.0

### feat: Add row security

Files:
- edit `internal/core/domain/sync_payload.go`
- create `internal/core/services/row_policy.go`
- edit `internal/adapters/driver/http/handler.go`

- [ ] Read the user claims in the core.
- [ ] Add a row filter to each query.

## v1.13.0

### feat: Add the DuckDB adapter

Files:
- create `internal/adapters/driven/duckdb/engine.go`
- create `internal/adapters/driven/contracttest/duckdb_test.go`
- edit `go.mod`
- edit `cmd/kibtab/main.go`

- [ ] Add a driven adapter for DuckDB.
- [ ] Keep the core package free of a change.
- [ ] Run the `RowRepository` contract suite against DuckDB. It passes with
      no change to the suite.
- [ ] Measure the engine swap. Record the build time and the query time for
      each engine.

## v1.14.0

### feat: Add query views

Files:
- edit `internal/core/domain/table_metadata.go`
- create `internal/core/services/query_view.go`
- edit `internal/adapters/driver/http/tables.go`
- edit `client/excel/src/index.ts`

- [ ] Store a named filter with a table.
- [ ] Show the view in the taskpane.

## v2.0.0

The write route changes shape, so this is the only MAJOR release. The public
interface breaks once. The migration guide carries each v1 route.

### feat: Add a versioned write envelope

Files:
- edit `internal/adapters/driver/http/codec.go`
- edit `internal/adapters/driver/http/frozen_interface_test.go`
- edit `docs/openapi.yaml`
- edit `docs/migration.md`

- [ ] Replace the JSON body of the write route with a versioned envelope.
- [ ] Remove the field names from v1.
- [ ] Publish a migration guide for each v1 route.

## v2.1.0

### feat: Open the external ports

Files:
- create `internal/plugins/`
- edit `go.mod`
- edit `cmd/kibtab/main.go`

- [ ] Open the port interfaces to an external module.
- [ ] Load a module at start.
- [ ] Let a module add a driven adapter.

## v2.2.0

The ODF format is the lowest priority of the planned work. It joins the admin
backup filter after the initial batch is proven.

### feat(admin): Back up the ODF format

Files:
- edit `internal/core/services/backup.go`
- edit `docs/self-hosting/configuration.md`

Check: make check

- [ ] Add the ODF format (.ods) to the backup filter.
- [ ] Keep the ODF format out of the default list. The admin opts in to it.
- [ ] Add a test that the backup keeps an ODF file when the admin opts in.

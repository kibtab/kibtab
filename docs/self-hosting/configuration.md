# Configuring Kibtab

Version 1.0.0. This document holds every setting for the Kibtab engine.

Read [the index](README.md) for the other guides.
Read [the deployment guide](deployment.md) for the first start.

## Status

The table below holds each setting of v1.0.0.
A later version names a new setting in its release file.
Read [the changelog format](../changelogs/README.md) for the file of a release.

## The Variables

The instance reads each setting from the environment.

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8080` | The port for the API. |
| `KIBTAB_HOST` | `127.0.0.1` | The address that the instance binds. |
| `DATABASE_URL` | None | The connection string for the database. |
| `KIBTAB_TABLES` | None | The tables in the registry. |
| `KIBTAB_DB_MAX_CONNS` | The pool default | The largest number of connections. |
| `KIBTAB_DB_MIN_CONNS` | The pool default | The smallest number of connections. |
| `KIBTAB_DB_QUERY_TIMEOUT` | `30s` | The time limit for one query. |
| `KIBTAB_AUDIT_RETENTION_DAYS` | `90` | The days to keep an audit row. |

The instance holds one engine and one transport.
The PostgreSQL engine and the HTTP transport serve v1.0.0.

## When A Setting Is Missing

An empty `DATABASE_URL` does not stop the instance.
The instance answers `GET /healthz` and `GET /metrics`.
The routes under `/v1/` answer no request.
The log holds the line `config: DATABASE_URL is not set`.

With a database set, an empty `KIBTAB_TABLES` gives an empty registry.
The route `GET /v1/tables` then returns an empty list.

An empty pool value uses the default of `pgx/v5`.
An empty `KIBTAB_DB_QUERY_TIMEOUT` uses `30s`.
An empty `KIBTAB_AUDIT_RETENTION_DAYS` uses `90`.
An empty `PORT` uses `8080`.
An empty `KIBTAB_HOST` uses `127.0.0.1`.

## When A Setting Is Wrong

A `PORT` that holds no number stops the instance at start.
A `PORT` below `1` or above `65535` stops the instance at start.
A pool size that holds no number stops the instance at start.
A timeout value that holds no duration stops the instance at start.
A timeout value below `1ms` stops the instance at start.
A retention value that holds no number stops the instance at start.
A retention value below `0` stops the instance at start.
A `DATABASE_URL` that the database rejects stops the instance at start.

The instance writes one log line and it exits with code `1`.
Read [the command guide](../cli.md) for the exit codes.
Read [the runbook](../runbook.md) when the instance exits at start.

## The Host

Keep `KIBTAB_HOST` at `127.0.0.1` on a bare host.
The proxy holds the public address.

A container sets `KIBTAB_HOST=0.0.0.0`.
The other container in the stack then reaches the API.

```bash
KIBTAB_HOST=0.0.0.0
```

## The Database

Set the connection string before the first start.

```bash
DATABASE_URL=postgres://kibtab_user:PASSWORD@db:5432/kibtab_db?sslmode=disable
```

Keep the password in a secret store.
Do not commit the value to the repository.

## The Table Registry

Set each table in the registry. Use a comma between the names.

```bash
KIBTAB_TABLES=orders,customers,inventory
```

The route `GET /v1/tables` returns the tables in this list.
The list holds each table that the taskpane shows.

## The Pool

Set the size of the connection pool for the load.

```bash
KIBTAB_DB_MAX_CONNS=20
KIBTAB_DB_MIN_CONNS=4
```

The instance opens a connection when a query arrives.
The pool holds no more than `KIBTAB_DB_MAX_CONNS` connections.

## The Query Timeout

Set the time limit for one query.

```bash
KIBTAB_DB_QUERY_TIMEOUT=30s
```

The value uses the Go duration form. Use `500ms`, `30s`, or `2m`.
The database stops a query at the limit.
The route then returns status `500` with the code `internal_error`.

## The Audit

Set the days to keep an audit row.

```bash
KIBTAB_AUDIT_RETENTION_DAYS=90
```

The retention job runs 24 hours after the start.
It runs again at each 24 hours.
It removes a row when `changed_at` is older than the retention days.
A value of `0` removes the rows at the next run.

## Check The Settings

The route `GET /healthz` returns the status and the version.
The route `GET /metrics` returns the request count.

```bash
curl localhost:8080/healthz
curl localhost:8080/metrics
```

## Next Steps

* Read [the deployment guide](deployment.md) for the first start.
* Read [the upgrade guide](upgrade.md) to apply a change.
* Read [the troubleshooting guide](troubleshooting.md) when a fault appears.

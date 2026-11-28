# Troubleshooting Kibtab

Version 0.0.0-docs. This document holds the steps to diagnose a fault.

Read [the index](README.md) for the other guides.
Read [the configuration guide](configuration.md) for each setting.

## Status

Kibtab is pre-release.
The first release is v0.1.0.
The steps below apply from v0.1.0.

## Check The State

Read the state of each service first.

```bash
docker compose ps
```

Read the log of the service that failed.

```bash
docker compose logs kibtab
docker compose logs db
docker compose logs caddy
```

## The Instance Does Not Start

The instance exits when it cannot reach the database.
Check the value of `DATABASE_URL`.
Read [the configuration guide](configuration.md) for the variable.

```bash
docker compose logs kibtab
```

The instance starts with no database when `DATABASE_URL` is empty.
The routes under `/v1/` then answer no request.
Check the value of `DATABASE_URL`.

## The Route Returns A Conflict

The instance rejects a write when the version does not match.
The sheet holds an old version.
Reload the row in the client.

Read [the architecture guide](../architecture.md) for the version check.

## A Query Is Slow

The database stops one query at `KIBTAB_DB_QUERY_TIMEOUT`.
The default is `30s`.
The route returns status `500` with the code `internal_error`.
A slow query holds one connection of the pool.
The pool runs out when each connection is busy.
Raise the largest size of the pool.

```bash
KIBTAB_DB_MAX_CONNS=40
```

Raise the timeout when a large table needs more time.

```bash
KIBTAB_DB_QUERY_TIMEOUT=2m
```

Add an index to a table when a query on it is slow.
Read [the configuration guide](configuration.md) for each pool setting.

## Caddy Holds No Certificate

Caddy needs a domain name with a DNS record for the server.
Read the file `Caddyfile` and check the domain.
The ACME service holds a low rate limit.
Use a test domain first.

```bash
docker compose logs caddy
```

## The Routes Fail After An Upgrade

A change to a REST path, a JSON field name, or a CLI flag needs a MAJOR
version.
Read [the migration guide](../migration.md) for the steps.
Read the version of the running instance.

```bash
curl localhost:8080/healthz
```

## Check The Metrics

The route `GET /metrics` returns the counters.

```bash
curl localhost:8080/metrics
```

The counters show the query count and the error count.

## Next Steps

* Read [the configuration guide](configuration.md) for each setting.
* Read [the deployment guide](deployment.md) for the first start.
* Read [the upgrade guide](upgrade.md) after a version change.
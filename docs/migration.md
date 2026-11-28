# Moving To A New Version

Version 1.0.0. This document holds the steps to move Kibtab from one version
to the next.

The steps do not change. A version adds no step to this guide.

Read [the changelog format](changelogs/README.md) for the sections of a
release file.
Read [the upgrade guide](self-hosting/upgrade.md) for the commands of a
running install.
Read [the backup guide](self-hosting/backup-restore.md) for the backup.

## The Rule

A version states the one step that it adds in the `Upgrade` section of its
release file.
Run the steps below first. Then run the step from that section.

The steps below hold for each install: a binary, a release archive, and the
Docker stack.

## The Steps

1. Read the release file of the target version.
   The file is `docs/changelogs/vX.Y.Z.md`.
2. Read the release file of each version between the two.
   A breaking change sits in the `Removed` section or in the `Changed`
   section.
3. Read the version of the running instance.

   ```bash
   curl localhost:8080/healthz
   ```

4. Take a backup.
   The restore step uses the backup when a later step fails.
5. Stop the instance.
6. Replace the binary, or pull the change and start the stack again.
   Check the checksum of a release archive first.

   ```bash
   sha256sum --check kibtab_1.0.0_checksums.txt
   ```

7. Start the instance.
   The instance runs the migrations at the start.
   Read the log for the line `kibtab <version> listens on`.
8. Check the health route.

   ```bash
   curl localhost:8080/healthz
   ```

9. Check the table list.

   ```bash
   curl localhost:8080/v1/tables
   ```

   The answer holds the same field names after a MINOR version.
   Read [the REST interface definition](openapi.yaml) for each field name.
10. Open one table in the client and read one row.

## The Rollback

Stop the instance when a step fails.
Restore the backup when the migrations changed the data.
Start the version that you ran before the change.

```bash
docker compose down
git checkout <previous-tag>
docker compose up -d
```

The rollback does not undo a migration.
Read [the backup guide](self-hosting/backup-restore.md) for the restore step.

## Each Earlier Version

The table holds the change that each earlier version needs for v1.0.0.

| Version | Change for the client | Change for the operator |
| --- | --- | --- |
| v0.1.0 to v0.9.0 | None. | Run the command with no argument. |

The interface does not move at v1.0.0.
Each v0.x path, each v0.x JSON field name, and each v0.x CLI flag stays.
Read [the v1.0.0 changelog](changelogs/v1.0.0.md) for each change.

A later version adds one row to this table.
The steps above stay the same.

## The Version Number

The number tells you which change to expect.
Read [the releasing guide](releasing.md) for the version rule.

| Part | Meaning |
| --- | --- |
| MAJOR | A REST path, a JSON field name, or a CLI flag changed. |
| MINOR | Kibtab added a feature. An old client keeps working. |
| PATCH | Kibtab fixed a defect. No interface changed. |

## Next Steps

* Read [the upgrade guide](self-hosting/upgrade.md) for the commands.
* Read [the changelog format](changelogs/README.md) for the release file.
* Read [the command guide](cli.md) for the exit codes.

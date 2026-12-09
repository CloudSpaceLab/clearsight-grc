# Phase 10 backup and recovery

No backup or restore was executed against MySQL in this workspace. The approved production backup provider, retention and recovery objectives remain O16 decisions. The following procedure is for the synthetic local database.

## Local logical backup

Run from the workspace root with development MySQL running and schema migrations paused. The command stages the dump in a private directory. A failed dump is left with a partial filename and is ineligible for the restore check. This is a transactional table dump, with no production point-in-time recovery claim. [MySQL mysqldump](https://dev.mysql.com/doc/refman/8.4/en/mysqldump.html)

```sh
(
  set -eu
  umask 077
  mkdir -p backups
  dump_dir=$(mktemp -d backups/clearsight-dev.XXXXXXXX)
  docker compose exec -T mysql sh -ec '
    export MYSQL_PWD="$MYSQL_PASSWORD"
    mysqldump --protocol=TCP -h 127.0.0.1 -u "$MYSQL_USER" \
      --single-transaction --quick --no-tablespaces --skip-add-drop-table \
      --set-gtid-purged=OFF "$MYSQL_DATABASE"
  ' > "$dump_dir/dump.sql.part"
  test -s "$dump_dir/dump.sql.part"
  mv "$dump_dir/dump.sql.part" "$dump_dir/dump.sql"
  (cd "$dump_dir" && shasum -a 256 dump.sql > SHA256SUMS)
  printf 'Backup saved in %s\n' "$dump_dir"
)
```

Keep local dumps out of version control. A Docker named volume survives ordinary shutdown and is useful for development persistence. Keep recoverable backups independent of that volume.

## Restore rehearsal in a fresh local project

Use a new Compose project and its temporary test MySQL. The restored database is separate from the normal development and test projects. Set `dump_dir` to the complete backup directory from the previous step. Do not use this procedure for a production target.

```sh
(
  set -eu
  : "${dump_dir:?Provide the path to a complete local backup}"
  (cd "$dump_dir" && shasum -a 256 -c SHA256SUMS)
  python3 scripts/init_dev_env.py --test
  scratch_project="clearsight-restore-$(date -u +%Y%m%d%H%M%S)-$$"
  restore_compose() {
    docker compose --env-file .env --env-file .env.test \
      -p "$scratch_project" --profile test "$@"
  }
  trap 'restore_compose down' EXIT
  restore_compose up -d --wait mysql-test
  restore_compose exec -T mysql-test sh -ec '
    export MYSQL_PWD="$MYSQL_PASSWORD"
    mysql --protocol=TCP -h 127.0.0.1 -u "$MYSQL_USER" "$MYSQL_DATABASE"
  ' < "$dump_dir/dump.sql"
  restore_compose exec -T mysql-test sh -ec '
    export MYSQL_PWD="$MYSQL_PASSWORD"
    mysql --protocol=TCP -h 127.0.0.1 -u "$MYSQL_USER" "$MYSQL_DATABASE" \
      -Nse "SELECT COUNT(*) FROM foundation_probe WHERE probe_key = 0x736d6f6b65 AND probe_value = 0x73796e7468657469632d7631" |
      grep -qx 1
  '
  printf 'Verified the restored synthetic probe.\n'
)
```

The query expects a dump taken after the Phase 5 migration and seed. The rehearsal cleans up only the newly named restore project. The backup file remains. Record any checksum, schema, restore or smoke failures before relying on the snapshot.

## Production recovery design and evidence

- Provision encrypted, access-controlled database and versioned object backups with approved residency, retention and separate custody. Restrict backup, recovery and decryption access. Record backup IDs, time, schema/application revision, checksum or provider integrity result, and object-version recovery watermark.
- Use the approved MySQL snapshot or backup mechanism and preserve compatible binary logs if point-in-time recovery is required. Restore the base backup and replay only the verified segment needed to reach the approved recovery point, in an isolated environment before cutover. Keep log positions, key access and replay evidence with the incident record. [MySQL point-in-time recovery](https://dev.mysql.com/doc/refman/8.4/en/point-in-time-recovery.html)
- Restore matching object versions and verify authorized version lineage, representative row counts, constraints, document digests, and worker/outbox reconciliation. Keep restored jobs and outbound mail or connectors isolated until the replay boundary is confirmed. Assess the need to revoke restored auth sessions and invalidate one-time tokens before reopening access.
- Define approved RPO and RTO, alert on missed backups or lag, rehearse restore with timed evidence, and obtain sign-off before production release. Freeze or route writes during cutover as required by the approved recovery plan. Preserve previous artifacts and recovery options until smoke checks and business reconciliation pass.

[Local database setup](PHASE_5_LOCAL_BACKEND.md) · [Data retention and file lifecycle](../architecture/OPERATIONS_AND_DATA_LIFECYCLE.md) · [O16 approval](../architecture/APPROVAL_REGISTER.md)

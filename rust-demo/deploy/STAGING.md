# Restricted staging

ClearSight Rust staging uses a standalone Compose project, a fresh MySQL 8.4
volume, and a single synthetic workspace. The Nginx container binds to
`127.0.0.1:14443` on the origin. Keep the host's public Nginx sites and DNS
outside the staging deployment. Access staging over an authenticated SSH
tunnel and verify the dedicated staging TLS certificate.

The public demo uses a separate Compose project and a separate MySQL volume.
See [Public demo deployment](PUBLIC_DEMO.md).

The workspace supports session-protected demo workflows and persistent
workspace edits. In-app role views remain a client-side preview. Keep real
business data and externally delivered invitations outside this environment.

## Build and initialize

Keep the source release separate from the staging configuration directory.
Build the image from `rust-demo/` and record the resulting image ID.

```sh
docker build -t "clearsight-rust-staging:$release" .
docker image inspect --format '{{.Id}}' "clearsight-rust-staging:$release"
```

The protected staging environment file supplies `CLEARSIGHT_RUST_IMAGE`,
`STAGING_TLS_DIR`, `DB_ROOT_PASSWORD`, `DB_RUNTIME_PASSWORD`, and
`DB_MIGRATION_PASSWORD`. Generate each database password independently
with `openssl rand -hex 32`. The TLS directory contains `cert.pem` and
`key.pem` for `localhost`. Store the independently generated demo login
password in a root-readable file apart from the source tree. Limit access
to the env file, private key, password file and backup directory.

```sh
staging() {
  docker compose --env-file "$staging_env" -f deploy/compose.staging.yaml "$@"
}
staging config --quiet
staging up -d --wait mysql
staging run --rm -T --no-deps migrate </dev/null
staging run --rm -T --no-deps backend seed-demo < "$demo_password_file"
staging up -d --wait backend proxy
```

The seed command creates the first workspace and account together. Re-running
with the same password preserves workspace changes. The application account
has data privileges inside the demo schema. The one-off migration service
uses a separate schema account for DDL.

## Verify and recover

Tunnel local port 14443 to port 14443 on the origin through SSH and use the
verified staging certificate for `https://localhost:14443`. Verify
`/health/live` and `/health/ready` return 204. Confirm that an unauthenticated
request to the workspace is denied, then verify login, the secure session
cookie, CSRF, and a workspace edit that persists after restart.

Take a logical MySQL dump as the migration user with `--single-transaction`,
`--no-tablespaces`, and `--set-gtid-purged=OFF`. Store a SHA-256 checksum
next to the private dump. Rehearse restoring it to a fresh MySQL volume
under a separate Compose project name. Compare the restored workspace
version and document digest against the source before discarding the
temporary restore project.

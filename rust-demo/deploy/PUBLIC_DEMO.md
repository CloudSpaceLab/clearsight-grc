# Public demo deployment

The public demo serves synthetic data at `https://clearsight.cloudspacetechs.com`.
The host Nginx virtual host terminates TLS and forwards requests to the Rust
container on `127.0.0.1:14444`. MySQL has no published port. The public
demo uses a separate project and volume from restricted staging.

## Install the reviewed release

Run from the `rust-demo/` release directory. Set `demo_env` to the protected
environment file containing the tested image tag and separately generated,
64-character hexadecimal values for `DB_ROOT_PASSWORD`,
`DB_MIGRATION_PASSWORD`, and `DB_RUNTIME_PASSWORD`. Store the distinct demo
login password in its own protected file. Retain the same credentials on
subsequent releases that use this volume.

```sh
demo() {
  docker compose -p clearsight-rust-demo --env-file "$demo_env" \
    -f deploy/compose.staging.yaml -f deploy/compose.public.yaml "$@"
}
demo config --quiet
demo up -d --wait mysql
demo run --rm -T --no-deps migrate </dev/null
demo run --rm -T --no-deps backend seed-demo < "$demo_password_file"
demo up -d --wait backend
curl -fsS -o /dev/null http://127.0.0.1:14444/health/ready
```

Before the initial cutover, verify the Go PostgreSQL archive and artifact
backup. Save the current ClearSight virtual host and install
`nginx-public.conf` in its place. Test the host's Nginx configuration before
reloading it. Verify the public login redirect, API health, authentication
and durable workspace changes after reload.

The existing Go release and archive remain available for recovery. The
legacy Go deploy workflow requires `CLEARSIGHT_LEGACY_GO_AUTODEPLOY=true` to
run. Keep that variable unset while Rust serves the public domain. Restore
the saved ClearSight virtual host only as part of an explicit Go recovery
that also starts and verifies the Go services.

The public deployment is an authenticated demo. The role views and workflows
listed as previews in the implementation tracker are for synthetic data.

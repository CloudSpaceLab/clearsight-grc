# Phase 5 backend foundation and MySQL

The local stack uses MySQL 8.4.13 LTS and Axum with a MySQL-only SeaORM pool. The Mac connects to MySQL at 127.0.0.1:3307. The containerized backend connects to mysql:3306 over Compose DNS and publishes HTTP only on 127.0.0.1:8080. The development server uses the preserved frontend's explicit public allowlist. [Compose configuration](../../compose.yaml) · [Framework decision](../architecture/PHASE_3_MYSQL_COMPATIBILITY.md)

## Start and inspect

Run from the project root with Docker Desktop running.

```sh
python3 scripts/init_dev_env.py
docker compose config -q
docker compose up -d mysql
docker compose ps
docker compose logs -f mysql
```

Exit the log follow with Ctrl-C. Continue with the backend, where the first build needs registry access.

```sh
docker compose up -d --wait --wait-timeout 600 mysql backend
curl -fsS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/health/live
curl -fsS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/health/ready
curl -fsS http://127.0.0.1:8080/api/v1
curl -fsS http://127.0.0.1:8080/api/v1/openapi.yaml
```

Both health probes return 204 when healthy. Readiness returns 503 when the real MySQL query fails its deadline. Startup checks the server version and distribution, selected schema and effective account. HTTP API requests use typed success bodies, RFC 9457-style errors, server-generated request IDs and JSON logs containing method, status and latency. Neither client input nor raw driver errors are included in those logs. The running foundation contract describes the available endpoints. The Phase 4 OpenAPI design covers proposed business endpoints. [Running contract](../../backend/openapi.foundation.yaml) · [Design contract](../api/openapi.yaml)

For native Rust development, start MySQL and source the private environment inside a subshell. From the root run `(set -a; . ./.env; set +a; cd backend; cargo run)` with the pinned Rust toolchain installed.

## Migrate, seed and verify persistence

```sh
docker compose run --rm backend cargo run -- migrate
docker compose run --rm backend cargo run -- seed
sh scripts/verify_dev_persistence.sh
```

Run migrations from one process at a time. The forward-only development command installs one SeaORM migration and its migration ledger. The seeder inserts a synthetic probe idempotently. The persistence script reads the saved probe through MySQL, restarts both local services, waits for readiness and reads the saved value again. The development volume survives a regular Compose shutdown. Credential changes on a populated volume require rotating the server account and updating the private environment together.

The migration creates a Phase 5 infrastructure table only. Phase 3's live proof and approval O16 gate application of the Phase 4 M01–M13 schema. Use the isolated proof for the compatibility gate, and keep production schema privileges separate from runtime privileges. Migration rollback is callable only with the test configuration and the exact Compose test host, schema and account. Startup performs no automatic migration. The maintenance CLI has no reset, fresh or refresh command. [Phase 3 proof](../../proofs/phase3-mysql/README.md) · [Approval register](../architecture/APPROVAL_REGISTER.md) · [Migration plan](../architecture/DATABASE_DESIGN_AND_MIGRATIONS.md)

## Run formatting, lint and tests

```sh
docker compose run --rm --no-deps backend cargo fmt --check
docker compose run --rm --no-deps backend cargo clippy --all-targets -- -D warnings
docker compose run --rm --no-deps backend cargo test
python3 scripts/init_dev_env.py --test
docker compose --env-file .env --env-file .env.test --profile test run --rm backend-test
docker compose --env-file .env --env-file .env.test --profile test stop mysql-test
```

The isolated integration test checks real readiness, forward migration, idempotent seeding, route allowlisting and test-only rollback. Its MySQL service has a distinct schema, non-root account, credentials and internal network without a published port. Its temporary data is discarded when MySQL stops. Generate the Cargo lockfile on the first successful compile and use locked builds thereafter. Both environment files are private, ignored and independently generated. Use quiet configuration validation to avoid printing resolved credentials.

## Production frontend boundary

Use the same-origin Nginx template behind TLS ingress. Mount only the reviewed production frontend artifact at /srv/clearsight/public, with a separate read-only release mount and an internal DNS service named backend. HTML and browser asset paths are limited by the proxy. Environment files, repository source directories, reference screenshots, design docs and private assets must stay outside the release mount. Serve only compiled-for-browser JavaScript, CSS and approved static media. Keep upload and evidence storage outside that root. The current preserved prototype includes client-side fixtures and demo workflows, so its local browser allowlist is for development. Production publication depends on the approved release artifact and deployment decisions. [Production proxy template](../../deploy/nginx-production.conf) · [Operations and data lifecycle](../architecture/OPERATIONS_AND_DATA_LIFECYCLE.md)

## Verification status

Development and test Compose configurations validate. Both OpenAPI documents parse. The local allowlist contains 162 frontend files, and the frontend copy matches the original byte for byte. The workspace has no reachable Docker daemon and no host Cargo. MySQL startup, migrations, seeding, persistence, Rust formatting/lint/tests and live HTTP checks remain pending. The nginx binary was unable to run its configuration check because the managed environment denied a system call.

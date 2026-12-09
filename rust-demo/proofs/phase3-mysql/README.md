# MySQL compatibility proof

This standalone crate uses synthetic rows in a dedicated MySQL 8 schema. The executable runs all checks once and exits. The Axum health route is exercised through the router, so the proof needs no application HTTP listener. The only database in the Compose profile is Oracle MySQL 8.4.13. Its ports stay inside the Compose network. The provided password is for this disposable test database.

## Run with Docker Compose

From this directory, run the fallback verification and the separate Loco connection experiment.

```sh
docker compose config -q
docker compose run --rm probe
docker compose run --rm probe cargo run --features loco-probe -- --loco
docker compose run --rm probe cargo tree -e features -i sqlx-mysql
docker compose run --rm probe cargo tree --features loco-probe -e features -i sqlx-mysql
```

The first run requires access to the images and Cargo registry. The default probe command runs the build, executable, and four database-backed integration tests in order. The optional second command explicitly enables Loco's with-db and auth_session features and supplies SQLx/SeaORM MySQL support from the application. It calls Loco's connection helper and then runs the same application-owned proof on the resulting pool. This isolates the connection experiment from the fallback result. It does not exercise Loco's generated user flows, session middleware, or queue adapters.

Capture Cargo's generated lockfile and resolved feature trees after the first successful run. Direct dependencies and toolchain/image versions are pinned. Transitive dependency resolution remains pending. To stop the test project while keeping its disposable database and caches, use docker compose down.

## Use an existing isolated MySQL 8 test server

Provide an empty clearsight_phase3_poc schema owned by the dedicated clearsight_probe account. Set CLEAR_SIGHT_PHASE3_DATABASE_URL securely to the MySQL URL for that schema with that account. The program verifies the negotiated backend, server version/distribution, current schema and current user before attempting migration. It rejects missing configuration and has no automatic database substitution or test skipping.

```sh
cargo build --all-targets
cargo run
cargo test -- --nocapture
cargo run --features loco-probe -- --loco
```

The checked migration runs twice to test repeatability. The executable and automated cases verify generated primary keys, CRUD, independent committed and rolled-back transactions, locking and completion of an outbox row, Argon2id credential lookup, hashed opaque session/expiry/revocation, a hashed password-reset token with concurrent single consumption, and Axum state backed by the pool. They use synthetic identities and clean up their own records on success. The Compose database volume retains the schema between runs. The proof is scoped to persistence and framework compatibility. Production cookies, CSRF, login rate limits, identity provisioning, mail delivery and worker leasing/retry policy are project design and implementation work.

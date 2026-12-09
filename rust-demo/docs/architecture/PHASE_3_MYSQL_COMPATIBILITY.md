# Phase 3 · Rust framework and MySQL compatibility

**Framework decision** Select Axum with SeaORM as the approved fallback, subject to passing the executable MySQL gate. Loco.rs 1.4.0 lacks first-class MySQL support for the generator, database lifecycle tooling, durable database sessions and SQL job queues. Its connection path can delegate to a MySQL-enabled SeaORM build. Adopting that path would still leave ClearSight maintaining replacements for several framework-provided services. [Loco 1.4.0 manifest](https://docs.rs/crate/loco-rs/latest/source/Cargo.toml.orig) · [Database module source](https://docs.rs/loco-rs/latest/src/loco_rs/db/mod.rs.html)

**Execution status** Blocked before Rust compilation or a MySQL 8 server session. The Compose configuration passed validation. All runtime proof results are pending. Business feature implementation stays behind this gate.

## Release and source inspection

Reviewed on 7 December 2026. The published crate and CLI are both 1.4.0. The release changelog dates 1.4.0 to 30 November 2026. The released Cargo manifest declares Rust 1.94 as the minimum and uses SeaORM 2.0 and SQLx 0.9. Dependency versions below are pinned inputs for the proof. [Runtime crate and changelog](https://docs.rs/crate/loco-rs/latest/source/CHANGELOG.md) · [Generator crate](https://docs.rs/crate/loco/latest) · [Released Cargo manifest](https://docs.rs/crate/loco-rs/latest/source/Cargo.toml.orig)

| Surface | Verified by official source or documentation | Consequence for ClearSight |
| --- | --- | --- |
| Cargo feature flags and connector | Default Loco drivers are db-postgres and db-sqlite. with-db exposes SeaORM/SQLx without a MySQL driver feature. The reviewed connection helper delegates to SeaORM and has a MySQL branch for startup SQL. The proof supplies both MySQL driver features at application level and leaves Loco defaults off. | A real connection can be attempted without the other drivers. A positive connection would establish the connector path only. [Release manifest](https://docs.rs/crate/loco-rs/latest/source/Cargo.toml.orig) · [Connection helper source](https://github.com/loco-rs/loco/blob/master/src/db/connect.rs) · [SeaORM drivers](https://www.sea-ql.org/SeaORM/docs/install-and-config/database-and-async-runtime/) |
| Generated application and configuration | The generator accepts sqlite, postgres or none. Generated database URLs, framework driver flags and SeaORM drivers follow the first two choices. The none choice drops the database and auth scaffolding. Adaptive code generation can also emit typed React hooks when a frontend directory is present. | There is no supported MySQL starter to retain and the repo must keep its vanilla JS frontend. [Loco generator CLI](https://loco.rs/docs/reference/cli/#15-option-enums-clap-values--menu-labels) · [Upstream starter template](https://github.com/loco-rs/loco/blob/master/loco-new/base_template/Cargo.toml.t) |
| Generated migration and auth model | The upstream users migration template uses Loco schema helpers, an auto-increment key, UUID public identity, unique email/API key and timezone-aware credential lifecycle timestamps. The generated auth guide starts with a supported DB and JWT-based controller configuration. The released generator documents PostgreSQL-only enum features. Reviewed the upstream starter inputs and official generator settings. A local 1.4.0 scaffold build remains pending. | Review timestamp semantics, foreign-key dialects, identity fields and auth lifecycle assumptions before reusing any generated migration. Write native MySQL SeaORM migrations for the fallback. [Users migration template](https://github.com/loco-rs/loco/blob/master/loco-new/base_template/migration/src/m20220101_000001_users.rs) · [Auth tutorial](https://loco.rs/docs/tutorials/saas-with-auth/) · [Generator reference](https://loco.rs/docs/reference/generators/) |
| Migrations, seed, and schema helpers | SeaORM provides MySQL driver and migration APIs. Loco documents support for schema discovery, seeding and sequence handling on PostgreSQL/SQLite. The connection source has PostgreSQL-only database creation and the schema module contains backend-specific branches. Some helpers support MySQL explicitly. | Run versioned SeaORM migrations and explicit seeds. Evaluate helper paths individually. MySQL DDL can implicitly commit, so the proof checks DML rollback separately. [Database module](https://docs.rs/loco-rs/latest/src/loco_rs/db/mod.rs.html) · [Loco schema source](https://docs.rs/loco-rs/latest/src/loco_rs/schema.rs.html) · [SeaORM migration API](https://docs.rs/sea-orm-migration/latest/sea_orm_migration/migrator/trait.MigratorTrait.html) · [MySQL implicit commit](https://dev.mysql.com/doc/refman/8.4/en/implicit-commit.html) |
| Password hashing and session storage | Loco offers Argon2 password utilities and optional signed/encrypted session cookies. Cookie sessions are stateless. The database store and remember-token tables are documented for PostgreSQL and SQLite. A Redis-backed option exists, with an extra feature and service. | Use Argon2id and revocable server-side opaque sessions backed by MySQL in the fallback. The signed-cookie mode alone does not satisfy server-side revocation. [Feature flags](https://loco.rs/docs/reference/feature-flags/) · [Session store behavior](https://loco.rs/docs/how-to/oauth-sign-in/#server-side-sessions-and-remember-me) |
| Test database lifecycle | The supported generator shares either a PostgreSQL/SQLite test DB with truncate hooks, or creates an isolated DB for those schemes. The test helper passes other schemes through without provisioning isolation. | The proof requires a dedicated MySQL schema and unprivileged-to-other-schemas account, with no fixture data copied from any other system. [Loco model test guide](https://loco.rs/docs/how-to/model-tests/) |
| Background work and cache | Loco's persistent worker providers are PostgreSQL, SQLite or Redis. In-process jobs do not persist. Database cache is also documented for PostgreSQL/SQLite. | Begin with application-owned transactional outbox semantics where discovery requires durable delivery. Confirm ownership, leases, retry and idempotency in later design. Add Redis only with a demonstrated need. [Queue backends](https://loco.rs/docs/how-to/choose-queue-backend/) · [Configuration](https://loco.rs/docs/reference/configuration/) · [MySQL locking reads](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking-reads.html) |

## Proof versions

| Layer | Pinned input |
| --- | --- |
| Toolchain | Rust 1.100.1, edition 2024, crate minimum 1.94. [Rust release](https://blog.rust-lang.org/2026/11/27/Rust-1.100.1/) |
| Framework | Axum 0.8.9 and Tower 0.5.3. Loco.rs 1.4.0 is optional and confined to the connection experiment. [Axum](https://docs.rs/crate/axum/latest) · [Tower](https://docs.rs/crate/tower/0.5.3) |
| Database | Oracle MySQL Community Server 8.4.13 in the isolated proof Compose project. [Official image](https://hub.docker.com/_/mysql) |
| ORM and migrations | SeaORM and sea-orm-migration 2.0.4 with only sqlx-mysql and Tokio rustls for database access. SQLx 0.9.1 with mysql. [SeaORM](https://docs.rs/crate/sea-orm/latest/source/CHANGELOG.md) · [Migration crate](https://docs.rs/crate/sea-orm-migration/latest) · [SQLx](https://docs.rs/crate/sqlx/latest) |
| Runtime and credentials | Tokio 1.54.1, Argon2 0.5.3 with Argon2id, SHA-256 via sha2 0.10.9, and OS randomness via rand_core 0.6.4. [Tokio release history](https://docs.rs/crate/tokio/latest/source/CHANGELOG.md) · [Argon2](https://docs.rs/crate/argon2/0.5.3/features) |

See the [proof manifest](../../proofs/phase3-mysql/Cargo.toml) for every direct dependency and flag. No Cargo.lock or resolved feature tree was produced because Cargo could not run. Capture both on the first successful validation.

## Executable acceptance matrix

| Requested check | Proof assertion | This environment |
| --- | --- | --- |
| 1. Rust compilation | cargo build --all-targets for the fallback, and build/run with the optional Loco feature. | Blocked |
| 2. MySQL connection | Negotiate MySQL driver, check server version/distribution and verify dedicated schema/account before DDL. | Blocked |
| 3. Database migration | Apply versioned migration, apply again and confirm no pending migration. | Not run |
| 4. Record creation | Insert an ORM ActiveModel and obtain a MySQL-generated primary key. | Not run |
| 5. Record retrieval | Read by key and compare full model. | Not run |
| 6. Record update | Persist a changed value and fetch it again. | Not run |
| 7. Record deletion | Require one affected row and an absent follow-up lookup. | Not run |
| 8. Commit and rollback | Commit paired writes, roll back paired writes, then verify results via a separate pool query. Two live transactions try to claim the same outbox row. | Not run |
| 9. Auth database operations | Verify Argon2id credential, session expiry and revocation, expired reset rejection, one successful concurrent token consumption, password replacement and session invalidation. | Not run |
| 10. MySQL integration tests | Four Cargo integration cases cover the migrated schema, CRUD, outbox, authentication persistence and Axum health reading MySQL. Missing database configuration fails the suite. | Not run |

## Environment evidence and release gate

- docker compose config -q passed. Docker Compose 5.1.3 was available, but both Docker contexts resolved to a missing daemon socket. The attempt to run the container stopped before pulling MySQL or compiling Rust.
- cargo and rustc were absent. The Rust distribution hostname could not resolve from the workspace. The installed MySQL 8.4 package is client-only. The other local MySQL client reported 9.6.0, which is outside the proof target. Connections to a local MySQL UNIX socket and loopback TCP were denied by the managed environment.
- Close the technical gate by running the [isolated proof](../../proofs/phase3-mysql/README.md) on a permitted Docker host or with a Rust toolchain and a dedicated MySQL 8 server. Save compiler, executable, integration-test and feature-tree results. Record the MySQL server version returned by the proof itself.

## Architectural direction

Keep the existing static frontend and same-origin REST boundary. In the fallback, Axum routes and middleware handle HTTP and session extraction, service functions own validation/authorization and transaction boundaries, and SeaORM manages entities and schema changes. Use a separately privileged migration process and schema-scoped application accounts in later infrastructure. Store session and reset token digests in MySQL with expiry and revocation. Add CSRF and secure cookie handling at the HTTP boundary after provisioning decisions are confirmed. Use the transactional outbox for domain events that require durable handoff, with a worker policy defined from actual delivery requirements.

These choices establish an implementation direction. The proof introduces no business tables, account endpoints or frontend changes. The separate Phase 2 native visual baseline remains blocked. [Implementation tracker](../IMPLEMENTATION_TRACKER.md)

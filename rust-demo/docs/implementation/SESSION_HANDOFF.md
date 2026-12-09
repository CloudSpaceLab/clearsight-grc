# ClearSight session handoff

**Status after the 2026-12-08 live-application session.** The application runs.
Signing in with the seeded credential lands on the real ClearSight interface, and
every screen reads its records from MySQL. The browser's `localStorage` business
storage is cleared on boot and never read again.

What changed in this session, and what it was verified against, is below. The
release gate has **not** moved: business rules are still enforced in client
JavaScript, so per-module normalization remains required before production.

Start with [AGENTS.md](../../AGENTS.md), the [implementation tracker](../IMPLEMENTATION_TRACKER.md), this page, and the [compatibility proof](../../proofs/phase3-mysql/README.md). For feature work after the gate, use the [traceability matrix](../discovery/REQUIREMENTS_TRACEABILITY.md), the relevant module spec, and the [API interaction map](../api/INTERACTION_MAP.md).

## Investor demo rehearsal

On 2026-12-08, Chrome confirmed MySQL readiness (HTTP 204), and both the
session and workspace-state reads returned HTTP 200. The seeded demo user
could sign out, open a private Documents link, sign in, and return to Documents.
All 12 visible sidebar destinations rendered with server-loaded data. Risk &
losses showed six register entries under All branches. Selecting Enugu saved
revision 12 and showed the existing role guard's access-denied view even after
refresh. Restoring All branches saved revision 13, which loaded after refresh.
Chrome was left signed in on My workspace.

Current automated results were 470 model/workflow checks, 126 route/action
checks, and 10 API-client tests passing. Comparison with the original found
317 identical inherited files and 80 HTML files with only the bootstrap
script path changed. The other two inherited files were build and test
metadata. Shell Docker and loopback access were restricted, Cargo was
unavailable on the host, Playwright Chromium failed at startup, and reference
screenshots were missing. Full workflow and pixel acceptance remain open.
Earlier Docker and MySQL results below describe the prior live-application session.

Use the seeded account from [RUNNING.md](../../RUNNING.md) for a
presenter-led walkthrough with All branches selected. If branch-level risk
reporting is on the agenda, confirm the intended presenter role and rehearse
that scope before the meeting. Use an isolated test workspace for remaining
mutating workflows and capture the original screenshot baselines.

## Bank framework and assessment rehearsal

In the live synthetic Meridian Bank workspace, the seeded administrator
assigned **Demo assessment author** to Amina Bello (`demo@clearsight.test`).
The role adds organization-wide Programs & requirements **View**, **Create /
edit**, and **Submit**. The server saved the assignment at revision 44.
After refresh, My access confirmed all three permissions when acting as
Amina. Programs approval remained unavailable. These are demo application
grants stored in the workspace document. Production authorization is still
an open implementation item.

An isolated run of the application workflow code adopted the **Banking
assurance baseline** (ClearSight demo seed edition 1.0) for Meridian Bank's
Ikeja Payments unit. Publication pinned eight requirements and fifteen
questions, starting with no compliance conclusions. Amina published a human
form, assigned and submitted a response, and was blocked from reviewing her
own submission. The named reviewer, Ifeoma Nwosu, accepted it. The live
workspace's unrelated **Third-party assurance · 2026** adoption draft was
left in place. The isolated simulation did not write the new banking program
or assessment to the live workspace.

## Completed work and file map

| Work completed | Added or changed areas |
| --- | --- |
| Discovery, architecture and contracts | `docs/discovery/`, `docs/modules/`, `docs/architecture/`, `docs/api/`. Covers 83 feature IDs, 79 registered views, 26 functional specs plus the User Management handoff, 235 designed operations and 130 design tables. |
| Preserved frontend and test tooling | `frontend/`, `reference/playwright/`, `reference/screenshots/manifest.json`. All 398 inherited release files match their original hashes. The standalone and existing HTML files still use browser fixtures. |
| MySQL proof and development foundation | `proofs/phase3-mysql/`, `backend/src/`, `backend/tests/mysql_readiness.rs`, `backend/openapi.foundation.yaml`, `backend/build.rs`, `backend/public-demo-files.txt`, `compose.yaml`, `.env.example`, `.gitignore`, `scripts/init_dev_env.py`, `scripts/verify_dev_persistence.sh`. Separate development and disposable test databases, private credentials, pool, readiness, synthetic migration and seeder are present in code. |
| Account preview and client | `reference/auth-preview/`, `frontend/assets/api-*.mjs`, `scripts/generate_frontend_api.rb`, `reference/api/`. Six account previews, shared transport and 26 generated service modules. Existing screens and the backend auth lifecycle remain unwired. |
| User Management scope and readiness reviews | `docs/modules/user-management.md`, `docs/audit/`, and the [Phase 10 reports](PRODUCTION_READINESS.md). Phase 9 fixed a client CSRF/session expiry race and guarded visual baselines from overwrite. Phase 10 amended `deploy/nginx-production.conf`, `backend/build.rs`, `backend/src/main.rs`, `backend/Cargo.toml` and `compose.yaml` for proxy hardening, static path checks and graceful shutdown. Runtime confirmation remains open. |

This is a file inventory by work area. The workspace has no Git metadata for a commit-by-commit diff. The private `.env` and `.env.test` are generated and ignored. Keep `../clearsight-v2.15/` read-only.

## Registered API routes and migrations

| Scope | Implemented in source | Verification |
| --- | --- | --- |
| Foundation HTTP | `GET /health/live` returns 204. `GET /health/ready` uses a bounded MySQL `SELECT 1` and returns 204 or 503. `GET /api/v1` and its trailing-slash alias return API metadata. `GET /api/v1/openapi.yaml` serves the foundation contract. Unknown API paths use the structured 404 fallback. | Backend rebuilt in Docker. Chrome verified the API metadata and HTTP 204 readiness. [Routes](../../backend/src/lib.rs) · [API](../../backend/src/api.rs) |
| App development migration | `m20261208_000001_create_foundation_probe` creates `foundation_probe`. Explicit `migrate` followed by `seed` inserts an idempotent synthetic row. Rollback is restricted to the isolated test configuration. | Implemented in source. Execution and restart persistence unverified. [Local setup](PHASE_5_LOCAL_BACKEND.md) |
| Standalone compatibility proof | `m20261207_000001_create_phase3_probe_tables` provisions test CRUD, credential, session, reset and outbox tables in the separate proof schema. Its `GET /health/db` is exercised through the proof router only. | User reported a successful isolated proof. Its full output was not captured here. [Proof](../../proofs/phase3-mysql/README.md) |
| Business and identity | M01–M13 and the 235 API operations are design artifacts. Phase 7 generated JavaScript wrappers for the contract. | No registered app handlers and no applied business migrations. [MySQL design](../architecture/DATABASE_DESIGN_AND_MIGRATIONS.md) · [OpenAPI](../api/openapi.yaml) |

## This session's work

| Area | Change |
| --- | --- |
| Serving the real application | `backend/src/frontend.rs` served a three-file allowlist, so `/` returned a stub and `dashboard.html` returned 404. It now serves every file in `backend/public-demo-files.txt` and redirects unauthenticated page requests to `/login`. Assets stay public so the sign-in page renders. |
| MySQL-backed records | New `workspace_states` table (`m20261208_000003`), `GET`/`PUT /api/v1/workspace/state` in `backend/src/workspace.rs`, and `frontend/assets/live-bootstrap.js`, which boots the preserved application from the server document and persists edits back. Design and its cost: [Workspace state](../architecture/WORKSPACE_STATE.md). |
| Identity matching the records | `backend/src/demo_seed.rs` now derives `organizations.name` and `accounts.display_name` **from** the workspace document, because records reference people by display name. Seeding them independently orphans every reference and the inbox refuses to build. |
| Persistence timing defects | Two real bugs found by a user report that marks-as-read were lost. Writes were debounced 350 ms, so leaving the page inside that window lost the change; and the `pagehide` backstop used `fetch(keepalive)`, capped at 64 KiB by the Fetch standard, against a 214 KB document, so it had never worked. Writes now go on the leading edge and the backstop is size-aware. The footer shows the save state and revision. |
| Deep links through sign-in | Hash routing (`#/inbox`) is unchanged original behaviour, but the new sign-in gate dropped the intended route. `workspace-live.mjs` now returns to it after sign-in and `live-bootstrap.js` carries it into `/login` on expiry, with strict validation so sign-in cannot become an open redirect. |
| Sign-out | The preserved application had none. `live-bootstrap.js` mounts one into the sidebar footer beside "My access" and "Settings", using the same `nav-link` class, so it matches those entries at every breakpoint and no preserved file changed. |
| Generator kept in step | `frontend/build.py` emits `live-bootstrap` for served pages and the original `bootstrap` for the standalone offline demo, which stays byte-identical to the original. |
| Contract | `backend/openapi.foundation.yaml` now documents the auth and workspace-state operations it actually serves. |
| Organization and locations moved to tables | `organizations.name` and the 19-node branch/department/unit tree were rendered from JavaScript literals (`app.js:71`, `role-experience.js:192`, `experience.js:6`) and never stored. They are now seeded into the `organizations` and `locations` tables, served by `GET /api/v1/me/live-workspace`, and applied before the first render. Records reference locations by business code, so `locations.code` carries that identifier. [Data provenance](../architecture/DATA_PROVENANCE.md) |

## Verification actually performed

- **Backend unit tests** 8 passed (`cargo test --lib`).
- **MySQL-backed integration tests** 2 passed against the isolated Compose
  `mysql-test` service: migration/seed/readiness/rollback, and the workspace
  state lifecycle covering cross-tenant isolation, CSRF rejection (foreign proof
  and foreign origin), optimistic-concurrency conflict, non-object rejection,
  session revocation and persistence across a reconnect.
- **Preserved source suites** 470 model/workflow checks and 126 route/action
  checks passed (`python3 tests/run_release_checks.py`).
- **Browser, against the read-only original served side by side** 80 pages
  compared: 79 structurally identical; `branch-kri-return.html` differed only
  because the live workspace had genuine session continuity, and matched exactly
  when both started from the same seed. 0 blank pages, 0 console errors, 0 page
  errors on either side.
- **Persistence through the real interface** One click archived a notification.
  MySQL went from version 3 to 4 and stored
  `receipts.USR-01.archivedAt`, scoped to the acting user only. A **fresh browser
  profile** then signed in and saw 16 inbox rows instead of 17, with no
  `localStorage` involved.
- **Durability** The document survived `docker compose restart` of both services
  and a full `docker compose down` and back up.
- **Idempotency** Six consecutive fresh sign-ins left the stored document at a
  constant version and byte size, so the init chain converges and does not grow
  the record.
- **Rate limiting** A seventh rapid sign-in returned `429 rate_limited`, as
  designed.

## Remaining blockers

- **Business rules are client-side.** The server stores the document without
  interpreting it. Not acceptable for production multi-tenant use; per-module
  normalization is what removes it.
- **In-application authorization is the preserved client-side lens.** The
  "working identity" selector and role guards are demonstration behaviour; the
  server does not enforce them.
- **Whole-document writes.** Two concurrent editors get conflict-and-reload
  rather than a merge.
- **Visual baseline** The screenshot manifest still has no captured reference
  PNGs; structural comparison against the original was used instead.
- **Not re-run this session** RustSec audit, npm audit, nginx validation, backup
  and restore drills.

## Decisions and next task

Retain HTML/CSS/Vanilla JS and same-origin REST. Axum with SeaORM is the selected fallback subject to the live MySQL 8.4 proof. Loco's generated MySQL lifecycle, sessions and durable jobs were insufficient. Development uses pinned MySQL 8.4.13, loopback 3307 on the Mac, and `mysql:3306` from the backend container. The proposed auth model is revocable opaque MySQL sessions, server-derived membership and scope, and CSRF on state changes. Public registration and production role grants require explicit policy approval.

O01–O03 govern provisioning, identity provider, tenant boundaries and administrator/reviewer policy. O06/O09/O13 govern hosted exchange, file custody and notification delivery. O14 covers legacy/demo imports. O16 covers MySQL proof, deployment and recovery. O17 covers native browser evidence. Domain decisions O04–O15 remain in the [approval register](../architecture/APPROVAL_REGISTER.md).

**Next recommended task** Record the isolated proof output and resolved driver feature tree, then implement M01/M02 and the agreed development login slice after the relevant identity and access decisions. Use a session with Docker and loopback access for the migration, seed and authenticated end-to-end tests. Shell curl remains blocked in this managed session even though Chrome received HTTP 204 from the running backend. Capture the original visual baseline independently in a permitted Playwright environment. [Ordered implementation plan](IMPLEMENTATION_PLAN.md)

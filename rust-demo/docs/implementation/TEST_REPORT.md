# Phase 10 test report

The review exercised the supported source tests, then attempted the backend and native browser gates. A blocked command did not execute its target checks. The current security and deployment edits have static evidence and still require runtime validation.

| Check | Result | Evidence |
| --- | --- | --- |
| Preserved frontend integrity | Passed | Original and working copies match all 398 release hashes. |
| Current frontend release suite | Passed | 470 model/workflow and 126 route/action checks in a disposable copy. Build checked 80 HTML entries and 6,400 linked assets. |
| Phase 7 client suite | Passed | 10 Node tests for response handling, session/proof ordering, CSRF context, denied responses, validation, timeout, cancellation, uploads, downloads and duplicate guards using deterministic Fetch responses. |
| Playwright preflight and service generation | Passed | 22 source fixture setups, three pixel-comparator cases using synthetic images and three capture guard checks. Generated clients match 235 operations across 26 modules. No browser pixel result is implied. |
| Compose and file verification | Passed | Development, isolated testing and MySQL proof Compose configurations resolve. Checked host loopback bindings, distinct test database routes, no root password in backend services, 0600 dotenv permissions, and canonical locations for 194 public files. Deployment and recovery shell snippets passed syntax checks. |
| `cargo fmt --check`, `cargo clippy`, `cargo test` | Blocked | Host Cargo is unavailable. The Docker Cargo runner could not reach the daemon. Compilation and lint status of the new shutdown and static-path code are unverified. |
| RustSec audit | Blocked | Cargo is unavailable and there are no Cargo.lock files for the application or compatibility probe. Targeted advisory checks are recorded in the security review. |
| npm dependency audit | Blocked | The npm registry hostname failed DNS resolution. The lockfile and selected public advisory ranges were reviewed. |
| MySQL integration, restart persistence and live Rust HTTP | Blocked | Docker daemon socket is absent. Docker Desktop startup timed out following a managed permission failure. Phase 3 proof, isolated integration-test container and persistence script did not open MySQL. The client smoke returned a network error. |
| Browser E2E and auth preview automation | Blocked | Chromium launch stopped at macOS Mach bootstrap, permission denied (1100). |
| Reference visual comparison | Blocked | Zero accepted reference PNGs. Comparison exited before evaluating pixels. Existing manifest and original images were preserved. |
| Nginx runtime and shutdown | Blocked | Native Nginx rejected a required sysctl system call even during a dry configuration check. The backend never started. Proxy guard, response headers, redacted access log, TLS and active shutdown require staging tests. |
| Backup and recovery drill | Untested | Shell snippets parse. No dump, restore, object recovery or point-in-time replay ran. |

## Docker Desktop rerun

The Docker Desktop socket was present on the rerun. Both Docker contexts returned permission denied, and a direct Unix-socket connection from the managed session returned EPERM. Compose could not start the services or execute either MySQL test run. The live API smoke test could not reach the service. The 596 frontend source checks, 10 mocked API client checks and source/browser preflight passed again. Capture, native behavior and the login preview runner still failed at Chromium startup. Visual comparison had no captured baseline. The Rust route inventory still contains zero authentication routes, so there is no live login flow or test account to validate.

## Backend startup repair

Docker Desktop logs showed two Rust `E0195` errors. The application migration used an explicit placeholder lifetime on `SchemaManager`, whereas the SeaORM trait and the verified reference proof use the elided spelling. The corrected backend compiled on restart and reported that it was listening. Docker Inspect reported healthy with a failing streak of zero. Chrome returned the API metadata, recorded HTTP 204 for the published `/health/ready` endpoint, and rendered My workspace. The ready handler runs a real MySQL query.

The requested host-shell curl was attempted after startup and returned HTTP code `000` because the managed shell cannot reach loopback. Chrome's network record is the successful HTTP evidence. Both Cargo lockfiles are now present. Cargo tests and dependency audit, automated Chromium tests, application migration execution and live auth/business flows were not verified. The connected application still serves the demo frontend. [Migration fix](../../backend/src/migration.rs)

After the runtime prerequisites are available, run the following with the pinned toolchains and vetted lockfiles, from the indicated directories.

```sh
(cd backend && cargo fmt --check && cargo clippy --locked --all-targets -- -D warnings && cargo test --locked && cargo audit --file Cargo.lock)
(cd proofs/phase3-mysql && cargo audit --file Cargo.lock)
npm audit --prefix reference --audit-level=high
docker compose -f proofs/phase3-mysql/compose.yaml run --rm probe
docker compose --env-file .env --env-file .env.test --profile test run --rm backend-test
node reference/api/live.mjs
node reference/playwright/run.cjs behavior
node reference/playwright/run.cjs compare
```

Capture an original baseline once before the first compare. Exercise a staged instance under TLS after review of the release artifact. Confirm the demo root is refused, health returns the expected status, security headers are delivered, logs exclude request URLs and sensitive input, and shutdown drains an in-flight operation. Repeat the restore rehearsal separately.

[Prior functionality audit](../audit/PHASE_9_FUNCTIONALITY_AUDIT.md) · [Local backend setup](PHASE_5_LOCAL_BACKEND.md) · [Security review](SECURITY_REVIEW.md) · [Backup and recovery](BACKUP_AND_RECOVERY.md)

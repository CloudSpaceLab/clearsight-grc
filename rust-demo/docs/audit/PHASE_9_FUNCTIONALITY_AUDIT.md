# Phase 9 comprehensive functionality audit

**The application failed release acceptance.** The workspace contains the preserved ClearSight demo, an Axum/SeaORM foundation and generated client services. The current Rust router has no handlers for the 235 operations in the business and account OpenAPI contract. The runnable migration list contains one infrastructure probe migration. The 130-table application schema remains design SQL. Browser, MySQL and authorization acceptance remain open. [Implementation tracker](../IMPLEMENTATION_TRACKER.md) · [Design API](../api/openapi.yaml) · [Foundation API](../../backend/openapi.foundation.yaml)

## Scope and coverage

Reviewed AGENTS.md, all 12 discovery documents and their evidence inventories, 26 module specifications and the User Management handoff, the API operation and UI crosswalks, the schema and approval register, active tests, and both assembled frontend surfaces. Audited the Rust registered routes and migration list independently of the OpenAPI design and generated JavaScript wrappers.

The [coverage ledger](PHASE_9_COVERAGE.tsv) indexes 8,291 overlapping evidence rows. It includes 83 features, 79 registered hash routes, 81 HTML entries, 167 sampled rendered variants, 907 rendered control crosswalk rows, 295 registered action mappings, 3,648 extracted source controls, 101 shell controls, 243 visual and output occurrences, 323 parameter occurrences, 1,336 validation occurrences, 235 API operations, 27 specification rows and 766 screenshot cases. Counts describe evidence, and source occurrences can represent multiple render states or the same control. The separate recipient document and auth preview are distinct surfaces. The ledger indexes their source/design evidence where present.

**Passed** means a named check ran successfully within the stated boundary. **Failed** means inspection or execution contradicted the acceptance criterion. **Blocked** means an attempted check could not reach the behavior. **Untested** means an inventory item or condition has no independent executed acceptance result. The ledger records production and native acceptance while the report below also records passing source and client checks.

## Functionality results

| Required surface | Result | Evidence and remaining verification |
| --- | --- | --- |
| Every page and navigation link | Source **passed**, browser **blocked**, live data **failed** | All originals match their hashes. Current 126 route/action checks passed and cover registered route shells in a substituted DOM. These do not prove that every link lands correctly in a browser, that history/focus survive, or that a destination returns authorized data. All 81 entry files still load or embed demo data and none imports the Phase 7 API modules. |
| Buttons, forms, modals and dropdowns | Source suites **passed**, durable actions **failed**, individual native paths **untested** | Existing interaction tests exercise sampled commands, validation, decisions and draft recovery. Session-bound mutations have no Rust handlers. Exact native keyboard, modal focus, menu, disabled/error and loading-state behavior remain unverified for most combinations. |
| Search fields, filters, tables and pagination | Demo behavior sampled **passed**, production **failed** | Current filters and tables use scoped local state. The client can encode filters and opaque cursors and has deterministic tests. There is no authoritative search, paged table population, access-filtered total, stale cursor rejection, or export parity from MySQL to test. |
| Charts and dashboard metrics | Production **failed**, native **blocked** | Chart and metric definitions and drill-down targets are present as source. Figures derive from synthetic browser records. No database-backed population, date basis, calculation or chart state was verified. |
| Exports, uploads and downloads | Prototype/source coverage **passed** where tested, production **failed** | Exports and external recipient files are built in the browser. Document bytes use IndexedDB or memory. Blob, FormData and raw upload behavior are covered by mocked client checks. Server authorization, byte integrity, persistence, download headers and approval-gated release remain unverified. |
| Notifications and settings controls | Demo source checks **passed**, production **failed**, native **blocked** | Inbox read, acknowledge and source links operate on local events/receipts. Theme/density are legitimate local preferences. Delivery, durable preferences/receipts, operational switches, audit, and account settings have no live owners. |
| Authentication workflows | Production **failed**, browser automation **blocked** | Six design previews live outside the application allowlist. No session issuance, authenticated profile, logout, recovery/change, provision/invite, activation or verification endpoints are registered. Conditional routes still depend on approvals. |
| Authorization requirements | Production **failed** | OpenAPI policy annotations are indexed operation by operation. Demo actor/scope logic is fixture behavior. Backend session guards, object and organization authorization, reviewer separation and independent export permission could not be exercised. |
| Transactions, rollback and restart persistence | **Blocked** for the proof and foundation, **failed** for business implementation | Docker cannot reach the daemon and Cargo is unavailable. The proof commands and persistence script stopped before a database session. The application does not register business operations, so consistency after failed business requests cannot be demonstrated. |
| Desktop, tablet and mobile visual comparison | **Blocked** | All 766 cases were accounted for in the plan. Chromium failed before page load. The comparison command refused the uncaptured manifest. Zero PNGs were captured or replaced. |

## Mock data, local persistence and success messages

| Classification | Current evidence and disposition |
| --- | --- |
| Runtime demo records | `frontend/assets/seed.js` and its JSON companion provide the synthetic organization, roster, risks, controls, KPIs and related fields. Inline fixtures supplement forms, branch returns, loss registers, role policy, documents and workflow history. All 80 split HTML entries reference seed.js and the standalone embeds it. There is no integrated release directory in the workspace. [Fixture inventory](../discovery/MOCK_DATA_INVENTORY.md) |
| Browser state requiring migration | `app.js:8,45` hydrates and writes the entire application state through localStorage, with legacy key fallbacks. Business records, access rules, proposals, document references, inbox state and local audit flow through it. `document-store.js:7` persists bytes in IndexedDB with a memory fallback. `external-assessments.js:160,190` maintains scoped local recipient drafts. Offline draft retention and cleanup remain a policy decision. [Data inventory](../discovery/DATA_INVENTORY.md) |
| Simulated operations and success feedback | `forms.js` generates fixture-based check results. `governance.js` commits browser-local policy changes. `workflow-completion.js` reports state changes after writing local drafts. `documents.js` reports browser-local save or upload outcomes. `inbox.js` stores notifications and derives source actions locally. The messages can accurately describe demo behavior, but provide no Rust or MySQL confirmation. |
| Browser outputs and unimplemented integration | `app.js:172` and the report/external modules export Blob content locally. There are no direct fetch, XHR or beacon calls in the 43 original browser JavaScript files from the targeted scan. The new API client exists separately from those entry points. A lexical TODO/FIXME/HACK/TBD scan had no hits in the inspected application JS, MJS or Rust. Missing routes and simulated operations are confirmed by code and wiring, independent of placeholder markers. |
| Legitimate client state | Theme, density, viewport layout, focus, temporary selectors, unapplied filters, URL state, expansion and toast timers are presentation behavior. UI labels and schema vocabularies are ordinary constants. Reference fixtures and synthetic proof accounts are appropriate in an isolated preview or test. Published role, business or policy values require authoritative server ownership. |
| Production exposure boundary | The Rust demo allowlist is scoped to 194 named HTML and asset files. The separate production Nginx template expects a reviewed static artifact and blocks the standalone demo and seed.js. The current copied HTML still depends on seed.js, so it cannot be used as that approved production artifact. No production deployment or proxy runtime verification was available. |

## Negative cases

| Case | Verification result |
| --- | --- |
| Invalid input and field correction | **Passed** in current source suites and mocked client handling of 422 field issues. Rust validation unit tests **blocked**. Live business validation and persistence unchanged after a rejected write are **untested**. |
| Unauthorized and forbidden | **Passed** for mocked 401/403 routing, public 401 isolation and demo policy scenarios. Authenticated 401/403 behavior, cross-organization access, source concealment and roles against MySQL **failed** as an implemented requirement. |
| Expired sessions and CSRF | **Passed** for mocked session-notice deduplication, pre-auth proof handling and response ordering. Real cookie flags, session expiry, CSRF origin enforcement and token revocation are **untested**. |
| Network failures, timeouts and cancellation | **Passed** for deterministic client cases. The unavailable Rust smoke attempt returned `network_error`. Recovery through real business screens after a disconnected write is **untested**. |
| Duplicate submission | **Passed** for the client in-flight guard and original source interaction coverage. Server-side idempotency, concurrent requests, retries after lost acknowledgements and rollback remain **untested**. |
| Atomic failure and restart | **Blocked** before running MySQL. No claim about persisted state, migration results, rollback or consistency. |

## Executed checks and confirmed fixes

| Suite | Actual result |
| --- | --- |
| Original manifest and preserved frontend | **Passed** for 398 listed file hashes on both original and copy. The added MJS files are separate Phase 7 assets. |
| Current original regression runner | **Passed** all 470 model/workflow and 126 route/action checks in a disposable copy. Rebuild and 6,400 linked-asset references checked. |
| Superseded top-level Node route suites | **Passed** seven runners with 748 overlapping checks in a disposable copy. These totals are separate from current acceptance. |
| Historical Python automation and capture scripts | **Blocked** for nine runners because Python Playwright is absent. The current Node browser runner separately confirmed Chromium cannot start in this environment. |
| Archived JavaScript snapshots under tests/history | **Blocked** for all 15 when invoked in place on a scratch copy. They depend on a relative runtime harness absent from that archive directory. The supported replacements above ran successfully. |
| API client and test preflight | **Passed** 10 client tests, 22 prototype fixture setups, three pixel-comparator unit cases and three baseline overwrite guard checks. |
| API build and Compose | **Passed** generator drift check and development, isolated testing and MySQL proof Compose validation. **Blocked** live Rust smoke and both Rust test crates. Cargo formatting, linting and tests could not start. |
| Browser behavior and visual tests | **Blocked** Playwright behavior, auth preview automation and original capture by macOS Mach bootstrap permission denied (1100). **Blocked** comparison by zero accepted reference images. |

Two in-scope defects were corrected. The client now keeps a public pre-auth CSRF rejection from suppressing a separate authenticated 401. A regression test failed before the correction and passes after it. The capture command now refuses to overwrite a recorded baseline. Guard checks cover the empty blocked manifest, a complete baseline, and a manifest recording partial capture. The reference manifest and original release files were preserved. [Client fix](../../frontend/assets/api-client.mjs) · [Client test](../../reference/api/client.test.mjs) · [Baseline guard](../../reference/playwright/run.cjs)

## Acceptance still required

1. Run the isolated MySQL proof, Rust checks and foundation persistence verification in an environment with a reachable Docker daemon or approved native toolchain and MySQL 8.4.
2. Resolve the recorded identity, tenant and access decisions. Implement live authentication and applicable activation, recovery and delivery, with MySQL and browser tests.
3. Implement the authoritative module slices against the recorded contract and policies. Replace their fixture data and durable browser state, then exercise invalid, unauthorized, expired, interrupted and duplicate flows against real API state.
4. Capture the original in a permitted matching Playwright environment, then compare the working app. Review unexpected differences against their original reference PNGs. [Approval register](../architecture/APPROVAL_REGISTER.md) · [Baseline instructions](../../reference/README.md)

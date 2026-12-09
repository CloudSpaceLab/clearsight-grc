# User Management vertical slice

**Status** Scoped from the existing frontend, with implementation blocked by database and identity prerequisites.

The existing User Management experience is People & access review, Roles & permissions, role detail and change review, and the signed-in user's My access view. “Person” in this experience represents organizational access. The design has separate global accounts and organizational memberships. The example user array is illustrative. The existing application and API contract provide no standalone generic user directory CRUD. Account creation and activation depend on the approved identity and provisioning flow. [Governance specification](GOVERNANCE.md) · [Authentication specification](AUTH.md) · [Self-service access](WORKSPACE.md)

## Existing routes and operation coverage

| Feature | Observed interaction | Designed API and integration boundary |
| --- | --- | --- |
| F68 People & access review | Assignments, direct rules and audit views. Apply person, state and search controls. Run an explanation for a person, action, date and location. Export the scoped register. | `listPeopleAccess`, `listLocations`, `evaluateAccess`, `listAuditEvents`, `exportAccess`. Query the permitted population before filtering, counting, paginating or exporting. Export requires its own grant. |
| F68 assignment lifecycle | Assign, review, revoke and renew dated roles. Create and revoke dated direct rules. The source compares resulting access before applying a decision. | `createAccessChange`, `readAccessChange`, `saveAccessChange`, `advanceAccessChange`. Keep the target membership, exact role or direct capability, dates, location and reason explicit. A renewal references the expired assignment and needs valid new dates. |
| F66 Roles & permissions | Browse roles, inspect the capability matrix, create or duplicate a role and resume a saved draft. | `listRoles`, `readRole`, `listAccessChanges`, `createAccessChange`. Prepare a new proposal on duplication. Preserve constraints on protected roles. |
| F67 Role detail | Edit permitted role fields, scope and matrix; compare proposed access and discard or resume a draft. | `readRole`, `readAccessChange`, `saveAccessChange`, `discardAccessDraft`, `advanceAccessChange`. Preserve unsaved entries on errors and require the current resource version when updating a server draft. |
| F69 Role change review | Inspect a before/after comparison and apply a reviewed change. The source checks that draft and access inputs still match the preview. | `listAccessChanges`, `readAccessChange`, `advanceAccessChange`. Resolve the reviewer and subject from authorized server state. Bind the decision to the current proposal and policy basis. Confirm the preview representation and exact action mapping before wiring the controls. |
| F02 My access | Inspect own permissions, dated grants and restrictions at an exact location. | `readMyAccess`, `listLocations`. Resolve the actor from the session. The demo Working identity selector cannot substitute an authenticated actor. |

The original HTML entry points are `access-review.html`, `roles-permissions.html`, `role-detail.html`, `role-change-review.html`, and `my-access.html`. The relevant runtime is `governance.js`, `governance-interactions.js`, `records.js`, `role-experience.js`, and the `premium-workspaces.js` decorators. `app.js` supplies the shared demo persistence. In the live slice, use authoritative API reads and actions for roles, drafts, decisions and assignments. Keep hash navigation and unapplied filter input client-side. Preserve the existing sections and controls with their toast, modal, loading, empty and validation treatments. [Control inventory](../discovery/INTERACTION_MAP.md#access-review) · [Phase 7 client](../implementation/PHASE_7_FRONTEND_API.md)

## Database and authorization

Use M01 organization, account, membership, location hierarchy and subjects, plus M02 session and governance records. The governance tables are `roles`, `role_revisions`, `role_heads`, `role_rules`, `role_assignments`, `direct_access_rules`, `access_change_requests`, and `access_change_decisions`, with the shared audit and idempotency tables. Existing design constraints keep referenced members, roles and locations within the same organization and ensure ordered validity dates. Overlap, scope coverage and eligibility checks belong in the service transaction where SQL constraints are insufficient.

Validate capability and effect against the server catalog, dates against the relevant assignment, and referenced memberships, roles and locations against the active organization and actor's scope. Derive the acting and reviewing identities from authenticated sessions. Default to deny and apply an active direct deny before grants. Keep create/edit, transition/review, export and self-service permissions distinct. On approval, lock the proposal and policy basis and recheck eligibility, maker/checker separation, current version and idempotency. Persist the change, policy version, decision and audit together. [Schema and migrations](../architecture/DATABASE_DESIGN_AND_MIGRATIONS.md) · [Concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) · [Authorization model](../architecture/AUTHENTICATION_AND_AUTHORIZATION.md)

## Open contract and policy decisions

- People & access review offers an exact person filter and a default due queue. `/people-access` and its export accept text search, status, role and date filters, but do not expose an exact person key or a named due queue. Settle query mapping for both routes to preserve the same authorized results. Resolve whether `Person.id` represents an account or a membership in access DTOs before binding edits.
- The existing preview shows before/after access, and the assignment/direct-rule forms include review, revoke and dated renewal semantics. Confirm where the proposed review response carries the diff and policy basis, and how these source actions map to the contract's submit, approve, reject and return transitions. Retain the observed pending-draft recovery and immutable role guards.
- O01 covers account provisioning and verified identity. O02 covers organization and location topology. O03 covers production roles, initial administrator and independent approval rules. O14 covers demo identity preview and legacy-data handling. O16 requires the live MySQL proof before schema application and feature implementation. [Approval register](../architecture/APPROVAL_REGISTER.md)

## Verification and remaining acceptance

| Check | Evidence |
| --- | --- |
| Original source behavior | Four focused suites passed, totaling 62 checks. They cover the directly related governance model and shared permission and render behavior. |
| Original asset integrity | All 398 copied release files match their original manifest hashes. |
| MySQL and Rust | Phase 3 proof stopped before opening MySQL. Docker's daemon socket was absent, Docker Desktop startup timed out, and Cargo was absent. The feature's migrations, Rust services, authorization tests and persistence checks remain pending. |
| Browser behavior and visual comparison | Playwright Chromium stopped at startup after a macOS Mach bootstrap permission error. Visual comparison also stopped because the reference screenshots are still uncaptured. Source checks use a substituted DOM. |

Once the prerequisites are met, test same- and cross-organization access, child-scope denies, distinct maker/reviewer identities, stale versions, duplicate approval retries, transactional rollback, dated review and renewal, filter/export parity and a second read after both refresh and container restart. Exercise the five routes through the live frontend and compare the preserved desktop, tablet and mobile states. [Original baseline commands](../../reference/README.md) · [MySQL proof](../../proofs/phase3-mysql/README.md)

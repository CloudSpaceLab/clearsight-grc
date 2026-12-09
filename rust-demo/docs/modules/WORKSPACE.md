# My workspace and access explanation

## Observed workflow

Role lenses include all responsibilities, independent review, leadership reporting, capture/respond, program ownership and access administration. My access offers effective permission inspection with date/scope and grant explanation. It reuses the acting identity and source entitlements. Queue links carry exact source IDs rather than a competing copy of the record.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F01 my-workspace](../discovery/INTERACTION_MAP.md#my-workspace) · Switch demo identity, responsibility lens and scope; open prioritized tasks and source records | Return actor-specific queues, capability coverage, counts and links for selected scope |
| [F02 my-access](../discovery/INTERACTION_MAP.md#my-access) · Inspect effective access, assignments, restrictions and explanations | Return current actor grants, dates and reasons scoped to selected location |

## Source and test evidence

- Runtime [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [records.js](../../../clearsight-v2.15/assets/records.js), [premium-workspaces.js](../../../clearsight-v2.15/assets/premium-workspaces.js).
- Presentation [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [premium-workspaces.css](../../../clearsight-v2.15/assets/premium-workspaces.css).
- Source notes [ROLE_EXPERIENCE_V212.md](../../../clearsight-v2.15/docs/ROLE_EXPERIENCE_V212.md), [PREMIUM_WORKSPACES_V213.md](../../../clearsight-v2.15/docs/PREMIUM_WORKSPACES_V213.md).
- Role-aware workspace and actual scoped actor. [role_experience_v212_checks.js](../../../clearsight-v2.15/tests/role_experience_v212_checks.js)
- Workspace queue and governance presentation preservation. [premium_workspaces_v213_checks.js](../../../clearsight-v2.15/tests/premium_workspaces_v213_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/me/workspace`, `/me/access`. Final schemas and methods follow later contracts.
- **Candidate records** User, responsibility preference, derived work/access projection.
- **Validation and authorization** Use actual session identity; intersect responsibility lens with granted coverage. Explain effective access, active assignments and direct rules. Lens never grants access.

## Unresolved decisions

- [O03](../discovery/OPEN_QUESTIONS.md#o03)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [readWorkspace](../api/ENDPOINTS.md#readworkspace), [readMyAccess](../api/ENDPOINTS.md#readmyaccess), [updatePreferences](../api/ENDPOINTS.md#updatepreferences).
- **Authoritative tables and projections** `memberships`, `role_assignments`, `direct_access_rules`, `user_workspace_preferences`, `work_items`, `notification_receipts`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

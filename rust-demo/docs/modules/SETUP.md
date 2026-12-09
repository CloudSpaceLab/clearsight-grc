# Guided setup and workspace settings

## Observed workflow

Guided Setup dispatches to canonical capture flows with persisted or transient wizard context. Settings carries display preferences, people, activity, administration links and demo export/reset. The shared appearance controls apply theme/density in place and preserve editing context. Confirm which trial utilities ship.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F78 setup](../discovery/INTERACTION_MAP.md#setup) · Choose guided workflow and complete or resume steps | Read scoped setup context and persist applicable draft through source workflow |
| [F79 settings](../discovery/INTERACTION_MAP.md#settings) · Open display, demo reset, activity, people and administration shortcuts | Serve authorized settings context and audit reads; production account/config changes depend on confirmed policy |

## Source and test evidence

- Runtime [journeys.js](../../../clearsight-v2.15/assets/journeys.js), [app.js](../../../clearsight-v2.15/assets/app.js), [experience.js](../../../clearsight-v2.15/assets/experience.js), [premium-foundation.js](../../../clearsight-v2.15/assets/premium-foundation.js), [premium-utilities.js](../../../clearsight-v2.15/assets/premium-utilities.js), [interaction-core.js](../../../clearsight-v2.15/assets/interaction-core.js).
- Presentation [journeys.css](../../../clearsight-v2.15/assets/journeys.css), [experience.css](../../../clearsight-v2.15/assets/experience.css), [premium-foundation.css](../../../clearsight-v2.15/assets/premium-foundation.css), [premium-utilities.css](../../../clearsight-v2.15/assets/premium-utilities.css), [interaction-core.css](../../../clearsight-v2.15/assets/interaction-core.css).
- Source notes [PREMIUM_DESIGN_V213.md](../../../clearsight-v2.15/docs/PREMIUM_DESIGN_V213.md), [PREMIUM_UTILITIES_V214.md](../../../clearsight-v2.15/docs/PREMIUM_UTILITIES_V214.md).
- Privacy and local monitoring interactions. [privacy_interactions_v211_checks.js](../../../clearsight-v2.15/tests/privacy_interactions_v211_checks.js)
- Display preferences without draft or scope loss. [premium_foundation_v213_checks.js](../../../clearsight-v2.15/tests/premium_foundation_v213_checks.js)
- Search, drawer and shared utility interactions. [premium_utilities_v214_checks.js](../../../clearsight-v2.15/tests/premium_utilities_v214_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/workspace-settings`, `/workspace-setup-drafts (if persistent)`. Final schemas and methods follow later contracts.
- **Candidate records** Workspace configuration, guided draft, derived audit list, display preference if synchronized.
- **Validation and authorization** Separate user appearance and transient state from administrative writes. Confirm applicable setup kind and destination workflow. Demo reset and actor switch are fixture utilities.

## Unresolved decisions

- [O01](../discovery/OPEN_QUESTIONS.md#o01)
- [O14](../discovery/OPEN_QUESTIONS.md#o14)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [readWorkspaceSettings](../api/ENDPOINTS.md#readworkspacesettings), [listAuditEvents](../api/ENDPOINTS.md#listauditevents), [createSetupDraft](../api/ENDPOINTS.md#createsetupdraft), [readSetupDraft](../api/ENDPOINTS.md#readsetupdraft), [updateSetupDraft](../api/ENDPOINTS.md#updatesetupdraft), [discardSetupDraft](../api/ENDPOINTS.md#discardsetupdraft).
- **Authoritative tables and projections** `workspace_drafts`, `audit_events`, `user_workspace_preferences`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

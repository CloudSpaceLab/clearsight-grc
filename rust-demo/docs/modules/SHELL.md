# Navigation, scope, search and shared interactions

## Observed workflow

Navigation and search follow source coverage. Hierarchical scope, labeled controls, contextual menu, keyboard, kind-specific views, return links and role-aware empty/blocked states remain intact. Dirty forms require Keep editing or Discard and busy actions retain source context even on browser Back. Focus restoration matches identity, route, scope and stable control reference. Modal/presentation state is browser-only.

[Feature F80](../discovery/REQUIREMENTS_TRACEABILITY.md#f80) is a shared, embedded or missing surface.

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [experience.js](../../../clearsight-v2.15/assets/experience.js), [usability.js](../../../clearsight-v2.15/assets/usability.js), [interaction-core.js](../../../clearsight-v2.15/assets/interaction-core.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [scoped-analytics.js](../../../clearsight-v2.15/assets/scoped-analytics.js), [premium-foundation.js](../../../clearsight-v2.15/assets/premium-foundation.js), [premium-utilities.js](../../../clearsight-v2.15/assets/premium-utilities.js).
- Presentation [experience.css](../../../clearsight-v2.15/assets/experience.css), [usability.css](../../../clearsight-v2.15/assets/usability.css), [interaction-core.css](../../../clearsight-v2.15/assets/interaction-core.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [scoped-analytics.css](../../../clearsight-v2.15/assets/scoped-analytics.css), [premium-foundation.css](../../../clearsight-v2.15/assets/premium-foundation.css), [premium-utilities.css](../../../clearsight-v2.15/assets/premium-utilities.css).
- Source notes [NAVIGATION_CONTINUITY_V215.md](../../../clearsight-v2.15/docs/NAVIGATION_CONTINUITY_V215.md), [SHARED_UX_V211.md](../../../clearsight-v2.15/docs/SHARED_UX_V211.md), [PREMIUM_UTILITIES_V214.md](../../../clearsight-v2.15/docs/PREMIUM_UTILITIES_V214.md).
- Shared save, recovery, search and correction interactions. [interaction_core_v211_checks.js](../../../clearsight-v2.15/tests/interaction_core_v211_checks.js)
- Navigation, modal and keyboard continuity. [navigation_continuity_v215_checks.js](../../../clearsight-v2.15/tests/navigation_continuity_v215_checks.js)
- Search, drawer and shared utility interactions. [premium_utilities_v214_checks.js](../../../clearsight-v2.15/tests/premium_utilities_v214_checks.js)

## Inferred backend contract

- **Operations and API candidates** `/me/capabilities`, `/organization/locations`, `/search`. Final schemas and methods follow later contracts.
- **Candidate records** Organization hierarchy, capability projection, derived search index.
- **Validation and authorization** Authorize every result against actual identity, hierarchy and source. Validate route IDs and scope and preserve dirty/busy/focus behaviour. Appearance, focus and drawer lifecycle are browser concerns.

## Unresolved decisions

- [O02](../discovery/OPEN_QUESTIONS.md#o02)
- [O03](../discovery/OPEN_QUESTIONS.md#o03)
- [O14](../discovery/OPEN_QUESTIONS.md#o14)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [bootstrapWorkspace](../api/ENDPOINTS.md#bootstrapworkspace), [listLocations](../api/ENDPOINTS.md#listlocations), [searchWorkspace](../api/ENDPOINTS.md#searchworkspace).
- **Authoritative tables and projections** `organizations`, `locations`, `location_paths`, `subjects`, `subject_scopes`, `legacy_source_keys`, `user_workspace_preferences`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

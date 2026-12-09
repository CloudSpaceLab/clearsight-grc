# Work queue and remediation

## Observed workflow

Queue lists and filters assignment, lane, type and text. Work item navigation preserves bounded return context. Scope stays global/current. Some entries represent decisions in an owning domain. Completing a Work task does not itself decide an assessment or change a requirement. Normal follow-ups retain source links and rationale, accepted assignment semantics and duplicate safeguards.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F61 work](../discovery/INTERACTION_MAP.md#work) · Filter by owner/lane/type/search and select task, approval or action | Query actor/scoped work projection and preserve safe queue return parameters |
| [F62 work-item](../discovery/INTERACTION_MAP.md#work-item) · Inspect owner, due date and exact source; record eligible changes and return | Read/update task with source authorization and status guards |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [records.js](../../../clearsight-v2.15/assets/records.js), [governance-interactions.js](../../../clearsight-v2.15/assets/governance-interactions.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [assessment-tracking.js](../../../clearsight-v2.15/assets/assessment-tracking.js), [inbox.js](../../../clearsight-v2.15/assets/inbox.js).
- Presentation [governance-interactions.css](../../../clearsight-v2.15/assets/governance-interactions.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [assessment-tracking.css](../../../clearsight-v2.15/assets/assessment-tracking.css), [inbox.css](../../../clearsight-v2.15/assets/inbox.css).
- Source notes [QUEUE_CONTINUITY_V215.md](../../../clearsight-v2.15/docs/QUEUE_CONTINUITY_V215.md), [GOVERNANCE_UX_V211.md](../../../clearsight-v2.15/docs/GOVERNANCE_UX_V211.md).
- Forms, Documents, privacy, Work and source handoffs. [flow_v29_checks.js](../../../clearsight-v2.15/tests/flow_v29_checks.js)
- Governance, queues and file approval interactions. [governance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/governance_interactions_v211_checks.js)
- Inbox refinements and work return continuity. [queue_continuity_v215_checks.js](../../../clearsight-v2.15/tests/queue_continuity_v215_checks.js)
- Role-aware workspace and actual scoped actor. [role_experience_v212_checks.js](../../../clearsight-v2.15/tests/role_experience_v212_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/work-items`, `/work-items/{id}/transitions`. Final schemas and methods follow later contracts.
- **Candidate records** Task, owner, due date, source/revision link, decision/history.
- **Validation and authorization** Validate known owner, due date, eligible current source and transition; deduplicate generated follow-ups. Scope filter remains authoritative over the returned queue context.

## Unresolved decisions

- [O13](../discovery/OPEN_QUESTIONS.md#o13)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listWork](../api/ENDPOINTS.md#listwork), [createWork](../api/ENDPOINTS.md#creatework), [readWork](../api/ENDPOINTS.md#readwork), [advanceWork](../api/ENDPOINTS.md#advancework).
- **Authoritative tables and projections** `work_items`, `work_events`, `record_links`, `outbox_events`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

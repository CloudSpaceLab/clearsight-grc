# File approval requests and reviews

## Observed workflow

Prepare snapshot from an eligible subject and verified exact versions with accountable reviewer. Keep subject state, file approval and evidence status distinct. Requester/contributor self-approval and stale version/source cases are blocked. Vendor readiness may reuse an exact prior approval with applicability explanation in the documented flow.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F50 approvals](../discovery/INTERACTION_MAP.md#approvals) · Browse requests and navigate to preparation/review | List scoped approvals and pinned state |
| [F51 approval-request](../discovery/INTERACTION_MAP.md#approval-request) · Prepare package with subject, reviewer and selected exact files | Validate and persist immutable file snapshot and reviewer assignment |
| [F52 approval](../discovery/INTERACTION_MAP.md#approval) · Inspect exact snapshot and record approval decision | Verify current request, review eligibility and independent decision preconditions |

## Source and test evidence

- Runtime [documents.js](../../../clearsight-v2.15/assets/documents.js), [governance-interactions.js](../../../clearsight-v2.15/assets/governance-interactions.js), [documents-unified.js](../../../clearsight-v2.15/assets/documents-unified.js), [interaction-core.js](../../../clearsight-v2.15/assets/interaction-core.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js).
- Presentation [documents.css](../../../clearsight-v2.15/assets/documents.css), [governance-interactions.css](../../../clearsight-v2.15/assets/governance-interactions.css), [documents-unified.css](../../../clearsight-v2.15/assets/documents-unified.css), [interaction-core.css](../../../clearsight-v2.15/assets/interaction-core.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css).
- Source notes [DOCUMENTS_V210.md](../../../clearsight-v2.15/docs/DOCUMENTS_V210.md), [GOVERNANCE_UX_V211.md](../../../clearsight-v2.15/docs/GOVERNANCE_UX_V211.md).
- Unified Documents and contextual decisions. [documents_v210_checks.js](../../../clearsight-v2.15/tests/documents_v210_checks.js)
- Governance, queues and file approval interactions. [governance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/governance_interactions_v211_checks.js)
- Independent V2.10 crossflow/reporting under V2.11. [v210_crossflow_checks.js](../../../clearsight-v2.15/tests/v210_crossflow_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/approval-requests`, `/approval-requests/{id}/decisions`. Final schemas and methods follow later contracts.
- **Candidate records** Approval request, source subject, frozen file/version snapshot, assignee, decision.
- **Validation and authorization** Require eligible pinned versions, assigned independent reviewer, pending current snapshot and decision rationale where applicable. Approval is distinct from evidence acceptance and compliance conclusions.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O07](../discovery/OPEN_QUESTIONS.md#o07)
- [O09](../discovery/OPEN_QUESTIONS.md#o09)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listApprovals](../api/ENDPOINTS.md#listapprovals), [createApproval](../api/ENDPOINTS.md#createapproval), [readApproval](../api/ENDPOINTS.md#readapproval), [updateApproval](../api/ENDPOINTS.md#updateapproval), [advanceApproval](../api/ENDPOINTS.md#advanceapproval), [exportApproval](../api/ENDPOINTS.md#exportapproval), [discardApprovalDraft](../api/ENDPOINTS.md#discardapprovaldraft).
- **Authoritative tables and projections** `approval_requests`, `approval_snapshot_items`, `approval_steps`, `approval_decisions`, `document_versions`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

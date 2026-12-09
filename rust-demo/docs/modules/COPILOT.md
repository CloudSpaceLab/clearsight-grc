# Contextual Copilot

## Observed workflow

Supported contexts include reporting, risk, programs/forms/responses, vendor, ROPA/DPIA/cases, Branch KRI, Documents, approvals and Work. Local prompt buttons show bounded facts, source citations and exclusions. Restricted document titles and bytes stay out. The only demonstrated write is a human-confirmed Work proposal with context/hash provenance. Existing domain approvals remain the decision routes.

[Feature F81](../discovery/REQUIREMENTS_TRACEABILITY.md#f81) is a shared, embedded or missing surface.

## Source and test evidence

- Runtime [copilot.js](../../../clearsight-v2.15/assets/copilot.js), [usability.js](../../../clearsight-v2.15/assets/usability.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [records.js](../../../clearsight-v2.15/assets/records.js), [premium-utilities.js](../../../clearsight-v2.15/assets/premium-utilities.js).
- Presentation [copilot.css](../../../clearsight-v2.15/assets/copilot.css), [usability.css](../../../clearsight-v2.15/assets/usability.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [premium-utilities.css](../../../clearsight-v2.15/assets/premium-utilities.css).
- Source notes [COPILOT_CONTRACT.md](../../../clearsight-v2.15/docs/COPILOT_CONTRACT.md).
- Historical browser audit. [audit_copilot_checks.py](../../../clearsight-v2.15/tests/audit_copilot_checks.py)
- Search, drawer and shared utility interactions. [premium_utilities_v214_checks.js](../../../clearsight-v2.15/tests/premium_utilities_v214_checks.js)

## Inferred backend contract

- **Operations and API candidates** `/copilot/context (if enabled)`, `/work-items`. Final schemas and methods follow later contracts.
- **Candidate records** Scoped context/digest, typed source references, existing Work item with provenance.
- **Validation and authorization** Use authorized cited metadata, preserve unknowns, exclude restricted content, and revalidate source digest and owner/date/scope at explicit work-item confirmation.

## Unresolved decisions

- [O15](../discovery/OPEN_QUESTIONS.md#o15)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [readCopilotContext](../api/ENDPOINTS.md#readcopilotcontext).
- **Authoritative tables and projections** `subject_revisions`, `work_items`, `work_events`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

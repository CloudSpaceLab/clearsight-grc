# Risk and control self-assessment

## Observed workflow

Cycle lists in-scope risk records and accountable participants. Draft and submitted proposal retain scoring, rationale and evidence context. The assigned independent reviewer evaluates current source and review eligibility. A returned draft and an approved outcome have different effects on the register.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F28 rcsa](../discovery/INTERACTION_MAP.md#rcsa) · Pick cycle, review progress and open risk assessment | Query authorized cycle/risks and draft/submission states |
| [F29 rcsa-review](../discovery/INTERACTION_MAP.md#rcsa-review) · Edit draft, submit for review or independently decide | Persist scores and rationale with current state/version; update approved risk outcome where applicable |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [workflow-completion.js](../../../clearsight-v2.15/assets/workflow-completion.js), [operations-interactions.js](../../../clearsight-v2.15/assets/operations-interactions.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [premium-risk.js](../../../clearsight-v2.15/assets/premium-risk.js).
- Presentation [workflow-completion.css](../../../clearsight-v2.15/assets/workflow-completion.css), [operations-interactions.css](../../../clearsight-v2.15/assets/operations-interactions.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [premium-risk.css](../../../clearsight-v2.15/assets/premium-risk.css).
- Source notes [WORKFLOW_AUDIT_V29.md](../../../clearsight-v2.15/docs/WORKFLOW_AUDIT_V29.md), [OPERATIONS_UX_V211.md](../../../clearsight-v2.15/docs/OPERATIONS_UX_V211.md).
- Controls, RCSA, vendor lifecycle and risk editing. [workflow_v29_checks.js](../../../clearsight-v2.15/tests/workflow_v29_checks.js)
- KRI, loss, RCSA, control and report interactions. [operations_interactions_v211_checks.js](../../../clearsight-v2.15/tests/operations_interactions_v211_checks.js)
- Risk/control/register source presentation preservation. [premium_risk_v214_checks.js](../../../clearsight-v2.15/tests/premium_risk_v214_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/rcsa-cycles`, `/rcsa-cycles/{id}/reviews`, `/rcsa-reviews/{id}/decisions`. Final schemas and methods follow later contracts.
- **Candidate records** RCSA cycle, review draft, submission, decision, control link.
- **Validation and authorization** Ensure cycle contains selected risk, scoring and rationale are valid, draft is editable and submission is current. Assigned independent reviewer only. Approved decisions update applicable risk facts via the domain path.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O08](../discovery/OPEN_QUESTIONS.md#o08)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listRcsaCycles](../api/ENDPOINTS.md#listrcsacycles), [createRcsaCycle](../api/ENDPOINTS.md#creatercsacycle), [readRcsaCycle](../api/ENDPOINTS.md#readrcsacycle), [readRcsaReview](../api/ENDPOINTS.md#readrcsareview), [saveRcsaReview](../api/ENDPOINTS.md#savercsareview), [advanceRcsaReview](../api/ENDPOINTS.md#advancercsareview).
- **Authoritative tables and projections** `rcsa_cycles`, `rcsa_reviews`, `rcsa_decisions`, `risks`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

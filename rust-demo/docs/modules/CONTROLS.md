# Controls and testing

## Observed workflow

Control implementation can support several risks or requirements. The workspace combines implementation and test history with pinned documents and related records. Test date, result/notes, roles and evidence require validation. An independent accepted test can drive effectiveness; draft edits and unavailable supporting evidence have distinct states.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F30 controls](../discovery/INTERACTION_MAP.md#controls) · Filter register and open controls or draft editor | List scoped controls, implementation status and eligible drafts |
| [F31 control](../discovery/INTERACTION_MAP.md#control) · Inspect implementation, links, testing and evidence; start permitted work | Query control and scoped risk/requirement/test history |
| [F32 control-editor](../discovery/INTERACTION_MAP.md#control-editor) · Create/edit controls and link implementation scope, owner and risks | Persist validated control draft or record changes |
| [F33 control-test](../discovery/INTERACTION_MAP.md#control-test) · Capture test draft/evidence, submit and review | Persist exact assessment/decision with reviewer checks |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [workflow-completion.js](../../../clearsight-v2.15/assets/workflow-completion.js), [operations-interactions.js](../../../clearsight-v2.15/assets/operations-interactions.js), [records.js](../../../clearsight-v2.15/assets/records.js), [premium-risk.js](../../../clearsight-v2.15/assets/premium-risk.js).
- Presentation [workflow-completion.css](../../../clearsight-v2.15/assets/workflow-completion.css), [operations-interactions.css](../../../clearsight-v2.15/assets/operations-interactions.css), [premium-risk.css](../../../clearsight-v2.15/assets/premium-risk.css).
- Source notes [WORKFLOW_AUDIT_V29.md](../../../clearsight-v2.15/docs/WORKFLOW_AUDIT_V29.md), [OPERATIONS_UX_V211.md](../../../clearsight-v2.15/docs/OPERATIONS_UX_V211.md).
- Controls, RCSA, vendor lifecycle and risk editing. [workflow_v29_checks.js](../../../clearsight-v2.15/tests/workflow_v29_checks.js)
- KRI, loss, RCSA, control and report interactions. [operations_interactions_v211_checks.js](../../../clearsight-v2.15/tests/operations_interactions_v211_checks.js)
- Risk/control/register source presentation preservation. [premium_risk_v214_checks.js](../../../clearsight-v2.15/tests/premium_risk_v214_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/controls`, `/controls/{id}/tests`, `/control-tests/{id}/decisions`. Final schemas and methods follow later contracts.
- **Candidate records** Control, implementation, risk/requirement link, test draft, result, decision.
- **Validation and authorization** Check implementation scope, eligible tester/reviewer, dates, evidence and current approval state. Distinguish draft and accepted assurance.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O08](../discovery/OPEN_QUESTIONS.md#o08)
- [O09](../discovery/OPEN_QUESTIONS.md#o09)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listControls](../api/ENDPOINTS.md#listcontrols), [createControl](../api/ENDPOINTS.md#createcontrol), [readControl](../api/ENDPOINTS.md#readcontrol), [updateControl](../api/ENDPOINTS.md#updatecontrol), [listControlTests](../api/ENDPOINTS.md#listcontroltests), [createControlTest](../api/ENDPOINTS.md#createcontroltest), [readControlTest](../api/ENDPOINTS.md#readcontroltest), [saveControlTest](../api/ENDPOINTS.md#savecontroltest), [advanceControlTest](../api/ENDPOINTS.md#advancecontroltest).
- **Authoritative tables and projections** `controls`, `control_tests`, `control_test_decisions`, `risk_control_links`, `control_requirement_links`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

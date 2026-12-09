# Risk register and risk workspace

## Observed workflow

Risk overview exposes matrix/scoring, thresholds and source rows. Risk editing adjusts context and links. Accepted RCSA decisions own reviewed residual results. The detail offers source routes to control, loss, indicator and RCSA work; no financial or assurance status follows merely from editing context.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F25 risks](../discovery/INTERACTION_MAP.md#risks) · Filter risk register, view heatmap and open risk records | List scope-filtered register and calculate matrix with authorized source rows |
| [F26 risk](../discovery/INTERACTION_MAP.md#risk) · Inspect overview, assurance and related controls, RCSA, loss and dependencies | Resolve exact risk and linked sources with individual visibility checks |
| [F27 risk-edit](../discovery/INTERACTION_MAP.md#risk-edit) · Edit risk context and save | Validate and persist scoped risk context and audit |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [experience.js](../../../clearsight-v2.15/assets/experience.js), [journeys.js](../../../clearsight-v2.15/assets/journeys.js), [workflow-completion.js](../../../clearsight-v2.15/assets/workflow-completion.js), [operations-interactions.js](../../../clearsight-v2.15/assets/operations-interactions.js), [premium-risk.js](../../../clearsight-v2.15/assets/premium-risk.js).
- Presentation [experience.css](../../../clearsight-v2.15/assets/experience.css), [journeys.css](../../../clearsight-v2.15/assets/journeys.css), [workflow-completion.css](../../../clearsight-v2.15/assets/workflow-completion.css), [operations-interactions.css](../../../clearsight-v2.15/assets/operations-interactions.css), [premium-risk.css](../../../clearsight-v2.15/assets/premium-risk.css).
- Source notes [PREMIUM_RISK_V214.md](../../../clearsight-v2.15/docs/PREMIUM_RISK_V214.md), [WORKFLOW_AUDIT_V29.md](../../../clearsight-v2.15/docs/WORKFLOW_AUDIT_V29.md).
- Controls, RCSA, vendor lifecycle and risk editing. [workflow_v29_checks.js](../../../clearsight-v2.15/tests/workflow_v29_checks.js)
- KRI, loss, RCSA, control and report interactions. [operations_interactions_v211_checks.js](../../../clearsight-v2.15/tests/operations_interactions_v211_checks.js)
- Risk/control/register source presentation preservation. [premium_risk_v214_checks.js](../../../clearsight-v2.15/tests/premium_risk_v214_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/risks`, `/risks/{id}/links`. Final schemas and methods follow later contracts.
- **Candidate records** Risk, taxonomy, score/appetite, scope, residual assessment, source links.
- **Validation and authorization** Require valid scores/location/taxonomy, show absent or stale evidence, and preserve source histories when context changes. Scope reads and edits by risk object.

## Unresolved decisions

- [O08](../discovery/OPEN_QUESTIONS.md#o08)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listRisks](../api/ENDPOINTS.md#listrisks), [createRisk](../api/ENDPOINTS.md#createrisk), [readRisk](../api/ENDPOINTS.md#readrisk), [updateRisk](../api/ENDPOINTS.md#updaterisk), [readRiskMatrix](../api/ENDPOINTS.md#readriskmatrix).
- **Authoritative tables and projections** `risks`, `risk_control_links`, `rcsa_reviews`, `loss_events`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

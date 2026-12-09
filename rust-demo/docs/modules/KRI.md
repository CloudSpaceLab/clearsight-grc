# Key indicators and Branch KRI

## Observed workflow

Workbook-derived mappings include metric types, thresholds, units and grouping. Structured month-by-branch return differentiates value, missing/unavailable and N/A states. Submission freezes values/remarks and observations. Independent approval starts exception follow-up where applicable. Returned revisions keep prior history. Threshold, freshness and result aggregation carry source context.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F34 indicators](../discovery/INTERACTION_MAP.md#indicators) · Filter indicators/threshold status and navigate to branch returns or library | Return scoped observations with freshness and threshold status |
| [F35 indicator](../discovery/INTERACTION_MAP.md#indicator) · Inspect threshold boundaries, observations and owner, or configure where offered | Read indicator lineage and persist authorized config changes |
| [F36 kri-library](../discovery/INTERACTION_MAP.md#kri-library) · Search canonical question catalog, inspect configuration and export mapping | Return question versions, units, groups and threshold rules |
| [F37 kri-returns](../discovery/INTERACTION_MAP.md#kri-returns) · Select cycle and location, inspect return states and open a branch worksheet | List scoped cycles and return completeness/review state |
| [F38 kri-return](../discovery/INTERACTION_MAP.md#kri-return) · Fill structured grid, mark data states, save, submit, review or request changes | Validate exact branch/cycle schema, produce versioned submissions and exception tasks on acceptance |
| [F39 kri-cycle](../discovery/INTERACTION_MAP.md#kri-cycle) · Configure reporting period, branch coverage, owners and review routing | Persist valid scoped cycle and seed branch assignments/returns |

## Source and test evidence

- Runtime [insights.js](../../../clearsight-v2.15/assets/insights.js), [branch-kri.js](../../../clearsight-v2.15/assets/branch-kri.js), [kri-schema.js](../../../clearsight-v2.15/assets/kri-schema.js), [operations-interactions.js](../../../clearsight-v2.15/assets/operations-interactions.js), [inbox.js](../../../clearsight-v2.15/assets/inbox.js), [premium-risk.js](../../../clearsight-v2.15/assets/premium-risk.js).
- Presentation [insights.css](../../../clearsight-v2.15/assets/insights.css), [branch-kri.css](../../../clearsight-v2.15/assets/branch-kri.css), [operations-interactions.css](../../../clearsight-v2.15/assets/operations-interactions.css), [inbox.css](../../../clearsight-v2.15/assets/inbox.css), [premium-risk.css](../../../clearsight-v2.15/assets/premium-risk.css).
- Source notes [OPERATIONS_UX_V211.md](../../../clearsight-v2.15/docs/OPERATIONS_UX_V211.md), [BRANCH_KRI_MAPPING.json](../../../clearsight-v2.15/docs/BRANCH_KRI_MAPPING.json).
- Branch KRI source model. [kri_v28_checks.js](../../../clearsight-v2.15/tests/kri_v28_checks.js)
- KRI review and action history. [kri_review_v28_checks.js](../../../clearsight-v2.15/tests/kri_review_v28_checks.js)
- KRI, loss, RCSA, control and report interactions. [operations_interactions_v211_checks.js](../../../clearsight-v2.15/tests/operations_interactions_v211_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/indicators`, `/kri-questions`, `/kri-cycles`, `/kri-returns/{id}/submissions`, `/kri-returns/{id}/decisions`. Final schemas and methods follow later contracts.
- **Candidate records** Indicator observation, threshold version, KRI question version, cycle, branch return, revision, exception, task.
- **Validation and authorization** Check version, target, month, coverage, data states, denominators, threshold direction and accountable respondent/reviewer. Keep corrections, approved history and exception lineage.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O08](../discovery/OPEN_QUESTIONS.md#o08)
- [O11](../discovery/OPEN_QUESTIONS.md#o11)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listIndicators](../api/ENDPOINTS.md#listindicators), [createIndicator](../api/ENDPOINTS.md#createindicator), [readIndicator](../api/ENDPOINTS.md#readindicator), [updateIndicator](../api/ENDPOINTS.md#updateindicator), [recordObservation](../api/ENDPOINTS.md#recordobservation), [listKriQuestions](../api/ENDPOINTS.md#listkriquestions), [listKriCycles](../api/ENDPOINTS.md#listkricycles), [createKriCycle](../api/ENDPOINTS.md#createkricycle), [updateKriCycle](../api/ENDPOINTS.md#updatekricycle), [publishKriCycle](../api/ENDPOINTS.md#publishkricycle), [listKriReturns](../api/ENDPOINTS.md#listkrireturns), [readKriReturn](../api/ENDPOINTS.md#readkrireturn), [saveKriReturn](../api/ENDPOINTS.md#savekrireturn), [advanceKriReturn](../api/ENDPOINTS.md#advancekrireturn), [exportKri](../api/ENDPOINTS.md#exportkri), [discardKriCycle](../api/ENDPOINTS.md#discardkricycle), [readKriCycle](../api/ENDPOINTS.md#readkricycle).
- **Authoritative tables and projections** `indicators`, `indicator_thresholds`, `indicator_observations`, `kri_questions`, `kri_question_revisions`, `kri_cycles`, `kri_cycle_questions`, `kri_returns`, `kri_values`, `kri_return_decisions`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

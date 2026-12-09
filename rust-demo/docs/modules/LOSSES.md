# Operational losses and recovery ledgers

## Observed workflow

New captures and accepted corrections use distinct revisions, with reviewed current facts and no forced risk mapping. CSV import validates labeled source chronology, scoped location and duplicate candidates; accepted rows stage drafts. Reviewer-approved receipts reduce unrecovered balance. Reversals are separate dated decisions. Closures are reviewed and preserve open actions or residual treatment. Analytics keeps cohorts and cash clocks separate. Source currency remains original.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F40 losses](../discovery/INTERACTION_MAP.md#losses) · Search/filter list, inspect measures and open capture, import or workspace | Query reviewed/draft states and currency-separated figures from authorized events |
| [F41 loss](../discovery/INTERACTION_MAP.md#loss) · Review event, request changes, record financial corrections, receipts/reversals, estimates and closure | Maintain reviewed event and verified ledger via audited transitions and derived recoverable balances |
| [F42 loss-intake](../discovery/INTERACTION_MAP.md#loss-intake) · Capture actual loss/near miss in guided steps and save or submit | Validate location, amounts, dates and attribution; persist draft/submission |
| [F43 loss-import](../discovery/INTERACTION_MAP.md#loss-import) · Download template, parse worksheet, review rows/errors and stage valid drafts | Validate import content and duplicates, preserve raw/source provenance and stage permitted drafts |
| [F44 loss-insights](../discovery/INTERACTION_MAP.md#loss-insights) · Filter cohort and receipts, apply/revert, drill/export/save view or prepare pack | Compute authorized cohort and cash movement independently in selected currency, preserving reporting clock |

## Source and test evidence

- Runtime [loss-register.js](../../../clearsight-v2.15/assets/loss-register.js), [loss-schema.js](../../../clearsight-v2.15/assets/loss-schema.js), [loss-reporting.js](../../../clearsight-v2.15/assets/loss-reporting.js), [operations-interactions.js](../../../clearsight-v2.15/assets/operations-interactions.js), [workflow-completion.js](../../../clearsight-v2.15/assets/workflow-completion.js), [premium-risk.js](../../../clearsight-v2.15/assets/premium-risk.js).
- Presentation [loss-register.css](../../../clearsight-v2.15/assets/loss-register.css), [loss-reporting.css](../../../clearsight-v2.15/assets/loss-reporting.css), [operations-interactions.css](../../../clearsight-v2.15/assets/operations-interactions.css), [workflow-completion.css](../../../clearsight-v2.15/assets/workflow-completion.css), [premium-risk.css](../../../clearsight-v2.15/assets/premium-risk.css).
- Source notes [LOSS_REGISTER_V29.md](../../../clearsight-v2.15/docs/LOSS_REGISTER_V29.md), [LOSS_REPORTING_V29.md](../../../clearsight-v2.15/docs/LOSS_REPORTING_V29.md), [LOSS_DATABASE_MAPPING.json](../../../clearsight-v2.15/docs/LOSS_DATABASE_MAPPING.json).
- Loss capture and worksheet import. [loss_v29_checks.js](../../../clearsight-v2.15/tests/loss_v29_checks.js)
- Independent loss edge review. [loss_edge_review_v29_checks.js](../../../clearsight-v2.15/tests/loss_edge_review_v29_checks.js)
- Loss reporting and captured context. [loss_reports_v29_checks.js](../../../clearsight-v2.15/tests/loss_reports_v29_checks.js)
- KRI, loss, RCSA, control and report interactions. [operations_interactions_v211_checks.js](../../../clearsight-v2.15/tests/operations_interactions_v211_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/loss-events`, `/loss-imports`, `/loss-events/{id}/receipts`, `/loss-receipts/{id}/reversals`, `/loss-events/{id}/decisions`, `/analytics/losses`. Final schemas and methods follow later contracts.
- **Candidate records** Loss event, occurrence/recognition/reporting dates, import row, correction, receipt, reversal, recovery estimate, closure decision.
- **Validation and authorization** Validate chronology, original currency and minor units, import row identity/duplicates, recovery caps and independent maker/checker. Near misses and unaccepted events do not become reviewed actual losses.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O08](../discovery/OPEN_QUESTIONS.md#o08)
- [O10](../discovery/OPEN_QUESTIONS.md#o10)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listLossEvents](../api/ENDPOINTS.md#listlossevents), [createLoss](../api/ENDPOINTS.md#createloss), [readLoss](../api/ENDPOINTS.md#readloss), [saveLoss](../api/ENDPOINTS.md#saveloss), [advanceLoss](../api/ENDPOINTS.md#advanceloss), [recordLossReceipt](../api/ENDPOINTS.md#recordlossreceipt), [decideLossReceipt](../api/ENDPOINTS.md#decidelossreceipt), [recordLossReversal](../api/ENDPOINTS.md#recordlossreversal), [decideLossReversal](../api/ENDPOINTS.md#decidelossreversal), [saveRecoveryEstimate](../api/ENDPOINTS.md#saverecoveryestimate), [downloadLossTemplate](../api/ENDPOINTS.md#downloadlosstemplate), [createLossImport](../api/ENDPOINTS.md#createlossimport), [readLossImport](../api/ENDPOINTS.md#readlossimport), [commitLossImport](../api/ENDPOINTS.md#commitlossimport), [exportLossEvents](../api/ENDPOINTS.md#exportlossevents), [readLossAnalytics](../api/ENDPOINTS.md#readlossanalytics), [exportLossAnalytics](../api/ENDPOINTS.md#exportlossanalytics), [discardLossDraft](../api/ENDPOINTS.md#discardlossdraft), [saveLossImportMapping](../api/ENDPOINTS.md#savelossimportmapping).
- **Authoritative tables and projections** `loss_events`, `loss_revisions`, `loss_receipts`, `loss_reversals`, `loss_recovery_estimates`, `loss_closure_decisions`, `loss_import_batches`, `loss_import_rows`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

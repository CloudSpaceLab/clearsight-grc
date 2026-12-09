# Reports, saved views and board packs

## Observed workflow

The ten perspectives include Executive, Locations, Drivers, KRI, Assurance, Dependencies, Quality, Library, Loss operations and Responses. Edits stay pending until Apply and can Revert; outputs using an edited mismatch are blocked. Saved live settings differ from captured commentary/decisions and frozen packs. Read/export/publish and copy to Documents have distinct source and permission checks. Print temporarily opens reporting disclosures.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F72 reports](../discovery/INTERACTION_MAP.md#reports) · Switch among 10 perspectives, inspect charts and source tables, apply filters, export, save or start pack | Query and export permitted applied populations and persist saved views |
| [F73 report-builder](../discovery/INTERACTION_MAP.md#report-builder) · Review captured sections, add commentary/decisions, save or publish | Persist draft and freeze authorized snapshot atomically on publish |
| [F74 report-pack](../discovery/INTERACTION_MAP.md#report-pack) · Inspect published pack and use authorized export, print or file-copy commands | Read immutable captured content with independent access/export rights |

## Source and test evidence

- Runtime [insights.js](../../../clearsight-v2.15/assets/insights.js), [board-reports.js](../../../clearsight-v2.15/assets/board-reports.js), [scoped-analytics.js](../../../clearsight-v2.15/assets/scoped-analytics.js), [assessment-reporting.js](../../../clearsight-v2.15/assets/assessment-reporting.js), [loss-reporting.js](../../../clearsight-v2.15/assets/loss-reporting.js), [premium-reporting.js](../../../clearsight-v2.15/assets/premium-reporting.js).
- Presentation [insights.css](../../../clearsight-v2.15/assets/insights.css), [board-reports.css](../../../clearsight-v2.15/assets/board-reports.css), [scoped-analytics.css](../../../clearsight-v2.15/assets/scoped-analytics.css), [assessment-reporting.css](../../../clearsight-v2.15/assets/assessment-reporting.css), [loss-reporting.css](../../../clearsight-v2.15/assets/loss-reporting.css), [premium-reporting.css](../../../clearsight-v2.15/assets/premium-reporting.css).
- Source notes [BOARD_REPORTS_V28.md](../../../clearsight-v2.15/docs/BOARD_REPORTS_V28.md), [REPORT_FILTERS_V215.md](../../../clearsight-v2.15/docs/REPORT_FILTERS_V215.md), [PREMIUM_REPORTING_V213.md](../../../clearsight-v2.15/docs/PREMIUM_REPORTING_V213.md), [SCOPED_ANALYTICS_V212.md](../../../clearsight-v2.15/docs/SCOPED_ANALYTICS_V212.md).
- Board report models. [board_reports_v28_model_checks.js](../../../clearsight-v2.15/tests/board_reports_v28_model_checks.js)
- Complete reporting populations and portable scope. [scoped_analytics_v212_checks.js](../../../clearsight-v2.15/tests/scoped_analytics_v212_checks.js)
- Reporting presentation and reversible print disclosures. [premium_reporting_v213_checks.js](../../../clearsight-v2.15/tests/premium_reporting_v213_checks.js)
- Applied reporting filters and precise recovery. [report_filters_v215_checks.js](../../../clearsight-v2.15/tests/report_filters_v215_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/report-views`, `/report-drafts`, `/report-packs`, `/report-packs/{id}/publish`, `/report-packs/{id}/exports`. Final schemas and methods follow later contracts.
- **Candidate records** Saved view, filter snapshot, reporting cohort, commentary, decision, immutable report pack.
- **Validation and authorization** Validate full population rights, period, currency and applied filters, captured sources, drafting authority and separate export/publication rights. Published content remains frozen.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O10](../discovery/OPEN_QUESTIONS.md#o10)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [readReportAnalytics](../api/ENDPOINTS.md#readreportanalytics), [exportReportAnalytics](../api/ENDPOINTS.md#exportreportanalytics), [listSavedViews](../api/ENDPOINTS.md#listsavedviews), [saveReportView](../api/ENDPOINTS.md#savereportview), [listReportPacks](../api/ENDPOINTS.md#listreportpacks), [createReportPack](../api/ENDPOINTS.md#createreportpack), [readReportPack](../api/ENDPOINTS.md#readreportpack), [saveReportPack](../api/ENDPOINTS.md#savereportpack), [publishReportPack](../api/ENDPOINTS.md#publishreportpack), [exportReportPack](../api/ENDPOINTS.md#exportreportpack), [copyPackToDocuments](../api/ENDPOINTS.md#copypacktodocuments).
- **Authoritative tables and projections** `saved_report_views`, `report_snapshots`, `report_snapshot_sources`, `report_snapshot_scopes`, `report_packs`, `report_decision_items`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

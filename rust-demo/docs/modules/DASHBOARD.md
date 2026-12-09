# Organization overview and insights

## Observed workflow

Overview compares authorized branches/units and exposes risks, approved KRI coverage, loss concentration, deadlines and target boundaries. A bank-wide assessment remains context when looking at a branch. Loss period, snapshot date and KRI reporting cycle are separate. Drill-through shows contributing records, not an invented distribution of outcomes.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F03 home](../discovery/INTERACTION_MAP.md#home) · Change scope and period, inspect metrics and open source drill-downs | Calculate authorized overview, work and risk/compliance indicators using published/current data |
| [F04 insight-detail](../discovery/INTERACTION_MAP.md#insight-detail) · Open driver, location or exception detail and its source; export where offered | Resolve permitted cohort and exact contributing records |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [experience.js](../../../clearsight-v2.15/assets/experience.js), [insights.js](../../../clearsight-v2.15/assets/insights.js), [scoped-analytics.js](../../../clearsight-v2.15/assets/scoped-analytics.js), [premium-reporting.js](../../../clearsight-v2.15/assets/premium-reporting.js).
- Presentation [experience.css](../../../clearsight-v2.15/assets/experience.css), [insights.css](../../../clearsight-v2.15/assets/insights.css), [scoped-analytics.css](../../../clearsight-v2.15/assets/scoped-analytics.css), [premium-reporting.css](../../../clearsight-v2.15/assets/premium-reporting.css).
- Source notes [SCOPED_ANALYTICS_V212.md](../../../clearsight-v2.15/docs/SCOPED_ANALYTICS_V212.md), [REPORT_FILTERS_V215.md](../../../clearsight-v2.15/docs/REPORT_FILTERS_V215.md).
- Complete reporting populations and portable scope. [scoped_analytics_v212_checks.js](../../../clearsight-v2.15/tests/scoped_analytics_v212_checks.js)
- Reporting presentation and reversible print disclosures. [premium_reporting_v213_checks.js](../../../clearsight-v2.15/tests/premium_reporting_v213_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/analytics/overview`, `/analytics/insights`. Final schemas and methods follow later contracts.
- **Candidate records** Scoped aggregate projection, typed source reference.
- **Validation and authorization** Validate hierarchy, independent clocks, metric definition and complete represented population. Suppress unavailable or restricted source facts.

## Unresolved decisions

- [O02](../discovery/OPEN_QUESTIONS.md#o02)
- [O10](../discovery/OPEN_QUESTIONS.md#o10)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [readDashboard](../api/ENDPOINTS.md#readdashboard), [readInsightDetail](../api/ENDPOINTS.md#readinsightdetail), [exportInsightDetail](../api/ENDPOINTS.md#exportinsightdetail).
- **Authoritative tables and projections** `subjects`, `subject_scopes`, `subject_revisions`, `report_snapshot_scopes`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

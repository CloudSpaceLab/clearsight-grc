# Named assessment responses and independent review

## Observed workflow

Program, target, named respondent and exact binding identify the response. Save/submit are distinct. Submission pins answers and document links. Review decisions and return/correction cycles preserve prior content. Local fixture migrations preserve legacy unattributed information separately. The accountability view reports on named work and opens exact versions.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F13 assessment](../discovery/INTERACTION_MAP.md#assessment) · Open named response, answer, link supporting documents, save and submit | Load exact named assignment and persist draft/submission without editing past cycles |
| [F14 assessment-history](../discovery/INTERACTION_MAP.md#assessment-history) · Filter respondents/state, open exact response and export history | Query versioned cycles/submissions and export filtered authorized rows |
| [F15 assessment-review](../discovery/INTERACTION_MAP.md#assessment-review) · Review submitted answer set and document versions; approve, return or challenge where offered | Validate exact submission transition and record independent decision/new correction cycle |
| [F16 assessment-insights](../discovery/INTERACTION_MAP.md#assessment-insights) · Open response accountability and filter, apply/revert, drill in, export or prepare pack | Compute applied response cohort and preserve filter/snapshot context |

## Source and test evidence

- Runtime [assessment-tracking.js](../../../clearsight-v2.15/assets/assessment-tracking.js), [assessment-reporting.js](../../../clearsight-v2.15/assets/assessment-reporting.js), [assurance-interactions.js](../../../clearsight-v2.15/assets/assurance-interactions.js), [forms.js](../../../clearsight-v2.15/assets/forms.js), [documents-unified.js](../../../clearsight-v2.15/assets/documents-unified.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js).
- Presentation [assessment-tracking.css](../../../clearsight-v2.15/assets/assessment-tracking.css), [assessment-reporting.css](../../../clearsight-v2.15/assets/assessment-reporting.css), [assurance-interactions.css](../../../clearsight-v2.15/assets/assurance-interactions.css), [forms.css](../../../clearsight-v2.15/assets/forms.css), [documents-unified.css](../../../clearsight-v2.15/assets/documents-unified.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css).
- Source notes [ASSESSMENT_TRACKING_V210.md](../../../clearsight-v2.15/docs/ASSESSMENT_TRACKING_V210.md), [REPORT_FILTERS_V215.md](../../../clearsight-v2.15/docs/REPORT_FILTERS_V215.md).
- Named assessment identity, history and review. [assessment_v210_checks.js](../../../clearsight-v2.15/tests/assessment_v210_checks.js)
- Independent V2.10 crossflow/reporting under V2.11. [v210_crossflow_checks.js](../../../clearsight-v2.15/tests/v210_crossflow_checks.js)
- Assurance, Documents and vendor interactions. [assurance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/assurance_interactions_v211_checks.js)
- Applied reporting filters and precise recovery. [report_filters_v215_checks.js](../../../clearsight-v2.15/tests/report_filters_v215_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/assessment-assignments`, `/assessment-assignments/{id}/cycles`, `/assessment-submissions/{id}/decisions`, `/analytics/responses`. Final schemas and methods follow later contracts.
- **Candidate records** Assignment, cycle, draft, immutable submission, evidence link, decision.
- **Validation and authorization** Require named respondent, verified current cycle, valid visible answers and exact reviewed evidence. Independent named reviewer must differ from submitter. Returned cycle keeps previous response immutable.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O05](../discovery/OPEN_QUESTIONS.md#o05)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listAssignments](../api/ENDPOINTS.md#listassignments), [createAssignment](../api/ENDPOINTS.md#createassignment), [readAssignment](../api/ENDPOINTS.md#readassignment), [updateAssignment](../api/ENDPOINTS.md#updateassignment), [listCycles](../api/ENDPOINTS.md#listcycles), [startCycle](../api/ENDPOINTS.md#startcycle), [readCycle](../api/ENDPOINTS.md#readcycle), [saveCycle](../api/ENDPOINTS.md#savecycle), [submitCycle](../api/ENDPOINTS.md#submitcycle), [readSubmission](../api/ENDPOINTS.md#readsubmission), [decideSubmission](../api/ENDPOINTS.md#decidesubmission), [exportAssessments](../api/ENDPOINTS.md#exportassessments), [readAssessmentInsights](../api/ENDPOINTS.md#readassessmentinsights), [exportAssessmentInsights](../api/ENDPOINTS.md#exportassessmentinsights).
- **Authoritative tables and projections** `assessment_assignments`, `assessment_cycles`, `assessment_submissions`, `assessment_reviews`, `requirement_evaluations`, `response_observations`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

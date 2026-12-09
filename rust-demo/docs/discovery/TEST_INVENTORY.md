# Test inventory

Phase 1 reran the authoritative release runner with Python 3 and Node v25.4.0 on a temporary copy. **470 model/workflow and 126 route/action checks passed.** Compilation passed for 43 JS modules and two standalone script blocks, with 6,400 linked asset references checked. The route suite covers 79 entry routes, 10 report perspectives, 25 interaction variants, 10 role entries and two explicitly blocked boundaries.

| Current suite | Script | Result file | Pass / fail |
| --- | --- | --- | --- |
| Branch KRI source model | [tests/kri_v28_checks.js](../../../clearsight-v2.15/tests/kri_v28_checks.js) | [tests/kri-v28-results.json](../../../clearsight-v2.15/tests/kri-v28-results.json) | 11 / 0 |
| KRI review and action history | [tests/kri_review_v28_checks.js](../../../clearsight-v2.15/tests/kri_review_v28_checks.js) | [tests/kri-review-v28-results.json](../../../clearsight-v2.15/tests/kri-review-v28-results.json) | 7 / 0 |
| Roles, access and escalation model | [tests/governance_v28_checks.js](../../../clearsight-v2.15/tests/governance_v28_checks.js) | [tests/governance-v28-results.json](../../../clearsight-v2.15/tests/governance-v28-results.json) | 14 / 0 |
| Detailed Inbox model | [tests/inbox_v28_model_checks.js](../../../clearsight-v2.15/tests/inbox_v28_model_checks.js) | [tests/inbox-v28-model-results.json](../../../clearsight-v2.15/tests/inbox-v28-model-results.json) | 17 / 0 |
| Board report models | [tests/board_reports_v28_model_checks.js](../../../clearsight-v2.15/tests/board_reports_v28_model_checks.js) | [tests/board-reports-v28-model-results.json](../../../clearsight-v2.15/tests/board-reports-v28-model-results.json) | 11 / 0 |
| Loss capture and worksheet import | [tests/loss_v29_checks.js](../../../clearsight-v2.15/tests/loss_v29_checks.js) | [tests/loss-v29-results.json](../../../clearsight-v2.15/tests/loss-v29-results.json) | 12 / 0 |
| Independent loss edge review | [tests/loss_edge_review_v29_checks.js](../../../clearsight-v2.15/tests/loss_edge_review_v29_checks.js) | [tests/loss-edge-review-v29-results.json](../../../clearsight-v2.15/tests/loss-edge-review-v29-results.json) | 10 / 0 |
| Controls, RCSA, vendor lifecycle and risk editing | [tests/workflow_v29_checks.js](../../../clearsight-v2.15/tests/workflow_v29_checks.js) | [tests/workflow-v29-results.json](../../../clearsight-v2.15/tests/workflow-v29-results.json) | 14 / 0 |
| Forms, Documents, privacy, Work and source handoffs | [tests/flow_v29_checks.js](../../../clearsight-v2.15/tests/flow_v29_checks.js) | [tests/flow-v29-results.json](../../../clearsight-v2.15/tests/flow-v29-results.json) | 25 / 0 |
| Loss reporting and captured context | [tests/loss_reports_v29_checks.js](../../../clearsight-v2.15/tests/loss_reports_v29_checks.js) | [tests/loss-reports-v29-results.json](../../../clearsight-v2.15/tests/loss-reports-v29-results.json) | 18 / 0 |
| Named assessment identity, history and review | [tests/assessment_v210_checks.js](../../../clearsight-v2.15/tests/assessment_v210_checks.js) | [tests/assessment-v210-results.json](../../../clearsight-v2.15/tests/assessment-v210-results.json) | 22 / 0 |
| Unified Documents and contextual decisions | [tests/documents_v210_checks.js](../../../clearsight-v2.15/tests/documents_v210_checks.js) | [tests/documents-v210-results.json](../../../clearsight-v2.15/tests/documents-v210-results.json) | 12 / 0 |
| Vendor intake through reviewed activation | [tests/vendor_onboarding_v210_checks.js](../../../clearsight-v2.15/tests/vendor_onboarding_v210_checks.js) | [tests/vendor-onboarding-v210-results.json](../../../clearsight-v2.15/tests/vendor-onboarding-v210-results.json) | 15 / 0 |
| Independent V2.10 crossflow/reporting under V2.11 | [tests/v210_crossflow_checks.js](../../../clearsight-v2.15/tests/v210_crossflow_checks.js) | [tests/v210-crossflow-results.json](../../../clearsight-v2.15/tests/v210-crossflow-results.json) | 16 / 0 |
| Shared save, recovery, search and correction interactions | [tests/interaction_core_v211_checks.js](../../../clearsight-v2.15/tests/interaction_core_v211_checks.js) | [tests/interaction-core-v211-results.json](../../../clearsight-v2.15/tests/interaction-core-v211-results.json) | 15 / 0 |
| Assurance, Documents and vendor interactions | [tests/assurance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/assurance_interactions_v211_checks.js) | [tests/assurance-interactions-v211-results.json](../../../clearsight-v2.15/tests/assurance-interactions-v211-results.json) | 17 / 0 |
| Governance, queues and file approval interactions | [tests/governance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/governance_interactions_v211_checks.js) | [tests/governance-interactions-v211-results.json](../../../clearsight-v2.15/tests/governance-interactions-v211-results.json) | 19 / 0 |
| KRI, loss, RCSA, control and report interactions | [tests/operations_interactions_v211_checks.js](../../../clearsight-v2.15/tests/operations_interactions_v211_checks.js) | [tests/operations-interactions-v211-results.json](../../../clearsight-v2.15/tests/operations-interactions-v211-results.json) | 16 / 0 |
| Privacy and local monitoring interactions | [tests/privacy_interactions_v211_checks.js](../../../clearsight-v2.15/tests/privacy_interactions_v211_checks.js) | [tests/privacy-interactions-v211-results.json](../../../clearsight-v2.15/tests/privacy-interactions-v211-results.json) | 10 / 0 |
| Role-aware workspace and actual scoped actor | [tests/role_experience_v212_checks.js](../../../clearsight-v2.15/tests/role_experience_v212_checks.js) | [tests/role-experience-v212-results.json](../../../clearsight-v2.15/tests/role-experience-v212-results.json) | 20 / 0 |
| Complete reporting populations and portable scope | [tests/scoped_analytics_v212_checks.js](../../../clearsight-v2.15/tests/scoped_analytics_v212_checks.js) | [tests/scoped-analytics-v212-results.json](../../../clearsight-v2.15/tests/scoped-analytics-v212-results.json) | 24 / 0 |
| Document preview, lifecycle and external capture | [tests/document_management_v212_checks.js](../../../clearsight-v2.15/tests/document_management_v212_checks.js) | [tests/document-management-v212-results.json](../../../clearsight-v2.15/tests/document-management-v212-results.json) | 23 / 0 |
| Isolated external assessment protocol and reviewed handoff | [tests/external_assessments_v212_checks.js](../../../clearsight-v2.15/tests/external_assessments_v212_checks.js) | [tests/external-assessments-v212-results.json](../../../clearsight-v2.15/tests/external-assessments-v212-results.json) | 32 / 0 |
| Display preferences without draft or scope loss | [tests/premium_foundation_v213_checks.js](../../../clearsight-v2.15/tests/premium_foundation_v213_checks.js) | [tests/premium-foundation-v213-results.json](../../../clearsight-v2.15/tests/premium-foundation-v213-results.json) | 8 / 0 |
| Reporting presentation and reversible print disclosures | [tests/premium_reporting_v213_checks.js](../../../clearsight-v2.15/tests/premium_reporting_v213_checks.js) | [tests/premium-reporting-v213-results.json](../../../clearsight-v2.15/tests/premium-reporting-v213-results.json) | 8 / 0 |
| Workspace queue and governance presentation preservation | [tests/premium_workspaces_v213_checks.js](../../../clearsight-v2.15/tests/premium_workspaces_v213_checks.js) | [tests/premium-workspaces-v213-results.json](../../../clearsight-v2.15/tests/premium-workspaces-v213-results.json) | 9 / 0 |
| Form reading and isolated recipient presentation preservation | [tests/premium_forms_v213_checks.js](../../../clearsight-v2.15/tests/premium_forms_v213_checks.js) | [tests/premium-forms-v213-results.json](../../../clearsight-v2.15/tests/premium-forms-v213-results.json) | 6 / 0 |
| Framework/program/editor presentation preservation | [tests/premium_programs_v214_checks.js](../../../clearsight-v2.15/tests/premium_programs_v214_checks.js) | [tests/premium-programs-v214-results.json](../../../clearsight-v2.15/tests/premium-programs-v214-results.json) | 3 / 0 |
| Risk/control/register source presentation preservation | [tests/premium_risk_v214_checks.js](../../../clearsight-v2.15/tests/premium_risk_v214_checks.js) | [tests/premium-risk-v214-results.json](../../../clearsight-v2.15/tests/premium-risk-v214-results.json) | 8 / 0 |
| Privacy and monitoring presentation preservation | [tests/premium_privacy_v214_checks.js](../../../clearsight-v2.15/tests/premium_privacy_v214_checks.js) | [tests/premium-privacy-v214-results.json](../../../clearsight-v2.15/tests/premium-privacy-v214-results.json) | 7 / 0 |
| Search, drawer and shared utility interactions | [tests/premium_utilities_v214_checks.js](../../../clearsight-v2.15/tests/premium_utilities_v214_checks.js) | [tests/premium-utilities-v214-results.json](../../../clearsight-v2.15/tests/premium-utilities-v214-results.json) | 11 / 0 |
| Document filter continuity and bounded version comparison | [tests/document_navigation_v215_checks.js](../../../clearsight-v2.15/tests/document_navigation_v215_checks.js) | [tests/document-navigation-v215-results.json](../../../clearsight-v2.15/tests/document-navigation-v215-results.json) | 7 / 0 |
| Inbox refinements and work return continuity | [tests/queue_continuity_v215_checks.js](../../../clearsight-v2.15/tests/queue_continuity_v215_checks.js) | [tests/queue-continuity-v215-results.json](../../../clearsight-v2.15/tests/queue-continuity-v215-results.json) | 6 / 0 |
| Applied reporting filters and precise recovery | [tests/report_filters_v215_checks.js](../../../clearsight-v2.15/tests/report_filters_v215_checks.js) | [tests/report-filters-v215-results.json](../../../clearsight-v2.15/tests/report-filters-v215-results.json) | 7 / 0 |
| Navigation, modal and keyboard continuity | [tests/navigation_continuity_v215_checks.js](../../../clearsight-v2.15/tests/navigation_continuity_v215_checks.js) | [tests/navigation-continuity-v215-results.json](../../../clearsight-v2.15/tests/navigation-continuity-v215-results.json) | 10 / 0 |
| V2.15 routes, role entry and action wiring | [tests/routes_v215_checks.js](../../../clearsight-v2.15/tests/routes_v215_checks.js) | [tests/routes-v215-results.json](../../../clearsight-v2.15/tests/routes-v215-results.json) | 126 / 0 |

## Additional scripts

| Script | Role |
| --- | --- |
| [tests/audit_copilot_checks.py](../../../clearsight-v2.15/tests/audit_copilot_checks.py) | Historical browser/audit or capture script |
| [tests/board_reports_v28_checks.py](../../../clearsight-v2.15/tests/board_reports_v28_checks.py) | Historical browser/audit or capture script |
| [tests/capture_v27.py](../../../clearsight-v2.15/tests/capture_v27.py) | Historical browser/audit or capture script |
| [tests/core_regression.py](../../../clearsight-v2.15/tests/core_regression.py) | Historical browser/audit or capture script |
| [tests/documents_checks.py](../../../clearsight-v2.15/tests/documents_checks.py) | Historical browser/audit or capture script |
| [tests/experience_regression.py](../../../clearsight-v2.15/tests/experience_regression.py) | Historical browser/audit or capture script |
| [tests/history/assurance_interactions_v211_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/assurance_interactions_v211_checks.pre_v212.js) | Archived source fixture |
| [tests/history/documents_v210_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/documents_v210_checks.pre_v212.js) | Archived source fixture |
| [tests/history/flow_v29_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/flow_v29_checks.pre_v212.js) | Archived source fixture |
| [tests/history/interaction_core_v211_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/interaction_core_v211_checks.pre_v212.js) | Archived source fixture |
| [tests/history/kri_v28_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/kri_v28_checks.pre_v212.js) | Archived source fixture |
| [tests/history/loss_reports_v29_checks.pre_v211.js](../../../clearsight-v2.15/tests/history/loss_reports_v29_checks.pre_v211.js) | Archived source fixture |
| [tests/history/loss_reports_v29_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/loss_reports_v29_checks.pre_v212.js) | Archived source fixture |
| [tests/history/operations_interactions_v211_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/operations_interactions_v211_checks.pre_v212.js) | Archived source fixture |
| [tests/history/premium_foundation_v213_checks.pre_v214.js](../../../clearsight-v2.15/tests/history/premium_foundation_v213_checks.pre_v214.js) | Archived source fixture |
| [tests/history/premium_foundation_v213_checks.pre_v215.js](../../../clearsight-v2.15/tests/history/premium_foundation_v213_checks.pre_v215.js) | Archived source fixture |
| [tests/history/premium_workspaces_v213_checks.pre_v215.js](../../../clearsight-v2.15/tests/history/premium_workspaces_v213_checks.pre_v215.js) | Archived source fixture |
| [tests/history/v210_crossflow_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/v210_crossflow_checks.pre_v212.js) | Archived source fixture |
| [tests/history/workflow_v29_checks.pre_v210.js](../../../clearsight-v2.15/tests/history/workflow_v29_checks.pre_v210.js) | Archived source fixture |
| [tests/history/workflow_v29_checks.pre_v212.js](../../../clearsight-v2.15/tests/history/workflow_v29_checks.pre_v212.js) | Archived source fixture |
| [tests/inbox_v28_checks.py](../../../clearsight-v2.15/tests/inbox_v28_checks.py) | Historical browser/audit or capture script |
| [tests/insights_checks.py](../../../clearsight-v2.15/tests/insights_checks.py) | Historical browser/audit or capture script |
| [tests/journey_checks.py](../../../clearsight-v2.15/tests/journey_checks.py) | Historical browser/audit or capture script |
| [tests/routes_v210_checks.js](../../../clearsight-v2.15/tests/routes_v210_checks.js) | Historical route suite |
| [tests/routes_v211_checks.js](../../../clearsight-v2.15/tests/routes_v211_checks.js) | Historical route suite |
| [tests/routes_v212_checks.js](../../../clearsight-v2.15/tests/routes_v212_checks.js) | Historical route suite |
| [tests/routes_v213_checks.js](../../../clearsight-v2.15/tests/routes_v213_checks.js) | Historical route suite |
| [tests/routes_v214_checks.js](../../../clearsight-v2.15/tests/routes_v214_checks.js) | Historical route suite |
| [tests/routes_v28_checks.js](../../../clearsight-v2.15/tests/routes_v28_checks.js) | Historical route suite |
| [tests/routes_v29_checks.js](../../../clearsight-v2.15/tests/routes_v29_checks.js) | Historical route suite |
| [tests/run_release_checks.py](../../../clearsight-v2.15/tests/run_release_checks.py) | Current orchestration |
| [tests/runtime_harness.js](../../../clearsight-v2.15/tests/runtime_harness.js) | Current substituted runtime |

[Named scenario index](evidence/TEST_SCENARIOS.jsonl) includes the rerun and supplied historical or auxiliary result cases. All test result artifacts and historical summaries are in the [file inventory](FILE_INVENTORY.md). Native rendering, focus/history, accessibility, real storage and file IO, recipient behavior and print were outside this run. Phase 2 needs a Playwright baseline. Backend unit, MySQL integration, cross-scope authorization, restart, rollback and concurrency coverage belong to implementation phases.

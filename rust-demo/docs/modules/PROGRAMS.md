# Compliance programs and requirement evaluation

## Observed workflow

Program tabs expose target selection, posture, requirements, named assessments, Documents, monitoring and local activity. Requirement-level review derives from an exact submitted response and accepted evidence where required. A program record carries the original target boundary. Accepted questionnaire readiness does not automatically satisfy a requirement.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F07 programs](../discovery/INTERACTION_MAP.md#programs) · Search/filter program catalog and open a program | List authorized programs and derived posture |
| [F08 program](../discovery/INTERACTION_MAP.md#program) · Switch target and overview/requirements/assessments/documents/monitoring/activity tabs | Load program, target, outcomes, named assignments and audit. Apply authorized source commands |
| [F09 requirement-review](../discovery/INTERACTION_MAP.md#requirement-review) · Inspect answers and document provenance; record requirement decision/rationale | Resolve exact submitted source and persist independent evaluation |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [forms.js](../../../clearsight-v2.15/assets/forms.js), [assessment-tracking.js](../../../clearsight-v2.15/assets/assessment-tracking.js), [documents.js](../../../clearsight-v2.15/assets/documents.js), [assurance-interactions.js](../../../clearsight-v2.15/assets/assurance-interactions.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [premium-programs.js](../../../clearsight-v2.15/assets/premium-programs.js).
- Presentation [forms.css](../../../clearsight-v2.15/assets/forms.css), [assessment-tracking.css](../../../clearsight-v2.15/assets/assessment-tracking.css), [documents.css](../../../clearsight-v2.15/assets/documents.css), [assurance-interactions.css](../../../clearsight-v2.15/assets/assurance-interactions.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [premium-programs.css](../../../clearsight-v2.15/assets/premium-programs.css).
- Source notes [ASSESSMENT_TRACKING_V210.md](../../../clearsight-v2.15/docs/ASSESSMENT_TRACKING_V210.md), [SCOPED_ANALYTICS_V212.md](../../../clearsight-v2.15/docs/SCOPED_ANALYTICS_V212.md).
- Named assessment identity, history and review. [assessment_v210_checks.js](../../../clearsight-v2.15/tests/assessment_v210_checks.js)
- Assurance, Documents and vendor interactions. [assurance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/assurance_interactions_v211_checks.js)
- Independent V2.10 crossflow/reporting under V2.11. [v210_crossflow_checks.js](../../../clearsight-v2.15/tests/v210_crossflow_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/programs`, `/programs/{id}/targets`, `/programs/{id}/requirement-decisions`. Final schemas and methods follow later contracts.
- **Candidate records** Program, target boundary, requirement evaluation, reviewer assignment.
- **Validation and authorization** Ensure requirement belongs to target/edition and review uses current exact source, documents and independent assigned reviewer. Only accepted outcomes drive posture.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O04](../discovery/OPEN_QUESTIONS.md#o04)
- [O05](../discovery/OPEN_QUESTIONS.md#o05)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listPrograms](../api/ENDPOINTS.md#listprograms), [readProgram](../api/ENDPOINTS.md#readprogram), [listProgramRequirements](../api/ENDPOINTS.md#listprogramrequirements), [readRequirementReview](../api/ENDPOINTS.md#readrequirementreview), [decideRequirement](../api/ENDPOINTS.md#deciderequirement), [exportPrograms](../api/ENDPOINTS.md#exportprograms).
- **Authoritative tables and projections** `programs`, `program_targets`, `program_requirements`, `program_question_policies`, `requirement_evaluations`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

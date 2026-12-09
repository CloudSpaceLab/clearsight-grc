# Framework library and adoption

## Observed workflow

Illustrative framework seed packs share requirement and question identities. Adoption guides name, scope/target, applicability and tailoring, then data quality/monitoring, people and publication. A rationale accompanies exclusions. Published programs reference source editions and keep overrides separate. Data freshness and source execution are separate.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F05 frameworks](../discovery/INTERACTION_MAP.md#frameworks) · Select framework, browse requirements and mapped questions, start or resume adoption | Read immutable framework editions and load/create permitted draft |
| [F06 adopt](../discovery/INTERACTION_MAP.md#adopt) · Step through requirements, tailoring/applicability, quality rules, people and publish | Persist draft, validate and atomically create scoped program from exact edition |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [forms.js](../../../clearsight-v2.15/assets/forms.js), [assurance-interactions.js](../../../clearsight-v2.15/assets/assurance-interactions.js), [experience.js](../../../clearsight-v2.15/assets/experience.js), [premium-programs.js](../../../clearsight-v2.15/assets/premium-programs.js).
- Presentation [forms.css](../../../clearsight-v2.15/assets/forms.css), [assurance-interactions.css](../../../clearsight-v2.15/assets/assurance-interactions.css), [experience.css](../../../clearsight-v2.15/assets/experience.css), [premium-programs.css](../../../clearsight-v2.15/assets/premium-programs.css).
- Source notes [PREMIUM_PROGRAMS_V214.md](../../../clearsight-v2.15/docs/PREMIUM_PROGRAMS_V214.md), [ASSURANCE_UX_V211.md](../../../clearsight-v2.15/docs/ASSURANCE_UX_V211.md).
- Assurance, Documents and vendor interactions. [assurance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/assurance_interactions_v211_checks.js)
- Framework/program/editor presentation preservation. [premium_programs_v214_checks.js](../../../clearsight-v2.15/tests/premium_programs_v214_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/frameworks`, `/adoption-drafts`, `/adoption-drafts/{id}/publish`. Final schemas and methods follow later contracts.
- **Candidate records** Framework edition, requirement, smart question, adoption draft, applicability, tailoring, monitoring policy.
- **Validation and authorization** Preserve canonical text, version and requirement-question mapping. Require name, targets, applicable requirements, exclusion rationales, accountable people, valid policies and in-scope publication.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O04](../discovery/OPEN_QUESTIONS.md#o04)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listFrameworks](../api/ENDPOINTS.md#listframeworks), [readEdition](../api/ENDPOINTS.md#readedition), [createAdoption](../api/ENDPOINTS.md#createadoption), [updateAdoption](../api/ENDPOINTS.md#updateadoption), [publishAdoption](../api/ENDPOINTS.md#publishadoption).
- **Authoritative tables and projections** `frameworks`, `framework_editions`, `requirements`, `questions`, `requirement_questions`, `programs`, `program_targets`, `program_requirements`, `program_question_policies`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

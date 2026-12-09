# Forms, smart questions and instrument builder

## Observed workflow

The editor covers human, technical and mixed instruments, rendered answer types, repeatable/fixed grids, conditions, preview, pinned versions and binding. Human requirements apply to visible fields. Optional grid emptiness is based on human fields. Fixture technical observations stay separate. A submitted answer remains on its exact definition.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F10 forms](../discovery/INTERACTION_MAP.md#forms) · Browse instruments and smart questions, preview or open builder | List authorized templates/revisions and question mappings |
| [F11 form-builder](../discovery/INTERACTION_MAP.md#form-builder) · Add/reorder/duplicate/remove fields and edit type, conditions, grid, options, validators and settings; preview/publish | Save draft revision and validate/publish immutable instrument definition |
| [F12 form-response](../discovery/INTERACTION_MAP.md#form-response) · Enter responses or grid cells; attach documents; save/submit and revisit history | Load pinned form and draft, validate human inputs and persist assignment-cycle submission |

## Source and test evidence

- Runtime [forms.js](../../../clearsight-v2.15/assets/forms.js), [experience.js](../../../clearsight-v2.15/assets/experience.js), [assessment-tracking.js](../../../clearsight-v2.15/assets/assessment-tracking.js), [assurance-interactions.js](../../../clearsight-v2.15/assets/assurance-interactions.js), [premium-forms.js](../../../clearsight-v2.15/assets/premium-forms.js), [premium-programs.js](../../../clearsight-v2.15/assets/premium-programs.js).
- Presentation [forms.css](../../../clearsight-v2.15/assets/forms.css), [experience.css](../../../clearsight-v2.15/assets/experience.css), [assessment-tracking.css](../../../clearsight-v2.15/assets/assessment-tracking.css), [assurance-interactions.css](../../../clearsight-v2.15/assets/assurance-interactions.css), [premium-forms.css](../../../clearsight-v2.15/assets/premium-forms.css), [premium-programs.css](../../../clearsight-v2.15/assets/premium-programs.css).
- Source notes [PREMIUM_FORMS_V213.md](../../../clearsight-v2.15/docs/PREMIUM_FORMS_V213.md), [ASSURANCE_UX_V211.md](../../../clearsight-v2.15/docs/ASSURANCE_UX_V211.md).
- Named assessment identity, history and review. [assessment_v210_checks.js](../../../clearsight-v2.15/tests/assessment_v210_checks.js)
- Form reading and isolated recipient presentation preservation. [premium_forms_v213_checks.js](../../../clearsight-v2.15/tests/premium_forms_v213_checks.js)
- Framework/program/editor presentation preservation. [premium_programs_v214_checks.js](../../../clearsight-v2.15/tests/premium_programs_v214_checks.js)
- Forms, Documents, privacy, Work and source handoffs. [flow_v29_checks.js](../../../clearsight-v2.15/tests/flow_v29_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/forms`, `/forms/{id}/revisions`, `/form-bindings`, `/form-responses`. Final schemas and methods follow later contracts.
- **Candidate records** Instrument, revision, field, choice, grid schema, conditional rule, binding, response, answer, observation.
- **Validation and authorization** Validate unique coherent field IDs, allowed type and mode, conditions, visible required answers, bounds, human versus technical ownership and exact published revision. Limit writes to authorized editors or named respondents.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O05](../discovery/OPEN_QUESTIONS.md#o05)
- [O11](../discovery/OPEN_QUESTIONS.md#o11)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listForms](../api/ENDPOINTS.md#listforms), [createForm](../api/ENDPOINTS.md#createform), [readForm](../api/ENDPOINTS.md#readform), [readFormRevision](../api/ENDPOINTS.md#readformrevision), [updateFormRevision](../api/ENDPOINTS.md#updateformrevision), [publishForm](../api/ENDPOINTS.md#publishform).
- **Authoritative tables and projections** `forms`, `form_revisions`, `form_heads`, `form_fields`, `assessment_assignments`, `assessment_cycles`, `response_observations`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

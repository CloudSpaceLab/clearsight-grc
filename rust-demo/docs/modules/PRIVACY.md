# Privacy register, DPIAs and cases

## Observed workflow

The register, activity wizard and version view preserve proposed versus published records. DPIA captures risk and mitigation with linked source; case intake and detail expose type, timeline, evidence, tasks, decision and deadline. Deadline rules shown in sample interactions are illustrative. Domain-specific access and review preconditions belong on sensitive objects.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F53 privacy](../discovery/INTERACTION_MAP.md#privacy) · Switch privacy overview/register/DPIA/case surfaces and filter/open records | Return authorized privacy posture, inventories and due items |
| [F54 activity](../discovery/INTERACTION_MAP.md#activity) · Inspect processing activity, history, linked DPIA and documents | Read current published entry, revisions and scoped links |
| [F55 activity-wizard](../discovery/INTERACTION_MAP.md#activity-wizard) · Register/edit activity across capture steps and prepare for review | Persist draft and validate scoped version proposal |
| [F56 activity-version](../discovery/INTERACTION_MAP.md#activity-version) · Compare exact processing version and record review outcome | Validate version/actor and preserve publication lineage |
| [F57 dpia](../discovery/INTERACTION_MAP.md#dpia) · Review impact assessment, mitigations, source and decisions | Read exact DPIA and update allowed review/mitigation state |
| [F58 dpia-wizard](../discovery/INTERACTION_MAP.md#dpia-wizard) · Capture DPIA context, risk, mitigation and approvals | Persist draft and submit validated DPIA for appropriate review |
| [F59 privacy-case](../discovery/INTERACTION_MAP.md#privacy-case) · Inspect timeline, tasks, documents, deadlines and closure/escalation actions | Persist sensitive case transitions with auditable timing and source links |
| [F60 case-intake](../discovery/INTERACTION_MAP.md#case-intake) · Capture case type, scope, details, related activity and initial due action | Validate and persist case intake and derived tasks |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [journeys.js](../../../clearsight-v2.15/assets/journeys.js), [privacy-interactions.js](../../../clearsight-v2.15/assets/privacy-interactions.js), [flow-polish.js](../../../clearsight-v2.15/assets/flow-polish.js), [premium-privacy.js](../../../clearsight-v2.15/assets/premium-privacy.js).
- Presentation [journeys.css](../../../clearsight-v2.15/assets/journeys.css), [privacy-interactions.css](../../../clearsight-v2.15/assets/privacy-interactions.css), [flow-polish.css](../../../clearsight-v2.15/assets/flow-polish.css), [premium-privacy.css](../../../clearsight-v2.15/assets/premium-privacy.css).
- Source notes [PREMIUM_PRIVACY_V214.md](../../../clearsight-v2.15/docs/PREMIUM_PRIVACY_V214.md), [SHARED_UX_V211.md](../../../clearsight-v2.15/docs/SHARED_UX_V211.md).
- Privacy and local monitoring interactions. [privacy_interactions_v211_checks.js](../../../clearsight-v2.15/tests/privacy_interactions_v211_checks.js)
- Privacy and monitoring presentation preservation. [premium_privacy_v214_checks.js](../../../clearsight-v2.15/tests/premium_privacy_v214_checks.js)
- Forms, Documents, privacy, Work and source handoffs. [flow_v29_checks.js](../../../clearsight-v2.15/tests/flow_v29_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/processing-activities`, `/processing-activities/{id}/versions`, `/dpias`, `/privacy-cases`, `/privacy-cases/{id}/decisions`. Final schemas and methods follow later contracts.
- **Candidate records** Processing activity, proposed and published version, DPIA, risk and mitigation, privacy case, timeline, evidence.
- **Validation and authorization** Validate dates, mandatory capture and workflow state, scoped sensitive data and independent attribution. Preserve published versions, distinguish illustrative timing from policy, and keep case closure gates.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O12](../discovery/OPEN_QUESTIONS.md#o12)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [readPrivacyOverview](../api/ENDPOINTS.md#readprivacyoverview), [listActivities](../api/ENDPOINTS.md#listactivities), [createActivity](../api/ENDPOINTS.md#createactivity), [readActivity](../api/ENDPOINTS.md#readactivity), [createActivityVersion](../api/ENDPOINTS.md#createactivityversion), [readActivityVersion](../api/ENDPOINTS.md#readactivityversion), [saveActivityVersion](../api/ENDPOINTS.md#saveactivityversion), [advanceActivityVersion](../api/ENDPOINTS.md#advanceactivityversion), [exportActivities](../api/ENDPOINTS.md#exportactivities), [listDpias](../api/ENDPOINTS.md#listdpias), [createDpia](../api/ENDPOINTS.md#createdpia), [readDpia](../api/ENDPOINTS.md#readdpia), [saveDpia](../api/ENDPOINTS.md#savedpia), [advanceDpia](../api/ENDPOINTS.md#advancedpia), [listPrivacyCases](../api/ENDPOINTS.md#listprivacycases), [createPrivacyCase](../api/ENDPOINTS.md#createprivacycase), [readPrivacyCase](../api/ENDPOINTS.md#readprivacycase), [savePrivacyCase](../api/ENDPOINTS.md#saveprivacycase), [advancePrivacyCase](../api/ENDPOINTS.md#advanceprivacycase), [discardPrivacyDraft](../api/ENDPOINTS.md#discardprivacydraft).
- **Authoritative tables and projections** `processing_activities`, `activity_versions`, `dpias`, `dpia_mitigations`, `privacy_cases`, `privacy_case_events`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

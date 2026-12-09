# Integrations, technical checks and data health

## Observed workflow

A local integration run produces fixture observations and execution/quality/result states. Check runs retain target, revision and timestamps. Data checks expose broken references and omitted coverage, distinguishing unlinked known loss from invalid linked ID. A failed, stale, sparse or unavailable observation cannot create a passing compliance result.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F75 integrations](../discovery/INTERACTION_MAP.md#integrations) · Inspect adapters and run permitted fixture checks/configure workflow | Return configuration and canonical run/observation status |
| [F76 check-runs](../discovery/INTERACTION_MAP.md#check-runs) · Browse technical history and open source context | Read scoped check records including failure/unavailable and timestamps |
| [F77 data-health](../discovery/INTERACTION_MAP.md#data-health) · Inspect integrity and coverage problems and export checks | Compute authorized reference integrity checks and export details |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [forms.js](../../../clearsight-v2.15/assets/forms.js), [privacy-interactions.js](../../../clearsight-v2.15/assets/privacy-interactions.js), [documents.js](../../../clearsight-v2.15/assets/documents.js), [experience.js](../../../clearsight-v2.15/assets/experience.js).
- Presentation [forms.css](../../../clearsight-v2.15/assets/forms.css), [privacy-interactions.css](../../../clearsight-v2.15/assets/privacy-interactions.css), [documents.css](../../../clearsight-v2.15/assets/documents.css), [experience.css](../../../clearsight-v2.15/assets/experience.css).
- Source notes [SHARED_UX_V211.md](../../../clearsight-v2.15/docs/SHARED_UX_V211.md), [PREMIUM_PRIVACY_V214.md](../../../clearsight-v2.15/docs/PREMIUM_PRIVACY_V214.md).
- Forms, Documents, privacy, Work and source handoffs. [flow_v29_checks.js](../../../clearsight-v2.15/tests/flow_v29_checks.js)
- Privacy and local monitoring interactions. [privacy_interactions_v211_checks.js](../../../clearsight-v2.15/tests/privacy_interactions_v211_checks.js)
- Privacy and monitoring presentation preservation. [premium_privacy_v214_checks.js](../../../clearsight-v2.15/tests/premium_privacy_v214_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/integrations`, `/check-runs`, `/data-health`. Final schemas and methods follow later contracts.
- **Candidate records** Connector configuration, check definition, execution, observation, quality issue.
- **Validation and authorization** Validate known configuration and eligible source, keep timestamps/coverage and Unknown distinct from Pass. Scope run, view and audit permissions. Demo fail/unavailable outcomes are fixtures.

## Unresolved decisions

- [O11](../discovery/OPEN_QUESTIONS.md#o11)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listIntegrations](../api/ENDPOINTS.md#listintegrations), [readIntegration](../api/ENDPOINTS.md#readintegration), [listCheckRuns](../api/ENDPOINTS.md#listcheckruns), [readCheckRun](../api/ENDPOINTS.md#readcheckrun), [createCheckRun](../api/ENDPOINTS.md#createcheckrun), [exportCheckRun](../api/ENDPOINTS.md#exportcheckrun), [readDataHealth](../api/ENDPOINTS.md#readdatahealth), [exportDataHealth](../api/ENDPOINTS.md#exportdatahealth).
- **Authoritative tables and projections** `integration_configs`, `check_definitions`, `check_runs`, `response_observations`, `data_quality_findings`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

# Escalation policy and simulation

## Observed workflow

The simulator traces triggers, severity, time basis, recipients and fallback, acknowledgement/resolution stop conditions and versioned levels. Real dispatch is absent. Simulations can export a trace and must never dispatch. Determine business calendar, timing, dedupe and source event behavior before operational scheduling.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F70 escalation-matrix](../discovery/INTERACTION_MAP.md#escalation-matrix) · Browse applicable policies, simulate timing/recipient and export trace | Read policies and compute simulation with the selected scenario |
| [F71 escalation-policy](../discovery/INTERACTION_MAP.md#escalation-policy) · Edit trigger, timing basis, stop condition, owner and ordered levels | Persist versioned policy after rule and recipient checks |

## Source and test evidence

- Runtime [governance.js](../../../clearsight-v2.15/assets/governance.js), [governance-interactions.js](../../../clearsight-v2.15/assets/governance-interactions.js), [inbox.js](../../../clearsight-v2.15/assets/inbox.js), [records.js](../../../clearsight-v2.15/assets/records.js).
- Presentation [governance.css](../../../clearsight-v2.15/assets/governance.css), [governance-interactions.css](../../../clearsight-v2.15/assets/governance-interactions.css), [inbox.css](../../../clearsight-v2.15/assets/inbox.css).
- Source notes [GOVERNANCE_V28.md](../../../clearsight-v2.15/docs/GOVERNANCE_V28.md), [GOVERNANCE_UX_V211.md](../../../clearsight-v2.15/docs/GOVERNANCE_UX_V211.md).
- Roles, access and escalation model. [governance_v28_checks.js](../../../clearsight-v2.15/tests/governance_v28_checks.js)
- Governance, queues and file approval interactions. [governance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/governance_interactions_v211_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/escalation-policies`, `/escalation-simulations`, `/escalation-events`. Final schemas and methods follow later contracts.
- **Candidate records** Versioned policy, trigger, level, target and fallback, simulation, scheduled event.
- **Validation and authorization** Validate ordered 1–6 levels, accountable owner, scope, active/clock/stop rules and fallback. Simulation emits no delivery. Require management capability for policy changes.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O13](../discovery/OPEN_QUESTIONS.md#o13)

## Observed trigger values

The trigger catalog contains KRI threshold breach, quality defect, expired document, approaching deadline, passed deadline and overdue approval. The rule editor adds severity, scope, owner, time basis, stop condition and escalation recipients. [governance.js](../../../clearsight-v2.15/assets/governance.js)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listEscalationPolicies](../api/ENDPOINTS.md#listescalationpolicies), [createEscalationPolicy](../api/ENDPOINTS.md#createescalationpolicy), [readEscalationPolicy](../api/ENDPOINTS.md#readescalationpolicy), [saveEscalationPolicy](../api/ENDPOINTS.md#saveescalationpolicy), [publishEscalationPolicy](../api/ENDPOINTS.md#publishescalationpolicy), [simulateEscalation](../api/ENDPOINTS.md#simulateescalation), [discardEscalationDraft](../api/ENDPOINTS.md#discardescalationdraft).
- **Authoritative tables and projections** `escalation_policies`, `escalation_policy_revisions`, `escalation_levels`, `escalation_events`, `escalation_occurrences`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

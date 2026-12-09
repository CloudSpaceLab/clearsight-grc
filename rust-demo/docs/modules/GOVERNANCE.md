# Roles, permissions and access review

## Observed workflow

Seed role names are Workspace administrator, Branch risk contributor, Independent risk reviewer, Chief risk officer, Board observer and Internal audit. Known people and location-based dated assignments, direct allow/deny, comparison and proposed change review determine access. Modules are programs, kri, risks, documents, vendors, reports, access and escalation. Each has view, edit, submit, approve, export and manage. Unknown scope and unset grants are denied. Actual source policy remains authoritative over displayed role.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F66 roles](../discovery/INTERACTION_MAP.md#roles) · Browse/compare roles and inspect capability matrix or start new role | Return scoped role catalog and permitted draft configuration |
| [F67 role-detail](../discovery/INTERACTION_MAP.md#role-detail) · Edit eligible permissions/scope and submit role change | Validate definitions, inheritance/date scope and separation-of-duties before proposal |
| [F68 access-review](../discovery/INTERACTION_MAP.md#access-review) · Review people/assignments/direct rules; simulate effective access and perform eligible access actions | Query policy and evaluate dated effective access. Persist authorized assignment/direct-rule workflow |
| [F69 role-change-review](../discovery/INTERACTION_MAP.md#role-change-review) · Inspect proposed difference and make independent change decision | Verify proposal revision, eligibility and maker/checker; persist active version and audit |

## Source and test evidence

- Runtime [governance.js](../../../clearsight-v2.15/assets/governance.js), [governance-interactions.js](../../../clearsight-v2.15/assets/governance-interactions.js), [records.js](../../../clearsight-v2.15/assets/records.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [premium-workspaces.js](../../../clearsight-v2.15/assets/premium-workspaces.js).
- Presentation [governance.css](../../../clearsight-v2.15/assets/governance.css), [governance-interactions.css](../../../clearsight-v2.15/assets/governance-interactions.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [premium-workspaces.css](../../../clearsight-v2.15/assets/premium-workspaces.css).
- Source notes [GOVERNANCE_V28.md](../../../clearsight-v2.15/docs/GOVERNANCE_V28.md), [ROLE_EXPERIENCE_V212.md](../../../clearsight-v2.15/docs/ROLE_EXPERIENCE_V212.md), [GOVERNANCE_UX_V211.md](../../../clearsight-v2.15/docs/GOVERNANCE_UX_V211.md).
- Roles, access and escalation model. [governance_v28_checks.js](../../../clearsight-v2.15/tests/governance_v28_checks.js)
- Governance, queues and file approval interactions. [governance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/governance_interactions_v211_checks.js)
- Role-aware workspace and actual scoped actor. [role_experience_v212_checks.js](../../../clearsight-v2.15/tests/role_experience_v212_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/roles`, `/role-assignments`, `/access-rules`, `/role-change-requests`, `/access-evaluations`. Final schemas and methods follow later contracts.
- **Candidate records** Role revision, permission, allow/deny, dated scoped assignment, direct rule, review, decision, audit event.
- **Validation and authorization** Deny precedence, default deny, date and descendant validity, separation of duties and administrative capability. Actual actor remains authoritative through commit.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O02](../discovery/OPEN_QUESTIONS.md#o02)
- [O03](../discovery/OPEN_QUESTIONS.md#o03)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listRoles](../api/ENDPOINTS.md#listroles), [readRole](../api/ENDPOINTS.md#readrole), [listPeopleAccess](../api/ENDPOINTS.md#listpeopleaccess), [listAccessChanges](../api/ENDPOINTS.md#listaccesschanges), [createAccessChange](../api/ENDPOINTS.md#createaccesschange), [readAccessChange](../api/ENDPOINTS.md#readaccesschange), [saveAccessChange](../api/ENDPOINTS.md#saveaccesschange), [advanceAccessChange](../api/ENDPOINTS.md#advanceaccesschange), [evaluateAccess](../api/ENDPOINTS.md#evaluateaccess), [exportAccess](../api/ENDPOINTS.md#exportaccess), [discardAccessDraft](../api/ENDPOINTS.md#discardaccessdraft).
- **Authoritative tables and projections** `roles`, `role_revisions`, `role_heads`, `role_rules`, `role_assignments`, `direct_access_rules`, `access_change_requests`, `access_change_decisions`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

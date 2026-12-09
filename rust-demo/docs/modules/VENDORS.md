# Vendors, onboarding and engagement lifecycle

## Observed workflow

Four-step intake captures supplier/contact, exact engagement and data context, diligence plan and submission. Business owner confirmation and independent risk review precede diligence. Readiness uses accepted current assignments, current exact independently approved required documents and Satisfied applicable requirement outcomes. Activation or resumption rechecks all conditions. Suspension, exit and periodic review retain their own history.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F19 vendors](../discovery/INTERACTION_MAP.md#vendors) · Search/filter engagements and switch assessment/onboarding tabs | Query authorized vendors/dossiers and their due-diligence status |
| [F20 vendor](../discovery/INTERACTION_MAP.md#vendor) · Inspect engagement tabs, assessment, document and lifecycle links | Read exact engagement and related authorized decisions/obligations |
| [F21 vendor-intake](../discovery/INTERACTION_MAP.md#vendor-intake) · Capture vendor, service, criticality, scope, data/access and accountability in guided steps | Validate and save scoped intake or create dossier |
| [F22 vendor-onboarding](../discovery/INTERACTION_MAP.md#vendor-onboarding) · Review readiness, assign work, follow due diligence and activate where eligible | Read/update dossier checklist and gate activation on current dependencies |
| [F23 vendor-requests](../discovery/INTERACTION_MAP.md#vendor-requests) · Prepare and inspect vendor assessment requests and respond via canonical handoff | Create/list named request/assignment linked to engagement |
| [F24 vendor-review](../discovery/INTERACTION_MAP.md#vendor-review) · Record periodic review, remediation or lifecycle decision | Persist decision and enforce allowed state/source prerequisites |

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [vendor-onboarding.js](../../../clearsight-v2.15/assets/vendor-onboarding.js), [workflow-completion.js](../../../clearsight-v2.15/assets/workflow-completion.js), [assurance-interactions.js](../../../clearsight-v2.15/assets/assurance-interactions.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js).
- Presentation [vendor-onboarding.css](../../../clearsight-v2.15/assets/vendor-onboarding.css), [workflow-completion.css](../../../clearsight-v2.15/assets/workflow-completion.css), [assurance-interactions.css](../../../clearsight-v2.15/assets/assurance-interactions.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css).
- Source notes [VENDOR_ONBOARDING_V210.md](../../../clearsight-v2.15/docs/VENDOR_ONBOARDING_V210.md), [WORKFLOW_AUDIT_V29.md](../../../clearsight-v2.15/docs/WORKFLOW_AUDIT_V29.md).
- Vendor intake through reviewed activation. [vendor_onboarding_v210_checks.js](../../../clearsight-v2.15/tests/vendor_onboarding_v210_checks.js)
- Controls, RCSA, vendor lifecycle and risk editing. [workflow_v29_checks.js](../../../clearsight-v2.15/tests/workflow_v29_checks.js)
- Assurance, Documents and vendor interactions. [assurance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/assurance_interactions_v211_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/vendors`, `/vendor-dossiers`, `/engagements/{id}/reviews`, `/engagements/{id}/activate`. Final schemas and methods follow later contracts.
- **Candidate records** Vendor, dossier, engagement, due-diligence requirement, review, approval reference, lifecycle history.
- **Validation and authorization** Validate intake/completeness, linked assessments and documents, review outcomes and lifecycle gates. Check owner/preparer versus reviewer, exact location and current source versions.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O07](../discovery/OPEN_QUESTIONS.md#o07)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listVendors](../api/ENDPOINTS.md#listvendors), [listEngagements](../api/ENDPOINTS.md#listengagements), [readEngagement](../api/ENDPOINTS.md#readengagement), [listVendorDossiers](../api/ENDPOINTS.md#listvendordossiers), [createVendorDossier](../api/ENDPOINTS.md#createvendordossier), [readVendorDossier](../api/ENDPOINTS.md#readvendordossier), [updateVendorDossier](../api/ENDPOINTS.md#updatevendordossier), [discardVendorDossier](../api/ENDPOINTS.md#discardvendordossier), [advanceVendorDossier](../api/ENDPOINTS.md#advancevendordossier), [updateDiligence](../api/ENDPOINTS.md#updatediligence), [advanceEngagement](../api/ENDPOINTS.md#advanceengagement).
- **Authoritative tables and projections** `vendors`, `engagements`, `vendor_dossiers`, `vendor_diligence_items`, `vendor_decisions`, `external_contacts`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

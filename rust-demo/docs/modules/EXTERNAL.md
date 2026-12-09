# External assessment exchange

## Observed workflow

Coordinator prepares bounded human schema, pinning request, recipient, references, source digest and expiry. Export downloads isolated HTML. Recipient sees only the manifest, can resume validated local answers without new file bytes, and downloads response JSON. Coordinator inspects then imports into canonical draft; linked evidence remains submitted and ordinary independent review still follows. Limits observed include 100 human questions, 8 supplied files, 5 MiB per file, 15 MiB total supplied bytes, 23 MiB returned JSON and expiry within 90 days.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F17 external-assessments](../discovery/INTERACTION_MAP.md#external-assessments) · Browse and filter external request register and open request | List scoped coordinator requests and statuses |
| [F18 external-assessment-request](../discovery/INTERACTION_MAP.md#external-assessment-request) · Prepare request or select pinned references, export recipient HTML, inspect/import response and manage lifecycle | Freeze authorized manifest; validate current receipt/revocation and attach to canonical workflow |

[Feature F82](../discovery/REQUIREMENTS_TRACEABILITY.md#f82) is the offline recipient runtime generated from the request manifest.

## Source and test evidence

- Runtime [external-assessments.js](../../../clearsight-v2.15/assets/external-assessments.js), [assessment-tracking.js](../../../clearsight-v2.15/assets/assessment-tracking.js), [forms.js](../../../clearsight-v2.15/assets/forms.js), [document-management.js](../../../clearsight-v2.15/assets/document-management.js), [premium-forms.js](../../../clearsight-v2.15/assets/premium-forms.js).
- Presentation [external-assessments.css](../../../clearsight-v2.15/assets/external-assessments.css), [assessment-tracking.css](../../../clearsight-v2.15/assets/assessment-tracking.css), [forms.css](../../../clearsight-v2.15/assets/forms.css), [document-management.css](../../../clearsight-v2.15/assets/document-management.css), [premium-forms.css](../../../clearsight-v2.15/assets/premium-forms.css).
- Source notes [EXTERNAL_ASSESSMENTS_V212.md](../../../clearsight-v2.15/docs/EXTERNAL_ASSESSMENTS_V212.md), [DOCUMENT_MANAGEMENT_V212.md](../../../clearsight-v2.15/docs/DOCUMENT_MANAGEMENT_V212.md).
- Isolated external assessment protocol and reviewed handoff. [external_assessments_v212_checks.js](../../../clearsight-v2.15/tests/external_assessments_v212_checks.js)
- Form reading and isolated recipient presentation preservation. [premium_forms_v213_checks.js](../../../clearsight-v2.15/tests/premium_forms_v213_checks.js)
- Document preview, lifecycle and external capture. [document_management_v212_checks.js](../../../clearsight-v2.15/tests/document_management_v212_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/external-requests`, `/external-requests/{id}/package`, `/external-requests/{id}/receipts`, `/external-requests/{id}/revoke`. Final schemas and methods follow later contracts.
- **Candidate records** Recipient, request manifest, pinned reference, import receipt, request lifecycle, canonical response link.
- **Validation and authorization** Verify expiry, current assignment/cycle, schema/digest, identity entitlement, allowed human fields, bytes and duplicate provenance. Coordinator action and external claim are separate identities.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O06](../discovery/OPEN_QUESTIONS.md#o06)
- [O09](../discovery/OPEN_QUESTIONS.md#o09)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listExternalRequests](../api/ENDPOINTS.md#listexternalrequests), [createExternalRequest](../api/ENDPOINTS.md#createexternalrequest), [readExternalRequest](../api/ENDPOINTS.md#readexternalrequest), [updateExternalRequest](../api/ENDPOINTS.md#updateexternalrequest), [issueExternalRequest](../api/ENDPOINTS.md#issueexternalrequest), [downloadExternalPackage](../api/ENDPOINTS.md#downloadexternalpackage), [inspectExternalReceipt](../api/ENDPOINTS.md#inspectexternalreceipt), [importExternalReceipt](../api/ENDPOINTS.md#importexternalreceipt), [revokeExternalRequest](../api/ENDPOINTS.md#revokeexternalrequest), [reissueExternalRequest](../api/ENDPOINTS.md#reissueexternalrequest).
- **Authoritative tables and projections** `external_contacts`, `external_requests`, `external_request_files`, `external_receipts`, `assessment_cycles`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

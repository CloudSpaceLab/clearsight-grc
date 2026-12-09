# Documents, versions and contextual evidence

## Observed workflow

The catalog preserves folder, archive, format, status and sort, exact version and filtered return context. Preview, immutable original download, metadata edits and archive/restore are separate. Current checks allow listed PDF/image/text/CSV/Office types with 20 MiB per file and signature checks. Compare scans readable extracts with explicit extraction and display bounds, including 300,000 text bytes and 2,500 Word paragraphs. Contextual evidence and file approvals preserve their own decisions.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F45 documents](../discovery/INTERACTION_MAP.md#documents) · Browse folders, search, filter archive/format/status/sort and bulk select, upload/manage or open exact version | Return scoped catalog and persist permitted metadata/archive or export commands |
| [F46 document](../discovery/INTERACTION_MAP.md#document) · Open details/preview/compare and exact-version download; manage metadata or archive/restore | Return authorized bytes, exact compare and linked provenance, recheck permissions on completion |
| [F47 document-upload](../discovery/INTERACTION_MAP.md#document-upload) · Choose context/file, metadata, folder and version target and save/replace | Validate file and subject, commit bytes and version metadata consistently |
| [F48 evidence](../discovery/INTERACTION_MAP.md#evidence) · Use legacy Documents/Evidence entry to review contextual evidence | Read evidence projection within one canonical Documents catalog |
| [F49 evidence-review](../discovery/INTERACTION_MAP.md#evidence-review) · Inspect exact file version, provenance and freshness; accept, challenge or return where applicable | Persist scoped contextual evidence decision independently of document catalog and file approval |

## Source and test evidence

- Runtime [documents.js](../../../clearsight-v2.15/assets/documents.js), [document-store.js](../../../clearsight-v2.15/assets/document-store.js), [documents-unified.js](../../../clearsight-v2.15/assets/documents-unified.js), [document-management.js](../../../clearsight-v2.15/assets/document-management.js), [assurance-interactions.js](../../../clearsight-v2.15/assets/assurance-interactions.js), [premium-utilities.js](../../../clearsight-v2.15/assets/premium-utilities.js).
- Presentation [documents.css](../../../clearsight-v2.15/assets/documents.css), [documents-unified.css](../../../clearsight-v2.15/assets/documents-unified.css), [document-management.css](../../../clearsight-v2.15/assets/document-management.css), [assurance-interactions.css](../../../clearsight-v2.15/assets/assurance-interactions.css), [premium-utilities.css](../../../clearsight-v2.15/assets/premium-utilities.css).
- Source notes [DOCUMENT_MANAGEMENT_V212.md](../../../clearsight-v2.15/docs/DOCUMENT_MANAGEMENT_V212.md), [DOCUMENT_NAVIGATION_V215.md](../../../clearsight-v2.15/docs/DOCUMENT_NAVIGATION_V215.md), [DOCUMENTS_V210.md](../../../clearsight-v2.15/docs/DOCUMENTS_V210.md).
- Unified Documents and contextual decisions. [documents_v210_checks.js](../../../clearsight-v2.15/tests/documents_v210_checks.js)
- Document preview, lifecycle and external capture. [document_management_v212_checks.js](../../../clearsight-v2.15/tests/document_management_v212_checks.js)
- Document filter continuity and bounded version comparison. [document_navigation_v215_checks.js](../../../clearsight-v2.15/tests/document_navigation_v215_checks.js)
- Assurance, Documents and vendor interactions. [assurance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/assurance_interactions_v211_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/documents`, `/documents/{id}/versions`, `/document-versions/{id}/content`, `/document-versions/{id}/compare`, `/evidence-reviews/{id}/decisions`. Final schemas and methods follow later contracts.
- **Candidate records** Document, folder, exact version, file blob reference, metadata revision, evidence review, subject link.
- **Validation and authorization** Validate type/signature/size, integrity and audience; enforce view/edit/export separately. Recheck permission, exact version and source after asynchronous bytes operations. Archive retains lineage.
- Persist authorized state changes with their accountable actor, source revision and decision history. Validate object entitlements and current stage again at commit.

## Unresolved decisions

- [O09](../discovery/OPEN_QUESTIONS.md#o09)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listFolders](../api/ENDPOINTS.md#listfolders), [createFolder](../api/ENDPOINTS.md#createfolder), [listDocuments](../api/ENDPOINTS.md#listdocuments), [createDocument](../api/ENDPOINTS.md#createdocument), [readDocument](../api/ENDPOINTS.md#readdocument), [updateDocument](../api/ENDPOINTS.md#updatedocument), [advanceDocument](../api/ENDPOINTS.md#advancedocument), [bulkDocuments](../api/ENDPOINTS.md#bulkdocuments), [listDocumentVersions](../api/ENDPOINTS.md#listdocumentversions), [createDocumentVersion](../api/ENDPOINTS.md#createdocumentversion), [readDocumentVersion](../api/ENDPOINTS.md#readdocumentversion), [readDocumentPreview](../api/ENDPOINTS.md#readdocumentpreview), [downloadDocumentVersion](../api/ENDPOINTS.md#downloaddocumentversion), [compareDocumentVersions](../api/ENDPOINTS.md#comparedocumentversions), [createUpload](../api/ENDPOINTS.md#createupload), [uploadBytes](../api/ENDPOINTS.md#uploadbytes), [readUpload](../api/ENDPOINTS.md#readupload), [cancelUpload](../api/ENDPOINTS.md#cancelupload), [linkDocument](../api/ENDPOINTS.md#linkdocument), [listEvidence](../api/ENDPOINTS.md#listevidence), [readEvidence](../api/ENDPOINTS.md#readevidence), [decideEvidence](../api/ENDPOINTS.md#decideevidence), [exportDocuments](../api/ENDPOINTS.md#exportdocuments).
- **Authoritative tables and projections** `file_objects`, `file_uploads`, `document_folders`, `documents`, `document_tags`, `document_versions`, `document_metadata_changes`, `document_links`, `evidence_reviews`, `evidence_decisions`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

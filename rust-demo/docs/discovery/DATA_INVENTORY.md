# Data inventory

**Observed** Browser state is schema 3, serialized as one JSON object. Initialization is layered and some stores are created when their module first runs. All source actors and business records are synthetic. Entity names below and in the module specifications are candidate persistence concepts.

## Browser dependencies

| Storage or in-memory state | Source and use | Production implication |
| --- | --- | --- |
| localStorage main key | app.js uses clearsight-v2.15-demo-20261121. It checks older keys in order and falls back to cloned CS_SEED. save() serializes S. Writes can fail and the active tab retains memory state. | Store authoritative records, drafts, decisions and permissions on the server. Establish a separate policy for user preferences and fixture migration. |
| Prior app keys | app.js accepts v2.14, v2.13, v2.12 and v2.11 with 20261121, v2.10, v2.9 and v2.8 with 20261120, and v2.7, v2.6 and v2.5 with 20261113. All use the clearsight-v…-demo-… shape. | Maintain only approved source import paths. Demo browser data has no authenticated provenance. |
| IndexedDB | document-store.js opens clearsight-v26-files version 1, object store bytes. DocumentBytes stores blobs keyed by file/version byte reference and falls back to in-memory Map. Missing bytes affect preview, export and version-dependent review. | Use durable bytes, exact ID association, transactional metadata and verified cleanup. Decide byte storage and lifecycle in O09. |
| Recipient localStorage | external-assessments.js uses clearsight-recipient-draft:{requestId}:{manifestHash}. It attempts validated restore and omits newly supplied file bytes from draft persistence. | Decide whether offline draft survives the hosted migration, and define privacy, expiry and cleanup. |
| URL fragment and parameters | app.js, scoped-analytics.js, document-management.js and interaction modules use route, scope, view/tab and context for lists and details. | Treat query data as user input. Derive identity and authorization at the server. |
| Ephemeral memory and DOM | Filters, pending report controls, selected Inbox/Documents rows, dialog save and focus state, mobile drawer, search, Copilot context, previews, recipient file selections and temporary object URLs. | Keep transient presentation local. Persist durable transitions only. |
| sessionStorage, cookies, Cache Storage | No application dependency found in source. | Server-issued session cookie is project direction for later phases. |

Demo workspace reset reinitializes local data and cleans byte storage through the active command chain. Workspace export serializes local metadata without file bytes. These utilities are reference-package controls, with production behavior open in O14.

## Canonical state and relationships

| Observed source | Record relationships and invariants | Candidate entity groups |
| --- | --- | --- |
| CS_SEED requirements, questions, frameworks, units and people | Framework editions contain shared requirement IDs and unique question mappings. People and locations resolve fixture identities. | Framework edition, requirement, question, mapping, person, location |
| ORG, S.scope, S.orgSchema, S.governance.actorId | Branch → department → unit. Organization population and exact accountable scope follow source records. Role preview identity is demo-only. | Organization tree, account, record-scope association |
| S.accessControl, S.roleExperience, S.governanceInteractions | Effective grants from dated assignments and direct rules. Role lenses are personal. Draft policy, proposal and audit state is separate from active permissions. | Role, capability, assignment, direct rule, role version/proposal/decision, policy/audit |
| S.programs, S.draft, S.assessments, S.assessmentTracking | Program pins edition/requirements/targets. Named assignment pins person, target and optional form version. Cycles link distinct drafts, immutable submissions and decisions. | Program, adoption draft, target boundary, assignment, cycle, submission, requirement evaluation |
| S.formStudio | Draft and published forms, schema revisions, binding, answer map, technical observation and check runs. Conditional fields and grid schemas belong to an exact revision. | Instrument, revision, field/grid/rule, binding, response, observation, run |
| S.vendors, S.engagements, S.vendorOnboarding | Supplier can have multiple engagements; dossier pins intake revision, requirements, assignments and approved exact document versions. | Supplier, engagement, dossier, due diligence item, readiness transition |
| S.risks, S.controls, S.cycles, S.workflowCompletion | Risk/control connections, accountable location, RCSA proposals, control testing and lifecycle drafts. Effectiveness and residual ratings derive from applicable reviewed records. | Risk, control, implementation, control test, RCSA cycle/review and histories |
| S.indicators, S.branchKri, S.insightCycle | Threshold metrics, versioned question schema, cycle branches and dated observations. Branch return revisions and accepted exception work retain lineage. | Indicator, observation, threshold, question revision, cycle, return, submission, exception |
| S.losses, S.lossRegister, S.lossReportPreferences, S.lossPeriod | Event cohort and receipt/reversal flow are distinct. Source references, currencies, integer minor units, dates and approved corrections are preserved. | Loss, event version, receipt, reversal, closure, import batch/row, correction, recovery estimate |
| S.governance.documents/versions, DocumentBytes, S.documentWorkspace, S.evidence | One catalog and immutable exact file versions. Contextual evidence uses exact versions and retains separate freshness/decisions. Folder/filter workspace state does not change evidence. | Document, folder, version, byte reference, metadata revision, subject link, evidence review |
| File approvals in S.governance | Exact subject and frozen document versions, assigned reviewer and independent decision receipt. | Approval request, snapshot item, decision |
| S.processing, S.privacyVersion, S.dpias, S.privacyCases, S.journeyDrafts, S.flowDrafts | ROPA records have version history. DPIAs and case intake link to processing scope, source documents and tasks. | Activity, activity revision, DPIA, mitigation, case/event, draft |
| S.tasks, S.activity, S.governance event/decision records | Work references source record/revision. Source history and current projections are distinct. The local app audit list is capped in app.js. | Work item, source reference, audit event, decision receipt |
| S.notificationsV28 | Stable events fan out to individual recipient receipts. Discussion and mention state is linked to source. All source transitions remain with the owning module. | Notification event, recipient receipt/state, preference, thread, mention, delivery attempt |
| S.savedInsightViews, S.reportDraft, S.reportPacks, S.insightView | Saved live filters, captured draft and immutable published pack. Required population boundaries, data clocks, commentary and source facts travel with snapshots. | Saved view, applied settings, snapshot, report draft, pack and decision |
| S.externalAssessmentsV212 | Request manifest and receipt pin exact assignment/cycle, source references, checksums and recipient declaration. Import fills a canonical draft and tracks provenance. | External request, recipient, manifest, pinned reference, receipt and audit |
| S.fixtureRuns, S.theme, S.displayPreferences | Fixture run records and appearance controls use the same save path. Display changes can apply without rerendering form content. | Check run if integrated. Theme/density may remain local. |

See the [source state/effects index](evidence/SOURCE_STATE_AND_EFFECTS.jsonl) for owner functions, write expressions, storage and local commands. The [mock data inventory](MOCK_DATA_INVENTORY.md) separates synthetic fixtures from derived and user-entered records.

## Authorization and lineage

The prototype defines permissions for Programs, KRI, Risks, Documents, Vendors/Privacy, Reports, Access, and Escalation. Actions include view, edit, submit, approve, export and manage. Dated scope grants, descendant policy, direct deny, named actor obligations, source visibility, full population boundaries and self-approval checks all affect the outcome. Current role names and their assignment semantics are in [Governance](../modules/GOVERNANCE.md).

Production storage should preserve exact source IDs and revision relationships across submitted content, document versions, decisions and captured reports. MySQL constraints, indexing, transaction boundaries, UTC storage and money representation come from project direction and detailed design later. See [open questions](OPEN_QUESTIONS.md) for enterprise policy and retention.

# Delegated submit, field and browser control mapping

Commit-point routing complements the [route map and exact action registry](INTERACTION_MAP.md). Typing, option previews, partial wizard entry and modal opening are local unless a source command persists a draft. A visible button can open an editor whose final submission uses a separate operation below. Search/filter changes reapply an authorized read as listed in the route contract. Text and option changes inside report filters are local until Apply. A correction follows the original route behavior with an exact revision and precondition.

| Source form or bridge | Backend commit or read |
| --- | --- |
| app.js data-submit=rcsa-submit / rcsa-decision | saveRcsaReview for the draft, then advanceRcsaReview with submit or independent decision. Reviewer and maker derive from authenticated identities. |
| assessment-tracking.js data-at-submit=requirement / review and documents source-requirement-form | decideRequirement and decideSubmission using the pinned source and reviewer. |
| Named assessment and form-response fields, conditionals and technical cells | readCycle, saveCycle, submitCycle. Human controls serialize stable field and row keys. Technical run requests use createCheckRun. File controls use linkDocument or finalized document creation. |
| forms.js fa-field-settings and editor inputs | Preview/inspector UI local. updateFormRevision saves drafts. publishForm freezes the finished version. |
| branch-kri.js and insights.js data-ix-submit=kri-review | saveKriReturn for draft values. advanceKriReturn for submit/return/approve and linkDocument for evidence. |
| documents approval-request-form / approval-decision-form | createApproval or updateApproval until submitted. advanceApproval records submission, reviewer decision, sign-off or withdrawal. |
| documents-unified.js data-d210-submit=review and journey evidence-decision | decideEvidence after version-specific review. |
| Loss capture, filters, import, import-map and import-commit | createLoss, saveLoss, advanceLoss. listLossEvents for register filters. createUpload → uploadBytes → createLossImport → readLossImport → saveLossImportMapping / commitLossImport. |
| Loss-insights loss-report-filters / assessment-report-filters | Apply readLossAnalytics or readAssessmentInsights with normalized query. Revert resets local inputs. Context reports and export reuse those respective applied operations. |
| Privacy data-j-submit activity-decision, case-decision, case-update, dpia-decision and requirement-decision | advanceActivityVersion, advancePrivacyCase, savePrivacyCase, advanceDpia and decideRequirement respectively. Save draft operations preserve source lineage. |
| vendor-onboarding.js data-vo-form=intake | createVendorDossier, updateVendorDossier and advanceVendorDossier. Vendor review invokes advanceEngagement, and file requirement buttons link exact approved versions. |
| workflow-completion.js data-wf29-draft control-test / control / risk / vendor-review | saveControlTest, updateControl, updateRisk and advanceEngagement for committed outcomes. The vendor review draft stores eligible setup context through updateSetupDraft where resumed separately. |
| workflow-completion.js data-wf29-submit control-decision / vendor-decision | advanceControlTest / advanceEngagement. |
| Work data-gi-filter=work and source task detail | listWork with owner/lane/type/search. readWork, then advanceWork where the task owns the decision. Redirect source tasks to the owning workflow and preserve return filters. |
| Inbox data-n-form=preferences / reply and selected row controls | updateNotificationPreferences / postDiscussionMessage; updateNotification or bulkNotifications for confirmed receipt commands. Selection, mailbox and unsubmitted query remain browser state. |
| Governance data-gv-form simulate-access, data-re212-access / proposal controls | evaluateAccess for authorized admin simulation and readMyAccess for self. createAccessChange/saveAccessChange then advanceAccessChange for confirmed reviewed mutations. |
| Governance escalation simulate-escalation or data-gi-form=policy-test | simulateEscalation with explicitly simulated clock/basis. Save/publish through saveEscalationPolicy and publishEscalationPolicy. Export simulated result locally without dispatch. |
| Recipient response-form | Browser-local only within generated offline package. Save/resume and export response bytes locally. Coordinator upload, inspection and import are authorized internal endpoints. |
| Copilot cp-question-form | Deterministic local prompt selection. readCopilotContext is conditional and source-bound. User-confirmed proposal uses createWork after normal authorization, digest and lineage validation. |
| app.js modal-form callbacks | Opening, Escape, focus, busy guards, validation display and cancellation are browser-only. Commit follows the owning action/route contract, including wizard Save, task creation, local appearance, downloads and approval workflows. |
| Shared native selectors, sorters, tabs, disclosure and print | Tables, links and selectors retain the existing interaction. Requery applicable authorized list/read when the committed filter changes. Disclosure, print UI and accessibility affordances use already authorized content. |

[Rendered controls](../discovery/evidence/RENDERED_CONTROLS.jsonl) include precise modal, form and state variants. [Source controls](../discovery/evidence/SOURCE_CONTROLS.jsonl) preserve conditional branches and source-located callback declarations. Demo-only sample fill, demo reset, simulated connector runs and persona preview have no production write. Export state is a development artifact subject to O14.

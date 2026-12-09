# API endpoint inventory

All paths are relative to `/api/v1`. Use the [OpenAPI contract](openapi.yaml) for DTO schemas, headers and response status. Section links are the stable targets for module and control traceability.

## auth

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="authbootstrap"></a>`authBootstrap` | `GET /auth/bootstrap` | `-` → `Csrf` | `public` | Issue pre-auth CSRF context and publish permitted entry modes |
| <a id="login"></a>`login` | `POST /auth/session` | `Login` → `SessionView` | `public` | Authenticate and rotate to opaque server session |
| <a id="readsession"></a>`readSession` | `GET /auth/session` | `-` → `SessionView` | `self` | Read signed-in identity and expiry |
| <a id="logout"></a>`logout` | `DELETE /auth/session` | `-` → `-` | `self` | Revoke current session |
| <a id="requestpasswordreset"></a>`requestPasswordReset` | `POST /auth/password-reset-requests` | `EmailRequest` → `-` | `public` · O01 | Generic acknowledgement and approved delivery |
| <a id="resetpassword"></a>`resetPassword` | `POST /auth/password-resets` | `ResetPassword` → `-` | `public` | Consume reset token and revoke sessions |
| <a id="changepassword"></a>`changePassword` | `POST /auth/password-changes` | `ChangePassword` → `-` | `self` | Reauthenticate and commit credential rotation |
| <a id="acceptinvitation"></a>`acceptInvitation` | `POST /auth/invitation-acceptances` | `AcceptInvitation` → `SessionView` | `public` · O01 | Conditional O01 invitation and activation |
| <a id="verifyemail"></a>`verifyEmail` | `POST /auth/email-verifications` | `TokenRequest` → `-` | `public` · O01 | Conditional O01 verify email or activate account |

## shell

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="bootstrapworkspace"></a>`bootstrapWorkspace` | `GET /me/bootstrap` | `-` → `Bootstrap` | `self` | Load actor, memberships in context, feature flags and scoped capabilities |
| <a id="listlocations"></a>`listLocations` | `GET /locations` | `-` → `*Location` | `self` | Read accessible organization hierarchy |
| <a id="searchworkspace"></a>`searchWorkspace` | `GET /search` | `-` → `*SearchHit` | `self` | Search only authorized workspaces and source objects |

## workspace

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="readworkspace"></a>`readWorkspace` | `GET /me/workspace` | `-` → `WorkspaceView` | `self` | Get responsibility lanes and available actions |
| <a id="readmyaccess"></a>`readMyAccess` | `GET /me/access` | `-` → `AccessView` | `self` | Explain effective access for own identity |
| <a id="updatepreferences"></a>`updatePreferences` | `PATCH /me/preferences` | `PreferencesPatch` → `Preferences` | `self` | Persist approved role lens and account preferences |

## setup

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="readworkspacesettings"></a>`readWorkspaceSettings` | `GET /workspace-settings` | `-` → `SettingsView` | `self` | Read workspace settings and authorized configuration links |
| <a id="listauditevents"></a>`listAuditEvents` | `GET /audit-events` | `-` → `*AuditView` | `access.view` | Read redacted activity in authorized scope |
| <a id="createsetupdraft"></a>`createSetupDraft` | `POST /setup-drafts` | `SetupWriteCreate` → `SetupDraft` | `domain.edit` | Start guided risk, RCSA, or applicable source preparation |
| <a id="readsetupdraft"></a>`readSetupDraft` | `GET /setup-drafts/{draftId}` | `-` → `SetupDraft` | `domain.view` | Resume owned setup draft |
| <a id="updatesetupdraft"></a>`updateSetupDraft` | `PATCH /setup-drafts/{draftId}` | `SetupWrite` → `SetupDraft` | `domain.edit` | Persist verified step and draft fields |
| <a id="discardsetupdraft"></a>`discardSetupDraft` | `DELETE /setup-drafts/{draftId}` | `-` → `-` | `domain.edit` | Discard unsubmitted draft |

## dashboard

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="readdashboard"></a>`readDashboard` | `GET /analytics/overview` | `-` → `AnalyticsView` | `reports.view` | Compute scoped organization overview |
| <a id="readinsightdetail"></a>`readInsightDetail` | `GET /analytics/drill-down` | `-` → `AnalyticsView` | `reports.view` | Resolve visible source contributions using applied filters |
| <a id="exportinsightdetail"></a>`exportInsightDetail` | `GET /analytics/drill-down/export` | `-` → `$csv` | `reports.export` | Download authorized contributor rows |

## frameworks

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listframeworks"></a>`listFrameworks` | `GET /frameworks` | `-` → `*Framework` | `programs.view` | Browse frameworks and editions |
| <a id="readedition"></a>`readEdition` | `GET /framework-editions/{editionId}` | `-` → `FrameworkEdition` | `programs.view` | Read requirements, smart questions and mappings |
| <a id="createadoption"></a>`createAdoption` | `POST /adoption-drafts` | `AdoptionCreate` → `Program` | `programs.edit` | Start adoption from one published edition |
| <a id="updateadoption"></a>`updateAdoption` | `PATCH /adoption-drafts/{programId}` | `AdoptionPatch` → `Program` | `programs.edit` | Save configuration, exclusions, targets and assignments |
| <a id="publishadoption"></a>`publishAdoption` | `POST /adoption-drafts/{programId}/publication` | `DecisionInput` → `Program` | `programs.submit` | Validate edition and publish program |

## programs

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listprograms"></a>`listPrograms` | `GET /programs` | `-` → `*Program` | `programs.view` | List scoped programs and status |
| <a id="readprogram"></a>`readProgram` | `GET /programs/{programId}` | `-` → `Program` | `programs.view` | Read tabs, target and capability projections |
| <a id="listprogramrequirements"></a>`listProgramRequirements` | `GET /programs/{programId}/requirements` | `-` → `*RequirementView` | `programs.view` | Read applicability and tailored requirement mappings |
| <a id="readrequirementreview"></a>`readRequirementReview` | `GET /programs/{programId}/requirement-review` | `-` → `RequirementView` | `programs.view` | Read outcome and exact answer and evidence provenance |
| <a id="deciderequirement"></a>`decideRequirement` | `POST /programs/{programId}/requirement-decisions` | `RequirementDecision` → `RequirementView` | `programs.approve` | Record independent current requirement decision |
| <a id="exportprograms"></a>`exportPrograms` | `GET /programs/export` | `-` → `$csv` | `programs.export` | Export selected scoped program register |

## forms

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listforms"></a>`listForms` | `GET /forms` | `-` → `*Form` | `programs.view` | Browse instruments, modes and status |
| <a id="createform"></a>`createForm` | `POST /forms` | `FormCreate` → `Form` | `programs.edit` | Create instrument draft or copy a published definition |
| <a id="readform"></a>`readForm` | `GET /forms/{formId}` | `-` → `Form` | `programs.view` | Read draft and published revision identifiers |
| <a id="readformrevision"></a>`readFormRevision` | `GET /form-revisions/{revisionId}` | `-` → `FormRevision` | `programs.view` | Read exact pinned definition and rules |
| <a id="updateformrevision"></a>`updateFormRevision` | `PUT /form-revisions/{revisionId}` | `FormWrite` → `FormRevision` | `programs.edit` | Save builder field, grid, source and condition edits |
| <a id="publishform"></a>`publishForm` | `POST /form-revisions/{revisionId}/publication` | `DecisionInput` → `FormRevision` | `programs.submit` | Publish immutable validated form revision |

## assessments

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listassignments"></a>`listAssignments` | `GET /assessment-assignments` | `-` → `*Assignment` | `programs.view` | List named assignments by target, role and state |
| <a id="createassignment"></a>`createAssignment` | `POST /assessment-assignments` | `AssignmentInput` → `Assignment` | `programs.edit` | Create exact named assignment and first cycle |
| <a id="readassignment"></a>`readAssignment` | `GET /assessment-assignments/{assignmentId}` | `-` → `Assignment` | `programs.view` | Read assignment and current/historical cycle pointers |
| <a id="updateassignment"></a>`updateAssignment` | `PATCH /assessment-assignments/{assignmentId}` | `AssignmentPatch` → `Assignment` | `programs.edit` | Change authorized routing before lock or by approved reassignment |
| <a id="listcycles"></a>`listCycles` | `GET /assessment-assignments/{assignmentId}/cycles` | `-` → `*AssessmentCycle` | `programs.view` | Read assignment cycle history |
| <a id="startcycle"></a>`startCycle` | `POST /assessment-assignments/{assignmentId}/cycles` | `DecisionInput` → `AssessmentCycle` | `programs.edit` | Start allowed subsequent or returned cycle |
| <a id="readcycle"></a>`readCycle` | `GET /assessment-cycles/{cycleId}` | `-` → `AssessmentCycle` | `programs.view` | Read exact draft, visible questions and observations |
| <a id="savecycle"></a>`saveCycle` | `PUT /assessment-cycles/{cycleId}/draft` | `AnswerWrite` → `AssessmentCycle` | `programs.edit` | Save named human answers with concurrency control |
| <a id="submitcycle"></a>`submitCycle` | `POST /assessment-cycles/{cycleId}/submission` | `SubmissionInput` → `Submission` | `programs.submit` | Freeze answers, sources and exact definition |
| <a id="readsubmission"></a>`readSubmission` | `GET /assessment-submissions/{submissionId}` | `-` → `Submission` | `programs.view` | Read immutable submission and decision history |
| <a id="decidesubmission"></a>`decideSubmission` | `POST /assessment-submissions/{submissionId}/decision` | `DecisionInput` → `Submission` | `programs.approve` | Commit independent decision and correction when applicable |
| <a id="exportassessments"></a>`exportAssessments` | `GET /assessment-assignments/export` | `-` → `$csv` | `programs.export` | Export filtered assignments, exact revision or history |
| <a id="readassessmentinsights"></a>`readAssessmentInsights` | `GET /analytics/responses` | `-` → `AnalyticsView` | `reports.view` | Compute named response accountability from applied filters |
| <a id="exportassessmentinsights"></a>`exportAssessmentInsights` | `GET /analytics/responses/export` | `-` → `$csv` | `reports.export` | Export exact applied accountability cohort |

## external

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listexternalrequests"></a>`listExternalRequests` | `GET /external-requests` | `-` → `*ExternalRequest` | `programs.view` | Read coordinator request register |
| <a id="createexternalrequest"></a>`createExternalRequest` | `POST /external-requests` | `ExternalRequestInput` → `ExternalRequest` | `programs.edit` | Prepare scoped request manifest |
| <a id="readexternalrequest"></a>`readExternalRequest` | `GET /external-requests/{requestId}` | `-` → `ExternalRequest` | `programs.view` | Read request, expiry, receipt status and pinned references |
| <a id="updateexternalrequest"></a>`updateExternalRequest` | `PATCH /external-requests/{requestId}` | `ExternalRequestPatch` → `ExternalRequest` | `programs.edit` | Edit unissued request |
| <a id="issueexternalrequest"></a>`issueExternalRequest` | `POST /external-requests/{requestId}/issuance` | `DecisionInput` → `ExternalRequest` | `programs.submit` · O06 | Freeze manifest and bind issuance provenance |
| <a id="downloadexternalpackage"></a>`downloadExternalPackage` | `GET /external-requests/{requestId}/package` | `-` → `$html` | `programs.export` · O06 | Conditional O06 download isolated issued HTML |
| <a id="inspectexternalreceipt"></a>`inspectExternalReceipt` | `POST /external-requests/{requestId}/receipt-inspections` | `ReceiptInput` → `ReceiptInspection` | `programs.submit` | Validate uploaded envelope and preview mapping |
| <a id="importexternalreceipt"></a>`importExternalReceipt` | `POST /external-requests/{requestId}/receipts` | `ReceiptCommit` → `AssessmentCycle` | `programs.submit` | Atomically import verified receipt into current draft |
| <a id="revokeexternalrequest"></a>`revokeExternalRequest` | `POST /external-requests/{requestId}/revocation` | `DecisionInput` → `ExternalRequest` | `programs.submit` | Revoke unconsumed request |
| <a id="reissueexternalrequest"></a>`reissueExternalRequest` | `POST /external-requests/{requestId}/reissuances` | `ExternalRequestPatch` → `ExternalRequest` | `programs.submit` · O06 | Issue fresh version and supersede prior request |

## vendors

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listvendors"></a>`listVendors` | `GET /vendors` | `-` → `*Vendor` | `vendors.view` | Browse supplier register |
| <a id="listengagements"></a>`listEngagements` | `GET /engagements` | `-` → `*Engagement` | `vendors.view` | Browse scoped engagements and review deadlines |
| <a id="readengagement"></a>`readEngagement` | `GET /engagements/{engagementId}` | `-` → `Engagement` | `vendors.view` | Read service detail, due diligence and linked decisions |
| <a id="listvendordossiers"></a>`listVendorDossiers` | `GET /vendor-dossiers` | `-` → `*VendorDossier` | `vendors.view` | List intake drafts and progress |
| <a id="createvendordossier"></a>`createVendorDossier` | `POST /vendor-dossiers` | `VendorDraft` → `VendorDossier` | `vendors.edit` | Open vendor or existing service intake draft |
| <a id="readvendordossier"></a>`readVendorDossier` | `GET /vendor-dossiers/{dossierId}` | `-` → `VendorDossier` | `vendors.view` | Read intake stages and readiness checks |
| <a id="updatevendordossier"></a>`updateVendorDossier` | `PATCH /vendor-dossiers/{dossierId}` | `VendorDraft` → `VendorDossier` | `vendors.edit` | Persist scoped intake, supplier, owner and checklist |
| <a id="discardvendordossier"></a>`discardVendorDossier` | `DELETE /vendor-dossiers/{dossierId}` | `-` → `-` | `vendors.edit` | Discard only editable intake draft |
| <a id="advancevendordossier"></a>`advanceVendorDossier` | `POST /vendor-dossiers/{dossierId}/transitions` | `VendorTransition` → `VendorDossier` | `vendors.workflow` | Submit, return, confirm or independently review intake |
| <a id="updatediligence"></a>`updateDiligence` | `PATCH /vendor-dossiers/{dossierId}/diligence/{itemId}` | `DiligencePatch` → `VendorDossier` | `vendors.edit` | Pin document approval, version or assessment assignment |
| <a id="advanceengagement"></a>`advanceEngagement` | `POST /engagements/{engagementId}/transitions` | `EngagementTransition` → `Engagement` | `vendors.workflow` | Review lifecycle, activate, suspend or exit when eligible |

## risks

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listrisks"></a>`listRisks` | `GET /risks` | `-` → `*Risk` | `risks.view` | Read risk register and authorized filters |
| <a id="createrisk"></a>`createRisk` | `POST /risks` | `RiskWriteCreate` → `Risk` | `risks.edit` | Create risk with accountable scope |
| <a id="readrisk"></a>`readRisk` | `GET /risks/{riskId}` | `-` → `Risk` | `risks.view` | Read risk detail, linked controls and assessments |
| <a id="updaterisk"></a>`updateRisk` | `PATCH /risks/{riskId}` | `RiskWrite` → `Risk` | `risks.edit` | Update permitted risk context and links |
| <a id="readriskmatrix"></a>`readRiskMatrix` | `GET /analytics/risk-matrix` | `-` → `AnalyticsView` | `risks.view` | Compute scoped inherent or residual matrix |

## rcsa

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listrcsacycles"></a>`listRcsaCycles` | `GET /rcsa-cycles` | `-` → `*RcsaCycle` | `risks.view` | Browse RCSA cycles and due status |
| <a id="creatercsacycle"></a>`createRcsaCycle` | `POST /rcsa-cycles` | `RcsaCycleWrite` → `RcsaCycle` | `risks.edit` | Define accountable cycle and scoped risks |
| <a id="readrcsacycle"></a>`readRcsaCycle` | `GET /rcsa-cycles/{cycleId}` | `-` → `RcsaCycle` | `risks.view` | Get scoped review slots and preparer context |
| <a id="readrcsareview"></a>`readRcsaReview` | `GET /rcsa-reviews/{reviewId}` | `-` → `RcsaReview` | `risks.view` | Read proposal and exact decision history |
| <a id="savercsareview"></a>`saveRcsaReview` | `PATCH /rcsa-reviews/{reviewId}` | `RcsaReviewWrite` → `RcsaReview` | `risks.edit` | Save scores, rationale and supporting links |
| <a id="advancercsareview"></a>`advanceRcsaReview` | `POST /rcsa-reviews/{reviewId}/transitions` | `ReviewTransition` → `RcsaReview` | `risks.workflow` | Submit, approve or return exact review |

## controls

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listcontrols"></a>`listControls` | `GET /controls` | `-` → `*Control` | `risks.view` | Read control register |
| <a id="createcontrol"></a>`createControl` | `POST /controls` | `ControlWriteCreate` → `Control` | `risks.edit` | Create scoped control or implementation draft |
| <a id="readcontrol"></a>`readControl` | `GET /controls/{controlId}` | `-` → `Control` | `risks.view` | Read control details and test states |
| <a id="updatecontrol"></a>`updateControl` | `PATCH /controls/{controlId}` | `ControlWrite` → `Control` | `risks.edit` | Update context and risk and requirement links |
| <a id="listcontroltests"></a>`listControlTests` | `GET /controls/{controlId}/tests` | `-` → `*ControlTest` | `risks.view` | List test drafts and reviewed results |
| <a id="createcontroltest"></a>`createControlTest` | `POST /controls/{controlId}/tests` | `ControlTestWrite` → `ControlTest` | `risks.edit` | Open test draft under current control scope |
| <a id="readcontroltest"></a>`readControlTest` | `GET /control-tests/{testId}` | `-` → `ControlTest` | `risks.view` | Read exact test and supporting versions |
| <a id="savecontroltest"></a>`saveControlTest` | `PATCH /control-tests/{testId}` | `ControlTestWrite` → `ControlTest` | `risks.edit` | Save test date, result, evidence and notes |
| <a id="advancecontroltest"></a>`advanceControlTest` | `POST /control-tests/{testId}/transitions` | `ReviewTransition` → `ControlTest` | `risks.workflow` | Submit, return and independently decide |

## kri

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listindicators"></a>`listIndicators` | `GET /indicators` | `-` → `*Indicator` | `kri.view` | List indicators and threshold badges |
| <a id="createindicator"></a>`createIndicator` | `POST /indicators` | `IndicatorWriteCreate` → `Indicator` | `kri.edit` | Create scoped indicator and threshold |
| <a id="readindicator"></a>`readIndicator` | `GET /indicators/{indicatorId}` | `-` → `Indicator` | `kri.view` | Read observations, definitions and thresholds |
| <a id="updateindicator"></a>`updateIndicator` | `PATCH /indicators/{indicatorId}` | `IndicatorWrite` → `Indicator` | `kri.edit` | Version threshold or edit indicator definition |
| <a id="recordobservation"></a>`recordObservation` | `POST /indicators/{indicatorId}/observations` | `ObservationWrite` → `Observation` | `kri.edit` | Capture dated observation preserving unknown states |
| <a id="listkriquestions"></a>`listKriQuestions` | `GET /kri-questions` | `-` → `*KriQuestion` | `kri.view` | Read versioned question catalog and mappings |
| <a id="listkricycles"></a>`listKriCycles` | `GET /kri-cycles` | `-` → `*KriCycle` | `kri.view` | Read reporting cycles and coverage |
| <a id="createkricycle"></a>`createKriCycle` | `POST /kri-cycles` | `KriCycleWrite` → `KriCycle` | `kri.edit` | Create branch cycle draft |
| <a id="updatekricycle"></a>`updateKriCycle` | `PATCH /kri-cycles/{cycleId}` | `KriCycleWrite` → `KriCycle` | `kri.edit` | Save dates, branch population and exact question revisions |
| <a id="publishkricycle"></a>`publishKriCycle` | `POST /kri-cycles/{cycleId}/publication` | `DecisionInput` → `KriCycle` | `kri.submit` | Publish cycle and eligible return slots |
| <a id="listkrireturns"></a>`listKriReturns` | `GET /kri-returns` | `-` → `*KriReturn` | `kri.view` | Read scoped branch return progress |
| <a id="readkrireturn"></a>`readKriReturn` | `GET /kri-returns/{returnId}` | `-` → `KriReturn` | `kri.view` | Read matrix, pinned questions and submission history |
| <a id="savekrireturn"></a>`saveKriReturn` | `PUT /kri-returns/{returnId}/draft` | `KriReturnWrite` → `KriReturn` | `kri.edit` | Save draft grid and reasoned exceptions |
| <a id="advancekrireturn"></a>`advanceKriReturn` | `POST /kri-returns/{returnId}/transitions` | `ReviewTransition` → `KriReturn` | `kri.workflow` | Submit, return or accept exact branch return |
| <a id="exportkri"></a>`exportKri` | `GET /kri-exports` | `-` → `$csv` | `kri.export` | Export question mapping, applied cohort or exact return |
| <a id="discardkricycle"></a>`discardKriCycle` | `DELETE /kri-cycles/{cycleId}` | `-` → `-` | `kri.edit` | Discard only an unpublished and unused draft |
| <a id="readkricycle"></a>`readKriCycle` | `GET /kri-cycles/{cycleId}` | `-` → `KriCycle` | `kri.view` | Read cycle, pinned questions and branch population |

## losses

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listlossevents"></a>`listLossEvents` | `GET /loss-events` | `-` → `*LossEvent` | `risks.view` | Read scoped loss register and draft status |
| <a id="createloss"></a>`createLoss` | `POST /loss-events` | `LossWriteCreate` → `LossEvent` | `risks.edit` | Create event draft |
| <a id="readloss"></a>`readLoss` | `GET /loss-events/{lossId}` | `-` → `LossEvent` | `risks.view` | Read event, revisions and recovery ledger |
| <a id="saveloss"></a>`saveLoss` | `PATCH /loss-events/{lossId}` | `LossWrite` → `LossEvent` | `risks.edit` | Save draft or prepare accepted-record correction |
| <a id="advanceloss"></a>`advanceLoss` | `POST /loss-events/{lossId}/transitions` | `LossTransition` → `LossEvent` | `risks.workflow` | Submit, return, accept, correct, close or reopen |
| <a id="recordlossreceipt"></a>`recordLossReceipt` | `POST /loss-events/{lossId}/receipts` | `LossReceiptWrite` → `LossReceipt` | `risks.edit` | Register recovery receipt |
| <a id="decidelossreceipt"></a>`decideLossReceipt` | `POST /loss-receipts/{receiptId}/decision` | `DecisionInput` → `LossReceipt` | `risks.approve` | Independently verify or reject receipt |
| <a id="recordlossreversal"></a>`recordLossReversal` | `POST /loss-receipts/{receiptId}/reversals` | `LossReversalWrite` → `LossReversal` | `risks.edit` | Register separate reversal proposal |
| <a id="decidelossreversal"></a>`decideLossReversal` | `POST /loss-reversals/{reversalId}/decision` | `DecisionInput` → `LossReversal` | `risks.approve` | Independently review reversal |
| <a id="saverecoveryestimate"></a>`saveRecoveryEstimate` | `POST /loss-events/{lossId}/recovery-estimates` | `RecoveryEstimateWrite` → `LossEvent` | `risks.edit` | Record prospective recovery separately from cash |
| <a id="downloadlosstemplate"></a>`downloadLossTemplate` | `GET /loss-imports/template` | `-` → `$csv` | `risks.edit` | Read registered worksheet template |
| <a id="createlossimport"></a>`createLossImport` | `POST /loss-imports` | `ImportWrite` → `LossImport` | `risks.edit` | Validate staged worksheet and prepare import review |
| <a id="readlossimport"></a>`readLossImport` | `GET /loss-imports/{importId}` | `-` → `LossImport` | `risks.view` | Read missing, duplicate and valid rows |
| <a id="commitlossimport"></a>`commitLossImport` | `POST /loss-imports/{importId}/commit` | `ImportCommit` → `LossImport` | `risks.edit` | Create draft records for approved rows once |
| <a id="exportlossevents"></a>`exportLossEvents` | `GET /loss-events/export` | `-` → `$csv` | `risks.export` | Export scoped accepted register slice |
| <a id="readlossanalytics"></a>`readLossAnalytics` | `GET /analytics/losses` | `-` → `AnalyticsView` | `reports.view` | Compute cohorts and separate cash timing in selected currency |
| <a id="exportlossanalytics"></a>`exportLossAnalytics` | `GET /analytics/losses/export` | `-` → `$csv` | `reports.export` | Export exact applied event or receipt cohort |
| <a id="discardlossdraft"></a>`discardLossDraft` | `DELETE /loss-events/{lossId}/draft` | `-` → `-` | `risks.edit` | Discard unpublished draft or pending correction |
| <a id="savelossimportmapping"></a>`saveLossImportMapping` | `PATCH /loss-imports/{importId}` | `ImportMapping` → `LossImport` | `risks.edit` | Apply worksheet column mapping and revalidate staging |

## documents

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listfolders"></a>`listFolders` | `GET /document-folders` | `-` → `*Folder` | `documents.view` | Read accessible document folder tree |
| <a id="createfolder"></a>`createFolder` | `POST /document-folders` | `FolderInput` → `Folder` | `documents.manage` | Create scoped catalog folder with unique key |
| <a id="listdocuments"></a>`listDocuments` | `GET /documents` | `-` → `*Document` | `documents.view` | List authorized catalog entries and applied filters |
| <a id="createdocument"></a>`createDocument` | `POST /documents` | `CreateDocumentCreate` → `Document` | `documents.edit` | Commit new metadata and finalized upload |
| <a id="readdocument"></a>`readDocument` | `GET /documents/{documentId}` | `-` → `Document` | `documents.view` | Read catalog detail, head and provenance |
| <a id="updatedocument"></a>`updateDocument` | `PATCH /documents/{documentId}` | `DocumentPatch` → `Document` | `documents.edit` | Change metadata or folder with receipt and applied reason |
| <a id="advancedocument"></a>`advanceDocument` | `POST /documents/{documentId}/transitions` | `DocumentTransition` → `Document` | `documents.workflow` | Archive or restore according to dependent pinned decisions |
| <a id="bulkdocuments"></a>`bulkDocuments` | `POST /document-batches` | `DocumentBatch` → `BatchResult` | `documents.workflow` | Move, archive or restore selected documents |
| <a id="listdocumentversions"></a>`listDocumentVersions` | `GET /documents/{documentId}/versions` | `-` → `*DocumentVersion` | `documents.view` | Read immutable version history |
| <a id="createdocumentversion"></a>`createDocumentVersion` | `POST /documents/{documentId}/versions` | `NewVersion` → `DocumentVersion` | `documents.edit` | Publish a new file version from clean staged bytes |
| <a id="readdocumentversion"></a>`readDocumentVersion` | `GET /document-versions/{versionId}` | `-` → `DocumentVersion` | `documents.view` | Read exact file facts |
| <a id="readdocumentpreview"></a>`readDocumentPreview` | `GET /document-versions/{versionId}/preview` | `-` → `Preview` | `documents.view` | Read safe bounded preview and truncation facts |
| <a id="downloaddocumentversion"></a>`downloadDocumentVersion` | `GET /document-versions/{versionId}/content` | `-` → `$binary` | `documents.export` | Deliver authorized original bytes and exact digest |
| <a id="comparedocumentversions"></a>`compareDocumentVersions` | `GET /document-versions/{versionId}/comparison` | `-` → `PreviewComparison` | `documents.view` | Compare exact authorized versions of same document |
| <a id="createupload"></a>`createUpload` | `POST /file-uploads` | `UploadIntent` → `Upload` | `domain.edit` | Prepare quarantined upload session for an authorized purpose |
| <a id="uploadbytes"></a>`uploadBytes` | `PUT /file-uploads/{uploadId}/content` | `$binary` → `Upload` | `domain.edit` | Stream verified bytes into quarantine |
| <a id="readupload"></a>`readUpload` | `GET /file-uploads/{uploadId}` | `-` → `Upload` | `domain.view` | Poll byte verification and scan gate |
| <a id="cancelupload"></a>`cancelUpload` | `DELETE /file-uploads/{uploadId}` | `-` → `-` | `domain.edit` | Abandon uncommitted upload |
| <a id="linkdocument"></a>`linkDocument` | `POST /document-links` | `DocumentLinkInput` → `DocumentLink` | `domain.edit` | Pin exact document version to authorized subject revision |
| <a id="listevidence"></a>`listEvidence` | `GET /evidence-reviews` | `-` → `*EvidenceView` | `documents.view` | Read contextual evidence within canonical catalog |
| <a id="readevidence"></a>`readEvidence` | `GET /evidence-reviews/{evidenceId}` | `-` → `EvidenceView` | `documents.view` | Read exact source, freshness and decisions |
| <a id="decideevidence"></a>`decideEvidence` | `POST /evidence-reviews/{evidenceId}/decisions` | `DecisionInput` → `EvidenceView` | `documents.approve` | Accept, challenge or return contextual evidence |
| <a id="exportdocuments"></a>`exportDocuments` | `GET /documents/export` | `-` → `$csv` | `documents.export` | Export selected visible metadata |

## approvals

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listapprovals"></a>`listApprovals` | `GET /approval-requests` | `-` → `*Approval` | `documents.view` | Read scoped approval queue |
| <a id="createapproval"></a>`createApproval` | `POST /approval-requests` | `ApprovalInput` → `Approval` | `documents.edit` | Save prepared routing and file selection |
| <a id="readapproval"></a>`readApproval` | `GET /approval-requests/{approvalId}` | `-` → `Approval` | `documents.view` | Read prepare or frozen review snapshot |
| <a id="updateapproval"></a>`updateApproval` | `PATCH /approval-requests/{approvalId}` | `ApprovalInput` → `Approval` | `documents.edit` | Change unsubmitted routing and exact files |
| <a id="advanceapproval"></a>`advanceApproval` | `POST /approval-requests/{approvalId}/transitions` | `ApprovalTransition` → `Approval` | `documents.workflow` | Submit, withdraw or decide assigned review/sign-off step |
| <a id="exportapproval"></a>`exportApproval` | `GET /approval-requests/{approvalId}/export` | `-` → `$json` | `documents.export` | Export frozen snapshot and allowed metadata |
| <a id="discardapprovaldraft"></a>`discardApprovalDraft` | `DELETE /approval-requests/{approvalId}/draft` | `-` → `-` | `documents.edit` | Discard unsubmitted routing draft |

## privacy

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="readprivacyoverview"></a>`readPrivacyOverview` | `GET /privacy/overview` | `-` → `AnalyticsView` | `vendors.view` | Read scoped privacy activity, DPIA and case counters |
| <a id="listactivities"></a>`listActivities` | `GET /processing-activities` | `-` → `*ProcessingActivity` | `vendors.view` | Read scoped processing register and drafts |
| <a id="createactivity"></a>`createActivity` | `POST /processing-activities` | `ProcessingWriteCreate` → `ProcessingActivity` | `vendors.edit` | Start registration draft |
| <a id="readactivity"></a>`readActivity` | `GET /processing-activities/{activityId}` | `-` → `ProcessingActivity` | `vendors.view` | Read current published activity and exact links |
| <a id="createactivityversion"></a>`createActivityVersion` | `POST /processing-activities/{activityId}/versions` | `ProcessingWrite` → `ActivityVersion` | `vendors.edit` | Prepare proposed revision |
| <a id="readactivityversion"></a>`readActivityVersion` | `GET /activity-versions/{versionId}` | `-` → `ActivityVersion` | `vendors.view` | Read exact version, differences and decisions |
| <a id="saveactivityversion"></a>`saveActivityVersion` | `PATCH /activity-versions/{versionId}` | `ProcessingWrite` → `ActivityVersion` | `vendors.edit` | Save stepwise draft without replacing published version |
| <a id="advanceactivityversion"></a>`advanceActivityVersion` | `POST /activity-versions/{versionId}/transitions` | `ReviewTransition` → `ActivityVersion` | `vendors.workflow` | Submit, return or publish independent review |
| <a id="exportactivities"></a>`exportActivities` | `GET /processing-activities/export` | `-` → `$csv` | `vendors.export` | Export scoped processing register or exact revision provenance |
| <a id="listdpias"></a>`listDpias` | `GET /dpias` | `-` → `*Dpia` | `vendors.view` | Browse scoped DPIA assessments |
| <a id="createdpia"></a>`createDpia` | `POST /dpias` | `DpiaWriteCreate` → `Dpia` | `vendors.edit` | Prepare scoped DPIA draft |
| <a id="readdpia"></a>`readDpia` | `GET /dpias/{dpiaId}` | `-` → `Dpia` | `vendors.view` | Read exact activity context and mitigations |
| <a id="savedpia"></a>`saveDpia` | `PATCH /dpias/{dpiaId}` | `DpiaWrite` → `Dpia` | `vendors.edit` | Persist draft risk and mitigations |
| <a id="advancedpia"></a>`advanceDpia` | `POST /dpias/{dpiaId}/transitions` | `ReviewTransition` → `Dpia` | `vendors.workflow` | Submit, return, accept or record eligible mitigation outcome |
| <a id="listprivacycases"></a>`listPrivacyCases` | `GET /privacy-cases` | `-` → `*PrivacyCase` | `vendors.view` | Browse scoped cases and timing |
| <a id="createprivacycase"></a>`createPrivacyCase` | `POST /privacy-cases` | `PrivacyCaseWriteCreate` → `PrivacyCase` | `vendors.edit` | Start case intake draft |
| <a id="readprivacycase"></a>`readPrivacyCase` | `GET /privacy-cases/{caseId}` | `-` → `PrivacyCase` | `vendors.view` | Read authorized timeline, tasks and sensitive data projection |
| <a id="saveprivacycase"></a>`savePrivacyCase` | `PATCH /privacy-cases/{caseId}` | `PrivacyCaseWrite` → `PrivacyCase` | `vendors.edit` | Persist intake or investigation notes |
| <a id="advanceprivacycase"></a>`advancePrivacyCase` | `POST /privacy-cases/{caseId}/transitions` | `CaseTransition` → `PrivacyCase` | `vendors.workflow` | Submit, escalate, decide, close or reopen subject to policy |
| <a id="discardprivacydraft"></a>`discardPrivacyDraft` | `DELETE /privacy-drafts/{draftId}` | `-` → `-` | `vendors.edit` | Discard only an unpublished scoped privacy draft |

## work

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listwork"></a>`listWork` | `GET /work-items` | `-` → `*WorkItem` | `source.view` | Read queue, owner, lane, type and search |
| <a id="creatework"></a>`createWork` | `POST /work-items` | `WorkWrite` → `WorkItem` | `source.edit` | Create accountable remediation with current source scope |
| <a id="readwork"></a>`readWork` | `GET /work-items/{workId}` | `-` → `WorkItem` | `source.view` | Read exact task and allowed source actions |
| <a id="advancework"></a>`advanceWork` | `POST /work-items/{workId}/transitions` | `WorkTransition` → `WorkItem` | `source.workflow` | Complete, challenge or reopen authorized task |

## inbox

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listnotifications"></a>`listNotifications` | `GET /notifications` | `-` → `*Notification` | `self` | Read actor mailbox and authoritative filter counts |
| <a id="readnotification"></a>`readNotification` | `GET /notifications/{receiptId}` | `-` → `Notification` | `self` | Read recipient receipt and authorized source context |
| <a id="updatenotification"></a>`updateNotification` | `PATCH /notifications/{receiptId}` | `NotificationPatch` → `Notification` | `self` | Set read, archive, acknowledgement or snooze |
| <a id="bulknotifications"></a>`bulkNotifications` | `POST /notification-batches` | `NotificationBatch` → `BatchResult` | `self` | Apply action to explicit visible receipt IDs |
| <a id="createnotificationfollowup"></a>`createNotificationFollowUp` | `POST /notifications/{receiptId}/follow-up` | `WorkWrite` → `WorkItem` | `source.edit` | Create linked ordinary work item once |
| <a id="readnotificationpreferences"></a>`readNotificationPreferences` | `GET /notification-preferences` | `-` → `NotificationPreferences` | `self` | Read categories, channels, quiet hours and defaults |
| <a id="updatenotificationpreferences"></a>`updateNotificationPreferences` | `PUT /notification-preferences` | `NotificationPreferencesWrite` → `NotificationPreferences` | `self` | Update preferences while honoring mandatory classes |
| <a id="creatediscussion"></a>`createDiscussion` | `POST /discussions` | `DiscussionInput` → `Thread` | `source.view` | Start permitted source thread and recipient mentions |
| <a id="readdiscussion"></a>`readDiscussion` | `GET /discussions/{threadId}` | `-` → `Thread` | `source.view` | Read scoped messages and thread state |
| <a id="postdiscussionmessage"></a>`postDiscussionMessage` | `POST /discussions/{threadId}/messages` | `MessageInput` → `Thread` | `source.view` | Reply with authorized recipient mentions |
| <a id="resolvediscussion"></a>`resolveDiscussion` | `POST /discussions/{threadId}/resolution` | `DecisionInput` → `Thread` | `source.workflow` | Resolve thread subject to source rule |

## governance

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listroles"></a>`listRoles` | `GET /roles` | `-` → `*Role` | `access.view` | Read role catalog and comparator |
| <a id="readrole"></a>`readRole` | `GET /roles/{roleId}` | `-` → `Role` | `access.view` | Read exact role revision and capability matrix |
| <a id="listpeopleaccess"></a>`listPeopleAccess` | `GET /people-access` | `-` → `*PersonAccess` | `access.view` | Read scoped people and assignments including review dates |
| <a id="listaccesschanges"></a>`listAccessChanges` | `GET /access-change-requests` | `-` → `*AccessChange` | `access.view` | Read role and assignment changes ready for review |
| <a id="createaccesschange"></a>`createAccessChange` | `POST /access-change-requests` | `AccessChangeInput` → `AccessChange` | `access.edit` | Prepare role, assignment or direct rule proposal |
| <a id="readaccesschange"></a>`readAccessChange` | `GET /access-change-requests/{changeId}` | `-` → `AccessChange` | `access.view` | Read before and proposed policy comparison |
| <a id="saveaccesschange"></a>`saveAccessChange` | `PATCH /access-change-requests/{changeId}` | `AccessChangeInput` → `AccessChange` | `access.edit` | Save draft or confirmed changes |
| <a id="advanceaccesschange"></a>`advanceAccessChange` | `POST /access-change-requests/{changeId}/transitions` | `AccessTransition` → `AccessChange` | `access.workflow` | Submit, review, accept or reject allowed access change |
| <a id="evaluateaccess"></a>`evaluateAccess` | `POST /access-evaluations` | `AccessEvaluationInput` → `AccessView` | `access.view` | Simulate dated access without assuming caller identity |
| <a id="exportaccess"></a>`exportAccess` | `GET /people-access/export` | `-` → `$json` | `access.export` | Export redacted scoped access register |
| <a id="discardaccessdraft"></a>`discardAccessDraft` | `DELETE /access-change-requests/{changeId}/draft` | `-` → `-` | `access.edit` | Discard unsubmitted proposal |

## escalation

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listescalationpolicies"></a>`listEscalationPolicies` | `GET /escalation-policies` | `-` → `*EscalationPolicy` | `escalation.view` | Read scoped policy catalog and simulation entry |
| <a id="createescalationpolicy"></a>`createEscalationPolicy` | `POST /escalation-policies` | `EscalationWriteCreate` → `EscalationPolicy` | `escalation.edit` | Start versioned policy draft |
| <a id="readescalationpolicy"></a>`readEscalationPolicy` | `GET /escalation-policies/{policyId}` | `-` → `EscalationPolicy` | `escalation.view` | View policy, timing, triggers and levels |
| <a id="saveescalationpolicy"></a>`saveEscalationPolicy` | `PATCH /escalation-policies/{policyId}` | `EscalationWrite` → `EscalationPolicy` | `escalation.edit` | Save ordered levels, fallback and stop rule |
| <a id="publishescalationpolicy"></a>`publishEscalationPolicy` | `POST /escalation-policies/{policyId}/publication` | `DecisionInput` → `EscalationPolicy` | `escalation.manage` | Activate allowed policy revision |
| <a id="simulateescalation"></a>`simulateEscalation` | `POST /escalation-simulations` | `SimulationInput` → `SimulationView` | `escalation.view` | Return deterministic test trace without dispatch |
| <a id="discardescalationdraft"></a>`discardEscalationDraft` | `DELETE /escalation-policies/{policyId}/draft` | `-` → `-` | `escalation.edit` | Discard unactivated revision |

## reports

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="readreportanalytics"></a>`readReportAnalytics` | `GET /analytics/reports` | `-` → `AnalyticsView` | `reports.view` | Read authorized applied perspective and metric definitions |
| <a id="exportreportanalytics"></a>`exportReportAnalytics` | `GET /analytics/reports/export` | `-` → `$csv` | `reports.export` | Export live, brief or source projection with applied filters |
| <a id="listsavedviews"></a>`listSavedViews` | `GET /saved-report-views` | `-` → `*SavedView` | `reports.view` | Read accessible saved live views |
| <a id="savereportview"></a>`saveReportView` | `POST /saved-report-views` | `SavedViewWrite` → `SavedView` | `reports.view` | Save applied filters for the actor |
| <a id="listreportpacks"></a>`listReportPacks` | `GET /report-packs` | `-` → `*ReportPack` | `reports.view` | Read report library and draft status |
| <a id="createreportpack"></a>`createReportPack` | `POST /report-packs` | `ReportCreate` → `ReportPack` | `reports.edit` | Capture scoped source cohort and prepare draft |
| <a id="readreportpack"></a>`readReportPack` | `GET /report-packs/{packId}` | `-` → `ReportPack` | `reports.view` | Read draft or immutable publication and decisions |
| <a id="savereportpack"></a>`saveReportPack` | `PATCH /report-packs/{packId}` | `ReportPatch` → `ReportPack` | `reports.edit` | Update commentary and accountable decisions without replacing snapshot |
| <a id="publishreportpack"></a>`publishReportPack` | `POST /report-packs/{packId}/publication` | `DecisionInput` → `ReportPack` | `reports.submit` | Freeze permitted pack and current complete scope check |
| <a id="exportreportpack"></a>`exportReportPack` | `GET /report-packs/{packId}/export` | `-` → `$json` | `reports.export` | Export frozen authorized payload |
| <a id="copypacktodocuments"></a>`copyPackToDocuments` | `POST /report-packs/{packId}/document-copies` | `PackCopy` → `Document` | `reports.export+documents.edit` | Create document from authorized published pack |

## monitoring

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="listintegrations"></a>`listIntegrations` | `GET /integrations` | `-` → `*Integration` | `programs.view` | Read adapter metadata and capabilities |
| <a id="readintegration"></a>`readIntegration` | `GET /integrations/{integrationId}` | `-` → `Integration` | `programs.view` | Read approved connector metadata and recent runs |
| <a id="listcheckruns"></a>`listCheckRuns` | `GET /check-runs` | `-` → `*CheckRun` | `programs.view` | Read status, observations and source provenance |
| <a id="readcheckrun"></a>`readCheckRun` | `GET /check-runs/{runId}` | `-` → `CheckRun` | `programs.view` | Read one authorized technical result |
| <a id="createcheckrun"></a>`createCheckRun` | `POST /check-runs` | `CheckRunInput` → `CheckRun` | `programs.edit` · O11 | Request approved manual verification run |
| <a id="exportcheckrun"></a>`exportCheckRun` | `GET /check-runs/{runId}/export` | `-` → `$json` | `programs.export` | Download redacted technical run results |
| <a id="readdatahealth"></a>`readDataHealth` | `GET /data-health` | `-` → `*QualityFinding` | `reports.view` | Read scoped integrity findings and coverage |
| <a id="exportdatahealth"></a>`exportDataHealth` | `GET /data-health/export` | `-` → `$csv` | `reports.export` | Export findings for same current scope |

## copilot

| Operation ID | Method and path | Request → response | Policy and approval | Behavior |
| --- | --- | --- | --- | --- |
| <a id="readcopilotcontext"></a>`readCopilotContext` | `GET /copilot/context` | `-` → `CopilotContext` | `source.view` · O15 | Conditional O15 scoped deterministic facts for the local panel |

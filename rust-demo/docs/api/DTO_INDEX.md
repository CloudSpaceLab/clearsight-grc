# Request and response DTO index

These field names are the frontend adapter contract. Resource versions are opaque ETags on versioned endpoints and visible integer revisions for record context/batch operations. See the [OpenAPI schemas](openapi.yaml) for required fields, closed object shapes, union branches, formats and typed pages. Client draft input state is separate from a persisted response. No active model is serialized directly.

## auth

| Operation ID | Request | Response |
| --- | --- | --- |
| [authBootstrap](ENDPOINTS.md#authbootstrap) | `-` | `Csrf` |
| [login](ENDPOINTS.md#login) | `Login` | `SessionView` |
| [readSession](ENDPOINTS.md#readsession) | `-` | `SessionView` |
| [logout](ENDPOINTS.md#logout) | `-` | `-` |
| [requestPasswordReset](ENDPOINTS.md#requestpasswordreset) | `EmailRequest` | `-` |
| [resetPassword](ENDPOINTS.md#resetpassword) | `ResetPassword` | `-` |
| [changePassword](ENDPOINTS.md#changepassword) | `ChangePassword` | `-` |
| [acceptInvitation](ENDPOINTS.md#acceptinvitation) | `AcceptInvitation` | `SessionView` |
| [verifyEmail](ENDPOINTS.md#verifyemail) | `TokenRequest` | `-` |

## shell

| Operation ID | Request | Response |
| --- | --- | --- |
| [bootstrapWorkspace](ENDPOINTS.md#bootstrapworkspace) | `-` | `Bootstrap` |
| [listLocations](ENDPOINTS.md#listlocations) | `-` | `*Location` |
| [searchWorkspace](ENDPOINTS.md#searchworkspace) | `-` | `*SearchHit` |

## workspace

| Operation ID | Request | Response |
| --- | --- | --- |
| [readWorkspace](ENDPOINTS.md#readworkspace) | `-` | `WorkspaceView` |
| [readMyAccess](ENDPOINTS.md#readmyaccess) | `-` | `AccessView` |
| [updatePreferences](ENDPOINTS.md#updatepreferences) | `PreferencesPatch` | `Preferences` |

## setup

| Operation ID | Request | Response |
| --- | --- | --- |
| [readWorkspaceSettings](ENDPOINTS.md#readworkspacesettings) | `-` | `SettingsView` |
| [listAuditEvents](ENDPOINTS.md#listauditevents) | `-` | `*AuditView` |
| [createSetupDraft](ENDPOINTS.md#createsetupdraft) | `SetupWriteCreate` | `SetupDraft` |
| [readSetupDraft](ENDPOINTS.md#readsetupdraft) | `-` | `SetupDraft` |
| [updateSetupDraft](ENDPOINTS.md#updatesetupdraft) | `SetupWrite` | `SetupDraft` |
| [discardSetupDraft](ENDPOINTS.md#discardsetupdraft) | `-` | `-` |

## dashboard

| Operation ID | Request | Response |
| --- | --- | --- |
| [readDashboard](ENDPOINTS.md#readdashboard) | `-` | `AnalyticsView` |
| [readInsightDetail](ENDPOINTS.md#readinsightdetail) | `-` | `AnalyticsView` |
| [exportInsightDetail](ENDPOINTS.md#exportinsightdetail) | `-` | `$csv` |

## frameworks

| Operation ID | Request | Response |
| --- | --- | --- |
| [listFrameworks](ENDPOINTS.md#listframeworks) | `-` | `*Framework` |
| [readEdition](ENDPOINTS.md#readedition) | `-` | `FrameworkEdition` |
| [createAdoption](ENDPOINTS.md#createadoption) | `AdoptionCreate` | `Program` |
| [updateAdoption](ENDPOINTS.md#updateadoption) | `AdoptionPatch` | `Program` |
| [publishAdoption](ENDPOINTS.md#publishadoption) | `DecisionInput` | `Program` |

## programs

| Operation ID | Request | Response |
| --- | --- | --- |
| [listPrograms](ENDPOINTS.md#listprograms) | `-` | `*Program` |
| [readProgram](ENDPOINTS.md#readprogram) | `-` | `Program` |
| [listProgramRequirements](ENDPOINTS.md#listprogramrequirements) | `-` | `*RequirementView` |
| [readRequirementReview](ENDPOINTS.md#readrequirementreview) | `-` | `RequirementView` |
| [decideRequirement](ENDPOINTS.md#deciderequirement) | `RequirementDecision` | `RequirementView` |
| [exportPrograms](ENDPOINTS.md#exportprograms) | `-` | `$csv` |

## forms

| Operation ID | Request | Response |
| --- | --- | --- |
| [listForms](ENDPOINTS.md#listforms) | `-` | `*Form` |
| [createForm](ENDPOINTS.md#createform) | `FormCreate` | `Form` |
| [readForm](ENDPOINTS.md#readform) | `-` | `Form` |
| [readFormRevision](ENDPOINTS.md#readformrevision) | `-` | `FormRevision` |
| [updateFormRevision](ENDPOINTS.md#updateformrevision) | `FormWrite` | `FormRevision` |
| [publishForm](ENDPOINTS.md#publishform) | `DecisionInput` | `FormRevision` |

## assessments

| Operation ID | Request | Response |
| --- | --- | --- |
| [listAssignments](ENDPOINTS.md#listassignments) | `-` | `*Assignment` |
| [createAssignment](ENDPOINTS.md#createassignment) | `AssignmentInput` | `Assignment` |
| [readAssignment](ENDPOINTS.md#readassignment) | `-` | `Assignment` |
| [updateAssignment](ENDPOINTS.md#updateassignment) | `AssignmentPatch` | `Assignment` |
| [listCycles](ENDPOINTS.md#listcycles) | `-` | `*AssessmentCycle` |
| [startCycle](ENDPOINTS.md#startcycle) | `DecisionInput` | `AssessmentCycle` |
| [readCycle](ENDPOINTS.md#readcycle) | `-` | `AssessmentCycle` |
| [saveCycle](ENDPOINTS.md#savecycle) | `AnswerWrite` | `AssessmentCycle` |
| [submitCycle](ENDPOINTS.md#submitcycle) | `SubmissionInput` | `Submission` |
| [readSubmission](ENDPOINTS.md#readsubmission) | `-` | `Submission` |
| [decideSubmission](ENDPOINTS.md#decidesubmission) | `DecisionInput` | `Submission` |
| [exportAssessments](ENDPOINTS.md#exportassessments) | `-` | `$csv` |
| [readAssessmentInsights](ENDPOINTS.md#readassessmentinsights) | `-` | `AnalyticsView` |
| [exportAssessmentInsights](ENDPOINTS.md#exportassessmentinsights) | `-` | `$csv` |

## external

| Operation ID | Request | Response |
| --- | --- | --- |
| [listExternalRequests](ENDPOINTS.md#listexternalrequests) | `-` | `*ExternalRequest` |
| [createExternalRequest](ENDPOINTS.md#createexternalrequest) | `ExternalRequestInput` | `ExternalRequest` |
| [readExternalRequest](ENDPOINTS.md#readexternalrequest) | `-` | `ExternalRequest` |
| [updateExternalRequest](ENDPOINTS.md#updateexternalrequest) | `ExternalRequestPatch` | `ExternalRequest` |
| [issueExternalRequest](ENDPOINTS.md#issueexternalrequest) | `DecisionInput` | `ExternalRequest` |
| [downloadExternalPackage](ENDPOINTS.md#downloadexternalpackage) | `-` | `$html` |
| [inspectExternalReceipt](ENDPOINTS.md#inspectexternalreceipt) | `ReceiptInput` | `ReceiptInspection` |
| [importExternalReceipt](ENDPOINTS.md#importexternalreceipt) | `ReceiptCommit` | `AssessmentCycle` |
| [revokeExternalRequest](ENDPOINTS.md#revokeexternalrequest) | `DecisionInput` | `ExternalRequest` |
| [reissueExternalRequest](ENDPOINTS.md#reissueexternalrequest) | `ExternalRequestPatch` | `ExternalRequest` |

## vendors

| Operation ID | Request | Response |
| --- | --- | --- |
| [listVendors](ENDPOINTS.md#listvendors) | `-` | `*Vendor` |
| [listEngagements](ENDPOINTS.md#listengagements) | `-` | `*Engagement` |
| [readEngagement](ENDPOINTS.md#readengagement) | `-` | `Engagement` |
| [listVendorDossiers](ENDPOINTS.md#listvendordossiers) | `-` | `*VendorDossier` |
| [createVendorDossier](ENDPOINTS.md#createvendordossier) | `VendorDraft` | `VendorDossier` |
| [readVendorDossier](ENDPOINTS.md#readvendordossier) | `-` | `VendorDossier` |
| [updateVendorDossier](ENDPOINTS.md#updatevendordossier) | `VendorDraft` | `VendorDossier` |
| [discardVendorDossier](ENDPOINTS.md#discardvendordossier) | `-` | `-` |
| [advanceVendorDossier](ENDPOINTS.md#advancevendordossier) | `VendorTransition` | `VendorDossier` |
| [updateDiligence](ENDPOINTS.md#updatediligence) | `DiligencePatch` | `VendorDossier` |
| [advanceEngagement](ENDPOINTS.md#advanceengagement) | `EngagementTransition` | `Engagement` |

## risks

| Operation ID | Request | Response |
| --- | --- | --- |
| [listRisks](ENDPOINTS.md#listrisks) | `-` | `*Risk` |
| [createRisk](ENDPOINTS.md#createrisk) | `RiskWriteCreate` | `Risk` |
| [readRisk](ENDPOINTS.md#readrisk) | `-` | `Risk` |
| [updateRisk](ENDPOINTS.md#updaterisk) | `RiskWrite` | `Risk` |
| [readRiskMatrix](ENDPOINTS.md#readriskmatrix) | `-` | `AnalyticsView` |

## rcsa

| Operation ID | Request | Response |
| --- | --- | --- |
| [listRcsaCycles](ENDPOINTS.md#listrcsacycles) | `-` | `*RcsaCycle` |
| [createRcsaCycle](ENDPOINTS.md#creatercsacycle) | `RcsaCycleWrite` | `RcsaCycle` |
| [readRcsaCycle](ENDPOINTS.md#readrcsacycle) | `-` | `RcsaCycle` |
| [readRcsaReview](ENDPOINTS.md#readrcsareview) | `-` | `RcsaReview` |
| [saveRcsaReview](ENDPOINTS.md#savercsareview) | `RcsaReviewWrite` | `RcsaReview` |
| [advanceRcsaReview](ENDPOINTS.md#advancercsareview) | `ReviewTransition` | `RcsaReview` |

## controls

| Operation ID | Request | Response |
| --- | --- | --- |
| [listControls](ENDPOINTS.md#listcontrols) | `-` | `*Control` |
| [createControl](ENDPOINTS.md#createcontrol) | `ControlWriteCreate` | `Control` |
| [readControl](ENDPOINTS.md#readcontrol) | `-` | `Control` |
| [updateControl](ENDPOINTS.md#updatecontrol) | `ControlWrite` | `Control` |
| [listControlTests](ENDPOINTS.md#listcontroltests) | `-` | `*ControlTest` |
| [createControlTest](ENDPOINTS.md#createcontroltest) | `ControlTestWrite` | `ControlTest` |
| [readControlTest](ENDPOINTS.md#readcontroltest) | `-` | `ControlTest` |
| [saveControlTest](ENDPOINTS.md#savecontroltest) | `ControlTestWrite` | `ControlTest` |
| [advanceControlTest](ENDPOINTS.md#advancecontroltest) | `ReviewTransition` | `ControlTest` |

## kri

| Operation ID | Request | Response |
| --- | --- | --- |
| [listIndicators](ENDPOINTS.md#listindicators) | `-` | `*Indicator` |
| [createIndicator](ENDPOINTS.md#createindicator) | `IndicatorWriteCreate` | `Indicator` |
| [readIndicator](ENDPOINTS.md#readindicator) | `-` | `Indicator` |
| [updateIndicator](ENDPOINTS.md#updateindicator) | `IndicatorWrite` | `Indicator` |
| [recordObservation](ENDPOINTS.md#recordobservation) | `ObservationWrite` | `Observation` |
| [listKriQuestions](ENDPOINTS.md#listkriquestions) | `-` | `*KriQuestion` |
| [listKriCycles](ENDPOINTS.md#listkricycles) | `-` | `*KriCycle` |
| [createKriCycle](ENDPOINTS.md#createkricycle) | `KriCycleWrite` | `KriCycle` |
| [updateKriCycle](ENDPOINTS.md#updatekricycle) | `KriCycleWrite` | `KriCycle` |
| [publishKriCycle](ENDPOINTS.md#publishkricycle) | `DecisionInput` | `KriCycle` |
| [listKriReturns](ENDPOINTS.md#listkrireturns) | `-` | `*KriReturn` |
| [readKriReturn](ENDPOINTS.md#readkrireturn) | `-` | `KriReturn` |
| [saveKriReturn](ENDPOINTS.md#savekrireturn) | `KriReturnWrite` | `KriReturn` |
| [advanceKriReturn](ENDPOINTS.md#advancekrireturn) | `ReviewTransition` | `KriReturn` |
| [exportKri](ENDPOINTS.md#exportkri) | `-` | `$csv` |
| [discardKriCycle](ENDPOINTS.md#discardkricycle) | `-` | `-` |
| [readKriCycle](ENDPOINTS.md#readkricycle) | `-` | `KriCycle` |

## losses

| Operation ID | Request | Response |
| --- | --- | --- |
| [listLossEvents](ENDPOINTS.md#listlossevents) | `-` | `*LossEvent` |
| [createLoss](ENDPOINTS.md#createloss) | `LossWriteCreate` | `LossEvent` |
| [readLoss](ENDPOINTS.md#readloss) | `-` | `LossEvent` |
| [saveLoss](ENDPOINTS.md#saveloss) | `LossWrite` | `LossEvent` |
| [advanceLoss](ENDPOINTS.md#advanceloss) | `LossTransition` | `LossEvent` |
| [recordLossReceipt](ENDPOINTS.md#recordlossreceipt) | `LossReceiptWrite` | `LossReceipt` |
| [decideLossReceipt](ENDPOINTS.md#decidelossreceipt) | `DecisionInput` | `LossReceipt` |
| [recordLossReversal](ENDPOINTS.md#recordlossreversal) | `LossReversalWrite` | `LossReversal` |
| [decideLossReversal](ENDPOINTS.md#decidelossreversal) | `DecisionInput` | `LossReversal` |
| [saveRecoveryEstimate](ENDPOINTS.md#saverecoveryestimate) | `RecoveryEstimateWrite` | `LossEvent` |
| [downloadLossTemplate](ENDPOINTS.md#downloadlosstemplate) | `-` | `$csv` |
| [createLossImport](ENDPOINTS.md#createlossimport) | `ImportWrite` | `LossImport` |
| [readLossImport](ENDPOINTS.md#readlossimport) | `-` | `LossImport` |
| [commitLossImport](ENDPOINTS.md#commitlossimport) | `ImportCommit` | `LossImport` |
| [exportLossEvents](ENDPOINTS.md#exportlossevents) | `-` | `$csv` |
| [readLossAnalytics](ENDPOINTS.md#readlossanalytics) | `-` | `AnalyticsView` |
| [exportLossAnalytics](ENDPOINTS.md#exportlossanalytics) | `-` | `$csv` |
| [discardLossDraft](ENDPOINTS.md#discardlossdraft) | `-` | `-` |
| [saveLossImportMapping](ENDPOINTS.md#savelossimportmapping) | `ImportMapping` | `LossImport` |

## documents

| Operation ID | Request | Response |
| --- | --- | --- |
| [listFolders](ENDPOINTS.md#listfolders) | `-` | `*Folder` |
| [createFolder](ENDPOINTS.md#createfolder) | `FolderInput` | `Folder` |
| [listDocuments](ENDPOINTS.md#listdocuments) | `-` | `*Document` |
| [createDocument](ENDPOINTS.md#createdocument) | `CreateDocumentCreate` | `Document` |
| [readDocument](ENDPOINTS.md#readdocument) | `-` | `Document` |
| [updateDocument](ENDPOINTS.md#updatedocument) | `DocumentPatch` | `Document` |
| [advanceDocument](ENDPOINTS.md#advancedocument) | `DocumentTransition` | `Document` |
| [bulkDocuments](ENDPOINTS.md#bulkdocuments) | `DocumentBatch` | `BatchResult` |
| [listDocumentVersions](ENDPOINTS.md#listdocumentversions) | `-` | `*DocumentVersion` |
| [createDocumentVersion](ENDPOINTS.md#createdocumentversion) | `NewVersion` | `DocumentVersion` |
| [readDocumentVersion](ENDPOINTS.md#readdocumentversion) | `-` | `DocumentVersion` |
| [readDocumentPreview](ENDPOINTS.md#readdocumentpreview) | `-` | `Preview` |
| [downloadDocumentVersion](ENDPOINTS.md#downloaddocumentversion) | `-` | `$binary` |
| [compareDocumentVersions](ENDPOINTS.md#comparedocumentversions) | `-` | `PreviewComparison` |
| [createUpload](ENDPOINTS.md#createupload) | `UploadIntent` | `Upload` |
| [uploadBytes](ENDPOINTS.md#uploadbytes) | `$binary` | `Upload` |
| [readUpload](ENDPOINTS.md#readupload) | `-` | `Upload` |
| [cancelUpload](ENDPOINTS.md#cancelupload) | `-` | `-` |
| [linkDocument](ENDPOINTS.md#linkdocument) | `DocumentLinkInput` | `DocumentLink` |
| [listEvidence](ENDPOINTS.md#listevidence) | `-` | `*EvidenceView` |
| [readEvidence](ENDPOINTS.md#readevidence) | `-` | `EvidenceView` |
| [decideEvidence](ENDPOINTS.md#decideevidence) | `DecisionInput` | `EvidenceView` |
| [exportDocuments](ENDPOINTS.md#exportdocuments) | `-` | `$csv` |

## approvals

| Operation ID | Request | Response |
| --- | --- | --- |
| [listApprovals](ENDPOINTS.md#listapprovals) | `-` | `*Approval` |
| [createApproval](ENDPOINTS.md#createapproval) | `ApprovalInput` | `Approval` |
| [readApproval](ENDPOINTS.md#readapproval) | `-` | `Approval` |
| [updateApproval](ENDPOINTS.md#updateapproval) | `ApprovalInput` | `Approval` |
| [advanceApproval](ENDPOINTS.md#advanceapproval) | `ApprovalTransition` | `Approval` |
| [exportApproval](ENDPOINTS.md#exportapproval) | `-` | `$json` |
| [discardApprovalDraft](ENDPOINTS.md#discardapprovaldraft) | `-` | `-` |

## privacy

| Operation ID | Request | Response |
| --- | --- | --- |
| [readPrivacyOverview](ENDPOINTS.md#readprivacyoverview) | `-` | `AnalyticsView` |
| [listActivities](ENDPOINTS.md#listactivities) | `-` | `*ProcessingActivity` |
| [createActivity](ENDPOINTS.md#createactivity) | `ProcessingWriteCreate` | `ProcessingActivity` |
| [readActivity](ENDPOINTS.md#readactivity) | `-` | `ProcessingActivity` |
| [createActivityVersion](ENDPOINTS.md#createactivityversion) | `ProcessingWrite` | `ActivityVersion` |
| [readActivityVersion](ENDPOINTS.md#readactivityversion) | `-` | `ActivityVersion` |
| [saveActivityVersion](ENDPOINTS.md#saveactivityversion) | `ProcessingWrite` | `ActivityVersion` |
| [advanceActivityVersion](ENDPOINTS.md#advanceactivityversion) | `ReviewTransition` | `ActivityVersion` |
| [exportActivities](ENDPOINTS.md#exportactivities) | `-` | `$csv` |
| [listDpias](ENDPOINTS.md#listdpias) | `-` | `*Dpia` |
| [createDpia](ENDPOINTS.md#createdpia) | `DpiaWriteCreate` | `Dpia` |
| [readDpia](ENDPOINTS.md#readdpia) | `-` | `Dpia` |
| [saveDpia](ENDPOINTS.md#savedpia) | `DpiaWrite` | `Dpia` |
| [advanceDpia](ENDPOINTS.md#advancedpia) | `ReviewTransition` | `Dpia` |
| [listPrivacyCases](ENDPOINTS.md#listprivacycases) | `-` | `*PrivacyCase` |
| [createPrivacyCase](ENDPOINTS.md#createprivacycase) | `PrivacyCaseWriteCreate` | `PrivacyCase` |
| [readPrivacyCase](ENDPOINTS.md#readprivacycase) | `-` | `PrivacyCase` |
| [savePrivacyCase](ENDPOINTS.md#saveprivacycase) | `PrivacyCaseWrite` | `PrivacyCase` |
| [advancePrivacyCase](ENDPOINTS.md#advanceprivacycase) | `CaseTransition` | `PrivacyCase` |
| [discardPrivacyDraft](ENDPOINTS.md#discardprivacydraft) | `-` | `-` |

## work

| Operation ID | Request | Response |
| --- | --- | --- |
| [listWork](ENDPOINTS.md#listwork) | `-` | `*WorkItem` |
| [createWork](ENDPOINTS.md#creatework) | `WorkWrite` | `WorkItem` |
| [readWork](ENDPOINTS.md#readwork) | `-` | `WorkItem` |
| [advanceWork](ENDPOINTS.md#advancework) | `WorkTransition` | `WorkItem` |

## inbox

| Operation ID | Request | Response |
| --- | --- | --- |
| [listNotifications](ENDPOINTS.md#listnotifications) | `-` | `*Notification` |
| [readNotification](ENDPOINTS.md#readnotification) | `-` | `Notification` |
| [updateNotification](ENDPOINTS.md#updatenotification) | `NotificationPatch` | `Notification` |
| [bulkNotifications](ENDPOINTS.md#bulknotifications) | `NotificationBatch` | `BatchResult` |
| [createNotificationFollowUp](ENDPOINTS.md#createnotificationfollowup) | `WorkWrite` | `WorkItem` |
| [readNotificationPreferences](ENDPOINTS.md#readnotificationpreferences) | `-` | `NotificationPreferences` |
| [updateNotificationPreferences](ENDPOINTS.md#updatenotificationpreferences) | `NotificationPreferencesWrite` | `NotificationPreferences` |
| [createDiscussion](ENDPOINTS.md#creatediscussion) | `DiscussionInput` | `Thread` |
| [readDiscussion](ENDPOINTS.md#readdiscussion) | `-` | `Thread` |
| [postDiscussionMessage](ENDPOINTS.md#postdiscussionmessage) | `MessageInput` | `Thread` |
| [resolveDiscussion](ENDPOINTS.md#resolvediscussion) | `DecisionInput` | `Thread` |

## governance

| Operation ID | Request | Response |
| --- | --- | --- |
| [listRoles](ENDPOINTS.md#listroles) | `-` | `*Role` |
| [readRole](ENDPOINTS.md#readrole) | `-` | `Role` |
| [listPeopleAccess](ENDPOINTS.md#listpeopleaccess) | `-` | `*PersonAccess` |
| [listAccessChanges](ENDPOINTS.md#listaccesschanges) | `-` | `*AccessChange` |
| [createAccessChange](ENDPOINTS.md#createaccesschange) | `AccessChangeInput` | `AccessChange` |
| [readAccessChange](ENDPOINTS.md#readaccesschange) | `-` | `AccessChange` |
| [saveAccessChange](ENDPOINTS.md#saveaccesschange) | `AccessChangeInput` | `AccessChange` |
| [advanceAccessChange](ENDPOINTS.md#advanceaccesschange) | `AccessTransition` | `AccessChange` |
| [evaluateAccess](ENDPOINTS.md#evaluateaccess) | `AccessEvaluationInput` | `AccessView` |
| [exportAccess](ENDPOINTS.md#exportaccess) | `-` | `$json` |
| [discardAccessDraft](ENDPOINTS.md#discardaccessdraft) | `-` | `-` |

## escalation

| Operation ID | Request | Response |
| --- | --- | --- |
| [listEscalationPolicies](ENDPOINTS.md#listescalationpolicies) | `-` | `*EscalationPolicy` |
| [createEscalationPolicy](ENDPOINTS.md#createescalationpolicy) | `EscalationWriteCreate` | `EscalationPolicy` |
| [readEscalationPolicy](ENDPOINTS.md#readescalationpolicy) | `-` | `EscalationPolicy` |
| [saveEscalationPolicy](ENDPOINTS.md#saveescalationpolicy) | `EscalationWrite` | `EscalationPolicy` |
| [publishEscalationPolicy](ENDPOINTS.md#publishescalationpolicy) | `DecisionInput` | `EscalationPolicy` |
| [simulateEscalation](ENDPOINTS.md#simulateescalation) | `SimulationInput` | `SimulationView` |
| [discardEscalationDraft](ENDPOINTS.md#discardescalationdraft) | `-` | `-` |

## reports

| Operation ID | Request | Response |
| --- | --- | --- |
| [readReportAnalytics](ENDPOINTS.md#readreportanalytics) | `-` | `AnalyticsView` |
| [exportReportAnalytics](ENDPOINTS.md#exportreportanalytics) | `-` | `$csv` |
| [listSavedViews](ENDPOINTS.md#listsavedviews) | `-` | `*SavedView` |
| [saveReportView](ENDPOINTS.md#savereportview) | `SavedViewWrite` | `SavedView` |
| [listReportPacks](ENDPOINTS.md#listreportpacks) | `-` | `*ReportPack` |
| [createReportPack](ENDPOINTS.md#createreportpack) | `ReportCreate` | `ReportPack` |
| [readReportPack](ENDPOINTS.md#readreportpack) | `-` | `ReportPack` |
| [saveReportPack](ENDPOINTS.md#savereportpack) | `ReportPatch` | `ReportPack` |
| [publishReportPack](ENDPOINTS.md#publishreportpack) | `DecisionInput` | `ReportPack` |
| [exportReportPack](ENDPOINTS.md#exportreportpack) | `-` | `$json` |
| [copyPackToDocuments](ENDPOINTS.md#copypacktodocuments) | `PackCopy` | `Document` |

## monitoring

| Operation ID | Request | Response |
| --- | --- | --- |
| [listIntegrations](ENDPOINTS.md#listintegrations) | `-` | `*Integration` |
| [readIntegration](ENDPOINTS.md#readintegration) | `-` | `Integration` |
| [listCheckRuns](ENDPOINTS.md#listcheckruns) | `-` | `*CheckRun` |
| [readCheckRun](ENDPOINTS.md#readcheckrun) | `-` | `CheckRun` |
| [createCheckRun](ENDPOINTS.md#createcheckrun) | `CheckRunInput` | `CheckRun` |
| [exportCheckRun](ENDPOINTS.md#exportcheckrun) | `-` | `$json` |
| [readDataHealth](ENDPOINTS.md#readdatahealth) | `-` | `*QualityFinding` |
| [exportDataHealth](ENDPOINTS.md#exportdatahealth) | `-` | `$csv` |

## copilot

| Operation ID | Request | Response |
| --- | --- | --- |
| [readCopilotContext](ENDPOINTS.md#readcopilotcontext) | `-` | `CopilotContext` |

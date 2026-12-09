# Frontend interaction to API map

Operation IDs are the integration targets. The hash routes and field/control identities stay with the existing frontend. A list operation belongs to the current applied scope. A rule subject to approval remains disabled until its policy gate is resolved.

| Feature | UI route or surface | Contract operations |
| --- | --- | --- |
| [F01](../discovery/REQUIREMENTS_TRACEABILITY.md#f01) | `my-workspace` | [readWorkspace](ENDPOINTS.md#readworkspace), [bootstrapWorkspace](ENDPOINTS.md#bootstrapworkspace), [updatePreferences](ENDPOINTS.md#updatepreferences) |
| [F02](../discovery/REQUIREMENTS_TRACEABILITY.md#f02) | `my-access` | [readMyAccess](ENDPOINTS.md#readmyaccess), [listLocations](ENDPOINTS.md#listlocations) |
| [F03](../discovery/REQUIREMENTS_TRACEABILITY.md#f03) | `home` | [readDashboard](ENDPOINTS.md#readdashboard), [readInsightDetail](ENDPOINTS.md#readinsightdetail), [createWork](ENDPOINTS.md#creatework) |
| [F04](../discovery/REQUIREMENTS_TRACEABILITY.md#f04) | `insight-detail` | [readInsightDetail](ENDPOINTS.md#readinsightdetail), [exportInsightDetail](ENDPOINTS.md#exportinsightdetail), [createWork](ENDPOINTS.md#creatework) |
| [F05](../discovery/REQUIREMENTS_TRACEABILITY.md#f05) | `frameworks` | [listFrameworks](ENDPOINTS.md#listframeworks), [readEdition](ENDPOINTS.md#readedition), [createAdoption](ENDPOINTS.md#createadoption), [readProgram](ENDPOINTS.md#readprogram) |
| [F06](../discovery/REQUIREMENTS_TRACEABILITY.md#f06) | `adopt` | [readProgram](ENDPOINTS.md#readprogram), [readEdition](ENDPOINTS.md#readedition), [updateAdoption](ENDPOINTS.md#updateadoption), [publishAdoption](ENDPOINTS.md#publishadoption) |
| [F07](../discovery/REQUIREMENTS_TRACEABILITY.md#f07) | `programs` | [listPrograms](ENDPOINTS.md#listprograms), [exportPrograms](ENDPOINTS.md#exportprograms) |
| [F08](../discovery/REQUIREMENTS_TRACEABILITY.md#f08) | `program` | [readProgram](ENDPOINTS.md#readprogram), [listProgramRequirements](ENDPOINTS.md#listprogramrequirements), [listAssignments](ENDPOINTS.md#listassignments), [listEvidence](ENDPOINTS.md#listevidence), [listCheckRuns](ENDPOINTS.md#listcheckruns), [listAuditEvents](ENDPOINTS.md#listauditevents), [createAssignment](ENDPOINTS.md#createassignment) |
| [F09](../discovery/REQUIREMENTS_TRACEABILITY.md#f09) | `requirement-review` | [readRequirementReview](ENDPOINTS.md#readrequirementreview), [decideRequirement](ENDPOINTS.md#deciderequirement), [readSubmission](ENDPOINTS.md#readsubmission), [readEvidence](ENDPOINTS.md#readevidence) |
| [F10](../discovery/REQUIREMENTS_TRACEABILITY.md#f10) | `forms` | [listForms](ENDPOINTS.md#listforms), [listAssignments](ENDPOINTS.md#listassignments), [listCheckRuns](ENDPOINTS.md#listcheckruns), [createForm](ENDPOINTS.md#createform) |
| [F11](../discovery/REQUIREMENTS_TRACEABILITY.md#f11) | `form-builder` | [readForm](ENDPOINTS.md#readform), [readFormRevision](ENDPOINTS.md#readformrevision), [updateFormRevision](ENDPOINTS.md#updateformrevision), [publishForm](ENDPOINTS.md#publishform), [createAssignment](ENDPOINTS.md#createassignment) |
| [F12](../discovery/REQUIREMENTS_TRACEABILITY.md#f12) | `form-response` | [readCycle](ENDPOINTS.md#readcycle), [saveCycle](ENDPOINTS.md#savecycle), [submitCycle](ENDPOINTS.md#submitcycle), [linkDocument](ENDPOINTS.md#linkdocument), [createCheckRun](ENDPOINTS.md#createcheckrun), [readCheckRun](ENDPOINTS.md#readcheckrun) |
| [F13](../discovery/REQUIREMENTS_TRACEABILITY.md#f13) | `assessment` | [readAssignment](ENDPOINTS.md#readassignment), [readCycle](ENDPOINTS.md#readcycle), [saveCycle](ENDPOINTS.md#savecycle), [submitCycle](ENDPOINTS.md#submitcycle), [linkDocument](ENDPOINTS.md#linkdocument), [createAssignment](ENDPOINTS.md#createassignment) |
| [F14](../discovery/REQUIREMENTS_TRACEABILITY.md#f14) | `assessment-history` | [listAssignments](ENDPOINTS.md#listassignments), [listCycles](ENDPOINTS.md#listcycles), [readSubmission](ENDPOINTS.md#readsubmission), [exportAssessments](ENDPOINTS.md#exportassessments) |
| [F15](../discovery/REQUIREMENTS_TRACEABILITY.md#f15) | `assessment-review` | [readSubmission](ENDPOINTS.md#readsubmission), [decideSubmission](ENDPOINTS.md#decidesubmission), [updateAssignment](ENDPOINTS.md#updateassignment), [startCycle](ENDPOINTS.md#startcycle), [exportAssessments](ENDPOINTS.md#exportassessments) |
| [F16](../discovery/REQUIREMENTS_TRACEABILITY.md#f16) | `assessment-insights` | [readAssessmentInsights](ENDPOINTS.md#readassessmentinsights), [exportAssessmentInsights](ENDPOINTS.md#exportassessmentinsights), [saveReportView](ENDPOINTS.md#savereportview), [createReportPack](ENDPOINTS.md#createreportpack) |
| [F17](../discovery/REQUIREMENTS_TRACEABILITY.md#f17) | `external-assessments` | [listExternalRequests](ENDPOINTS.md#listexternalrequests), [listAssignments](ENDPOINTS.md#listassignments), [createExternalRequest](ENDPOINTS.md#createexternalrequest) |
| [F18](../discovery/REQUIREMENTS_TRACEABILITY.md#f18) | `external-assessment-request` | [readExternalRequest](ENDPOINTS.md#readexternalrequest), [updateExternalRequest](ENDPOINTS.md#updateexternalrequest), [issueExternalRequest](ENDPOINTS.md#issueexternalrequest), [downloadExternalPackage](ENDPOINTS.md#downloadexternalpackage), [inspectExternalReceipt](ENDPOINTS.md#inspectexternalreceipt), [importExternalReceipt](ENDPOINTS.md#importexternalreceipt), [revokeExternalRequest](ENDPOINTS.md#revokeexternalrequest), [reissueExternalRequest](ENDPOINTS.md#reissueexternalrequest), [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes), [readUpload](ENDPOINTS.md#readupload) |
| [F19](../discovery/REQUIREMENTS_TRACEABILITY.md#f19) | `vendors` | [listVendors](ENDPOINTS.md#listvendors), [listEngagements](ENDPOINTS.md#listengagements), [listVendorDossiers](ENDPOINTS.md#listvendordossiers), [createVendorDossier](ENDPOINTS.md#createvendordossier) |
| [F20](../discovery/REQUIREMENTS_TRACEABILITY.md#f20) | `vendor` | [readEngagement](ENDPOINTS.md#readengagement), [readVendorDossier](ENDPOINTS.md#readvendordossier), [listAssignments](ENDPOINTS.md#listassignments), [listApprovals](ENDPOINTS.md#listapprovals), [advanceEngagement](ENDPOINTS.md#advanceengagement) |
| [F21](../discovery/REQUIREMENTS_TRACEABILITY.md#f21) | `vendor-intake` | [createVendorDossier](ENDPOINTS.md#createvendordossier), [readVendorDossier](ENDPOINTS.md#readvendordossier), [updateVendorDossier](ENDPOINTS.md#updatevendordossier), [advanceVendorDossier](ENDPOINTS.md#advancevendordossier), [discardVendorDossier](ENDPOINTS.md#discardvendordossier) |
| [F22](../discovery/REQUIREMENTS_TRACEABILITY.md#f22) | `vendor-onboarding` | [readVendorDossier](ENDPOINTS.md#readvendordossier), [updateDiligence](ENDPOINTS.md#updatediligence), [advanceVendorDossier](ENDPOINTS.md#advancevendordossier), [advanceEngagement](ENDPOINTS.md#advanceengagement), [linkDocument](ENDPOINTS.md#linkdocument), [createApproval](ENDPOINTS.md#createapproval), [listAssignments](ENDPOINTS.md#listassignments) |
| [F23](../discovery/REQUIREMENTS_TRACEABILITY.md#f23) | `vendor-requests` | [readEngagement](ENDPOINTS.md#readengagement), [listAssignments](ENDPOINTS.md#listassignments), [createAssignment](ENDPOINTS.md#createassignment), [listExternalRequests](ENDPOINTS.md#listexternalrequests), [createExternalRequest](ENDPOINTS.md#createexternalrequest) |
| [F24](../discovery/REQUIREMENTS_TRACEABILITY.md#f24) | `vendor-review` | [readEngagement](ENDPOINTS.md#readengagement), [advanceEngagement](ENDPOINTS.md#advanceengagement) |
| [F25](../discovery/REQUIREMENTS_TRACEABILITY.md#f25) | `risks` | [listRisks](ENDPOINTS.md#listrisks), [readRiskMatrix](ENDPOINTS.md#readriskmatrix), [createSetupDraft](ENDPOINTS.md#createsetupdraft), [createRisk](ENDPOINTS.md#createrisk) |
| [F26](../discovery/REQUIREMENTS_TRACEABILITY.md#f26) | `risk` | [readRisk](ENDPOINTS.md#readrisk), [listRcsaCycles](ENDPOINTS.md#listrcsacycles), [listLossEvents](ENDPOINTS.md#listlossevents), [createLoss](ENDPOINTS.md#createloss) |
| [F27](../discovery/REQUIREMENTS_TRACEABILITY.md#f27) | `risk-edit` | [readRisk](ENDPOINTS.md#readrisk), [updateRisk](ENDPOINTS.md#updaterisk) |
| [F28](../discovery/REQUIREMENTS_TRACEABILITY.md#f28) | `rcsa` | [listRcsaCycles](ENDPOINTS.md#listrcsacycles), [createSetupDraft](ENDPOINTS.md#createsetupdraft), [createRcsaCycle](ENDPOINTS.md#creatercsacycle) |
| [F29](../discovery/REQUIREMENTS_TRACEABILITY.md#f29) | `rcsa-review` | [readRcsaCycle](ENDPOINTS.md#readrcsacycle), [readRcsaReview](ENDPOINTS.md#readrcsareview), [saveRcsaReview](ENDPOINTS.md#savercsareview), [advanceRcsaReview](ENDPOINTS.md#advancercsareview), [linkDocument](ENDPOINTS.md#linkdocument) |
| [F30](../discovery/REQUIREMENTS_TRACEABILITY.md#f30) | `controls` | [listControls](ENDPOINTS.md#listcontrols), [listControlTests](ENDPOINTS.md#listcontroltests), [createControl](ENDPOINTS.md#createcontrol) |
| [F31](../discovery/REQUIREMENTS_TRACEABILITY.md#f31) | `control` | [readControl](ENDPOINTS.md#readcontrol), [listControlTests](ENDPOINTS.md#listcontroltests), [createControlTest](ENDPOINTS.md#createcontroltest) |
| [F32](../discovery/REQUIREMENTS_TRACEABILITY.md#f32) | `control-editor` | [readControl](ENDPOINTS.md#readcontrol), [createControl](ENDPOINTS.md#createcontrol), [updateControl](ENDPOINTS.md#updatecontrol) |
| [F33](../discovery/REQUIREMENTS_TRACEABILITY.md#f33) | `control-test` | [readControlTest](ENDPOINTS.md#readcontroltest), [createControlTest](ENDPOINTS.md#createcontroltest), [saveControlTest](ENDPOINTS.md#savecontroltest), [advanceControlTest](ENDPOINTS.md#advancecontroltest), [linkDocument](ENDPOINTS.md#linkdocument) |
| [F34](../discovery/REQUIREMENTS_TRACEABILITY.md#f34) | `indicators` | [listIndicators](ENDPOINTS.md#listindicators), [createIndicator](ENDPOINTS.md#createindicator), [listKriCycles](ENDPOINTS.md#listkricycles) |
| [F35](../discovery/REQUIREMENTS_TRACEABILITY.md#f35) | `indicator` | [readIndicator](ENDPOINTS.md#readindicator), [updateIndicator](ENDPOINTS.md#updateindicator), [recordObservation](ENDPOINTS.md#recordobservation) |
| [F36](../discovery/REQUIREMENTS_TRACEABILITY.md#f36) | `kri-library` | [listKriQuestions](ENDPOINTS.md#listkriquestions), [exportKri](ENDPOINTS.md#exportkri) |
| [F37](../discovery/REQUIREMENTS_TRACEABILITY.md#f37) | `kri-returns` | [listKriCycles](ENDPOINTS.md#listkricycles), [listKriReturns](ENDPOINTS.md#listkrireturns), [createKriCycle](ENDPOINTS.md#createkricycle), [exportKri](ENDPOINTS.md#exportkri) |
| [F38](../discovery/REQUIREMENTS_TRACEABILITY.md#f38) | `kri-return` | [readKriReturn](ENDPOINTS.md#readkrireturn), [saveKriReturn](ENDPOINTS.md#savekrireturn), [advanceKriReturn](ENDPOINTS.md#advancekrireturn), [linkDocument](ENDPOINTS.md#linkdocument), [exportKri](ENDPOINTS.md#exportkri) |
| [F39](../discovery/REQUIREMENTS_TRACEABILITY.md#f39) | `kri-cycle` | [createKriCycle](ENDPOINTS.md#createkricycle), [readKriCycle](ENDPOINTS.md#readkricycle), [updateKriCycle](ENDPOINTS.md#updatekricycle), [publishKriCycle](ENDPOINTS.md#publishkricycle), [discardKriCycle](ENDPOINTS.md#discardkricycle), [listKriQuestions](ENDPOINTS.md#listkriquestions) |
| [F40](../discovery/REQUIREMENTS_TRACEABILITY.md#f40) | `losses` | [listLossEvents](ENDPOINTS.md#listlossevents), [exportLossEvents](ENDPOINTS.md#exportlossevents), [createLoss](ENDPOINTS.md#createloss) |
| [F41](../discovery/REQUIREMENTS_TRACEABILITY.md#f41) | `loss` | [readLoss](ENDPOINTS.md#readloss), [saveLoss](ENDPOINTS.md#saveloss), [advanceLoss](ENDPOINTS.md#advanceloss), [recordLossReceipt](ENDPOINTS.md#recordlossreceipt), [decideLossReceipt](ENDPOINTS.md#decidelossreceipt), [recordLossReversal](ENDPOINTS.md#recordlossreversal), [decideLossReversal](ENDPOINTS.md#decidelossreversal), [saveRecoveryEstimate](ENDPOINTS.md#saverecoveryestimate) |
| [F42](../discovery/REQUIREMENTS_TRACEABILITY.md#f42) | `loss-intake` | [createLoss](ENDPOINTS.md#createloss), [readLoss](ENDPOINTS.md#readloss), [saveLoss](ENDPOINTS.md#saveloss), [advanceLoss](ENDPOINTS.md#advanceloss), [discardLossDraft](ENDPOINTS.md#discardlossdraft) |
| [F43](../discovery/REQUIREMENTS_TRACEABILITY.md#f43) | `loss-import` | [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes), [readUpload](ENDPOINTS.md#readupload), [createLossImport](ENDPOINTS.md#createlossimport), [readLossImport](ENDPOINTS.md#readlossimport), [saveLossImportMapping](ENDPOINTS.md#savelossimportmapping), [commitLossImport](ENDPOINTS.md#commitlossimport), [downloadLossTemplate](ENDPOINTS.md#downloadlosstemplate) |
| [F44](../discovery/REQUIREMENTS_TRACEABILITY.md#f44) | `loss-insights` | [readLossAnalytics](ENDPOINTS.md#readlossanalytics), [exportLossAnalytics](ENDPOINTS.md#exportlossanalytics), [saveReportView](ENDPOINTS.md#savereportview), [createReportPack](ENDPOINTS.md#createreportpack) |
| [F45](../discovery/REQUIREMENTS_TRACEABILITY.md#f45) | `documents` | [listFolders](ENDPOINTS.md#listfolders), [listDocuments](ENDPOINTS.md#listdocuments), [createFolder](ENDPOINTS.md#createfolder), [bulkDocuments](ENDPOINTS.md#bulkdocuments), [exportDocuments](ENDPOINTS.md#exportdocuments), [listEvidence](ENDPOINTS.md#listevidence), [listApprovals](ENDPOINTS.md#listapprovals) |
| [F46](../discovery/REQUIREMENTS_TRACEABILITY.md#f46) | `document` | [readDocument](ENDPOINTS.md#readdocument), [listDocumentVersions](ENDPOINTS.md#listdocumentversions), [readDocumentVersion](ENDPOINTS.md#readdocumentversion), [readDocumentPreview](ENDPOINTS.md#readdocumentpreview), [compareDocumentVersions](ENDPOINTS.md#comparedocumentversions), [downloadDocumentVersion](ENDPOINTS.md#downloaddocumentversion), [updateDocument](ENDPOINTS.md#updatedocument), [advanceDocument](ENDPOINTS.md#advancedocument), [createApproval](ENDPOINTS.md#createapproval), [linkDocument](ENDPOINTS.md#linkdocument) |
| [F47](../discovery/REQUIREMENTS_TRACEABILITY.md#f47) | `document-upload` | [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes), [readUpload](ENDPOINTS.md#readupload), [cancelUpload](ENDPOINTS.md#cancelupload), [createDocument](ENDPOINTS.md#createdocument), [createDocumentVersion](ENDPOINTS.md#createdocumentversion), [linkDocument](ENDPOINTS.md#linkdocument) |
| [F48](../discovery/REQUIREMENTS_TRACEABILITY.md#f48) | `evidence` | [listEvidence](ENDPOINTS.md#listevidence), [listDocuments](ENDPOINTS.md#listdocuments) |
| [F49](../discovery/REQUIREMENTS_TRACEABILITY.md#f49) | `evidence-review` | [readEvidence](ENDPOINTS.md#readevidence), [readDocumentVersion](ENDPOINTS.md#readdocumentversion), [readDocumentPreview](ENDPOINTS.md#readdocumentpreview), [decideEvidence](ENDPOINTS.md#decideevidence), [linkDocument](ENDPOINTS.md#linkdocument) |
| [F50](../discovery/REQUIREMENTS_TRACEABILITY.md#f50) | `approvals` | [listApprovals](ENDPOINTS.md#listapprovals), [createApproval](ENDPOINTS.md#createapproval) |
| [F51](../discovery/REQUIREMENTS_TRACEABILITY.md#f51) | `approval-request` | [createApproval](ENDPOINTS.md#createapproval), [readApproval](ENDPOINTS.md#readapproval), [updateApproval](ENDPOINTS.md#updateapproval), [advanceApproval](ENDPOINTS.md#advanceapproval), [discardApprovalDraft](ENDPOINTS.md#discardapprovaldraft) |
| [F52](../discovery/REQUIREMENTS_TRACEABILITY.md#f52) | `approval` | [readApproval](ENDPOINTS.md#readapproval), [advanceApproval](ENDPOINTS.md#advanceapproval), [exportApproval](ENDPOINTS.md#exportapproval), [readDocumentPreview](ENDPOINTS.md#readdocumentpreview) |
| [F53](../discovery/REQUIREMENTS_TRACEABILITY.md#f53) | `privacy` | [readPrivacyOverview](ENDPOINTS.md#readprivacyoverview), [listActivities](ENDPOINTS.md#listactivities), [listDpias](ENDPOINTS.md#listdpias), [listPrivacyCases](ENDPOINTS.md#listprivacycases), [exportActivities](ENDPOINTS.md#exportactivities) |
| [F54](../discovery/REQUIREMENTS_TRACEABILITY.md#f54) | `activity` | [readActivity](ENDPOINTS.md#readactivity), [readActivityVersion](ENDPOINTS.md#readactivityversion), [createActivityVersion](ENDPOINTS.md#createactivityversion), [createDpia](ENDPOINTS.md#createdpia), [linkDocument](ENDPOINTS.md#linkdocument) |
| [F55](../discovery/REQUIREMENTS_TRACEABILITY.md#f55) | `activity-wizard` | [createActivity](ENDPOINTS.md#createactivity), [createActivityVersion](ENDPOINTS.md#createactivityversion), [saveActivityVersion](ENDPOINTS.md#saveactivityversion), [advanceActivityVersion](ENDPOINTS.md#advanceactivityversion) |
| [F56](../discovery/REQUIREMENTS_TRACEABILITY.md#f56) | `activity-version` | [readActivityVersion](ENDPOINTS.md#readactivityversion), [advanceActivityVersion](ENDPOINTS.md#advanceactivityversion), [exportActivities](ENDPOINTS.md#exportactivities) |
| [F57](../discovery/REQUIREMENTS_TRACEABILITY.md#f57) | `dpia` | [readDpia](ENDPOINTS.md#readdpia), [saveDpia](ENDPOINTS.md#savedpia), [advanceDpia](ENDPOINTS.md#advancedpia), [linkDocument](ENDPOINTS.md#linkdocument) |
| [F58](../discovery/REQUIREMENTS_TRACEABILITY.md#f58) | `dpia-wizard` | [createDpia](ENDPOINTS.md#createdpia), [saveDpia](ENDPOINTS.md#savedpia), [advanceDpia](ENDPOINTS.md#advancedpia) |
| [F59](../discovery/REQUIREMENTS_TRACEABILITY.md#f59) | `privacy-case` | [readPrivacyCase](ENDPOINTS.md#readprivacycase), [savePrivacyCase](ENDPOINTS.md#saveprivacycase), [advancePrivacyCase](ENDPOINTS.md#advanceprivacycase), [createWork](ENDPOINTS.md#creatework), [linkDocument](ENDPOINTS.md#linkdocument) |
| [F60](../discovery/REQUIREMENTS_TRACEABILITY.md#f60) | `case-intake` | [createPrivacyCase](ENDPOINTS.md#createprivacycase), [savePrivacyCase](ENDPOINTS.md#saveprivacycase), [advancePrivacyCase](ENDPOINTS.md#advanceprivacycase) |
| [F61](../discovery/REQUIREMENTS_TRACEABILITY.md#f61) | `work` | [listWork](ENDPOINTS.md#listwork), [createWork](ENDPOINTS.md#creatework), [listApprovals](ENDPOINTS.md#listapprovals) |
| [F62](../discovery/REQUIREMENTS_TRACEABILITY.md#f62) | `work-item` | [readWork](ENDPOINTS.md#readwork), [advanceWork](ENDPOINTS.md#advancework) |
| [F63](../discovery/REQUIREMENTS_TRACEABILITY.md#f63) | `inbox` | [listNotifications](ENDPOINTS.md#listnotifications), [updateNotification](ENDPOINTS.md#updatenotification), [bulkNotifications](ENDPOINTS.md#bulknotifications), [readNotification](ENDPOINTS.md#readnotification), [createDiscussion](ENDPOINTS.md#creatediscussion) |
| [F64](../discovery/REQUIREMENTS_TRACEABILITY.md#f64) | `notification` | [readNotification](ENDPOINTS.md#readnotification), [updateNotification](ENDPOINTS.md#updatenotification), [createNotificationFollowUp](ENDPOINTS.md#createnotificationfollowup), [readDiscussion](ENDPOINTS.md#readdiscussion), [postDiscussionMessage](ENDPOINTS.md#postdiscussionmessage), [resolveDiscussion](ENDPOINTS.md#resolvediscussion) |
| [F65](../discovery/REQUIREMENTS_TRACEABILITY.md#f65) | `notification-preferences` | [readNotificationPreferences](ENDPOINTS.md#readnotificationpreferences), [updateNotificationPreferences](ENDPOINTS.md#updatenotificationpreferences) |
| [F66](../discovery/REQUIREMENTS_TRACEABILITY.md#f66) | `roles` | [listRoles](ENDPOINTS.md#listroles), [readRole](ENDPOINTS.md#readrole), [createAccessChange](ENDPOINTS.md#createaccesschange) |
| [F67](../discovery/REQUIREMENTS_TRACEABILITY.md#f67) | `role-detail` | [readRole](ENDPOINTS.md#readrole), [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange), [advanceAccessChange](ENDPOINTS.md#advanceaccesschange), [discardAccessDraft](ENDPOINTS.md#discardaccessdraft) |
| [F68](../discovery/REQUIREMENTS_TRACEABILITY.md#f68) | `access-review` | [listPeopleAccess](ENDPOINTS.md#listpeopleaccess), [evaluateAccess](ENDPOINTS.md#evaluateaccess), [createAccessChange](ENDPOINTS.md#createaccesschange), [exportAccess](ENDPOINTS.md#exportaccess) |
| [F69](../discovery/REQUIREMENTS_TRACEABILITY.md#f69) | `role-change-review` | [listAccessChanges](ENDPOINTS.md#listaccesschanges), [readAccessChange](ENDPOINTS.md#readaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange), [advanceAccessChange](ENDPOINTS.md#advanceaccesschange) |
| [F70](../discovery/REQUIREMENTS_TRACEABILITY.md#f70) | `escalation-matrix` | [listEscalationPolicies](ENDPOINTS.md#listescalationpolicies), [simulateEscalation](ENDPOINTS.md#simulateescalation), [createEscalationPolicy](ENDPOINTS.md#createescalationpolicy) |
| [F71](../discovery/REQUIREMENTS_TRACEABILITY.md#f71) | `escalation-policy` | [readEscalationPolicy](ENDPOINTS.md#readescalationpolicy), [saveEscalationPolicy](ENDPOINTS.md#saveescalationpolicy), [publishEscalationPolicy](ENDPOINTS.md#publishescalationpolicy), [discardEscalationDraft](ENDPOINTS.md#discardescalationdraft), [simulateEscalation](ENDPOINTS.md#simulateescalation) |
| [F72](../discovery/REQUIREMENTS_TRACEABILITY.md#f72) | `reports` | [readReportAnalytics](ENDPOINTS.md#readreportanalytics), [readLossAnalytics](ENDPOINTS.md#readlossanalytics), [readAssessmentInsights](ENDPOINTS.md#readassessmentinsights), [listSavedViews](ENDPOINTS.md#listsavedviews), [listReportPacks](ENDPOINTS.md#listreportpacks), [saveReportView](ENDPOINTS.md#savereportview), [createReportPack](ENDPOINTS.md#createreportpack), [exportReportAnalytics](ENDPOINTS.md#exportreportanalytics), [exportLossAnalytics](ENDPOINTS.md#exportlossanalytics), [exportAssessmentInsights](ENDPOINTS.md#exportassessmentinsights) |
| [F73](../discovery/REQUIREMENTS_TRACEABILITY.md#f73) | `report-builder` | [createReportPack](ENDPOINTS.md#createreportpack), [readReportPack](ENDPOINTS.md#readreportpack), [saveReportPack](ENDPOINTS.md#savereportpack), [publishReportPack](ENDPOINTS.md#publishreportpack) |
| [F74](../discovery/REQUIREMENTS_TRACEABILITY.md#f74) | `report-pack` | [readReportPack](ENDPOINTS.md#readreportpack), [exportReportPack](ENDPOINTS.md#exportreportpack), [copyPackToDocuments](ENDPOINTS.md#copypacktodocuments) |
| [F75](../discovery/REQUIREMENTS_TRACEABILITY.md#f75) | `integrations` | [listIntegrations](ENDPOINTS.md#listintegrations), [readIntegration](ENDPOINTS.md#readintegration), [createCheckRun](ENDPOINTS.md#createcheckrun), [listCheckRuns](ENDPOINTS.md#listcheckruns) |
| [F76](../discovery/REQUIREMENTS_TRACEABILITY.md#f76) | `check-runs` | [listCheckRuns](ENDPOINTS.md#listcheckruns), [readCheckRun](ENDPOINTS.md#readcheckrun), [exportCheckRun](ENDPOINTS.md#exportcheckrun) |
| [F77](../discovery/REQUIREMENTS_TRACEABILITY.md#f77) | `data-health` | [readDataHealth](ENDPOINTS.md#readdatahealth), [exportDataHealth](ENDPOINTS.md#exportdatahealth) |
| [F78](../discovery/REQUIREMENTS_TRACEABILITY.md#f78) | `setup` | [createSetupDraft](ENDPOINTS.md#createsetupdraft), [readSetupDraft](ENDPOINTS.md#readsetupdraft), [updateSetupDraft](ENDPOINTS.md#updatesetupdraft), [discardSetupDraft](ENDPOINTS.md#discardsetupdraft), [createRisk](ENDPOINTS.md#createrisk), [createRcsaCycle](ENDPOINTS.md#creatercsacycle) |
| [F79](../discovery/REQUIREMENTS_TRACEABILITY.md#f79) | `settings` | [readWorkspaceSettings](ENDPOINTS.md#readworkspacesettings), [listAuditEvents](ENDPOINTS.md#listauditevents), [listPeopleAccess](ENDPOINTS.md#listpeopleaccess), [updatePreferences](ENDPOINTS.md#updatepreferences) |
| [F80](../discovery/REQUIREMENTS_TRACEABILITY.md#f80) | `F80` | [bootstrapWorkspace](ENDPOINTS.md#bootstrapworkspace), [listLocations](ENDPOINTS.md#listlocations), [searchWorkspace](ENDPOINTS.md#searchworkspace), [updatePreferences](ENDPOINTS.md#updatepreferences) |
| [F81](../discovery/REQUIREMENTS_TRACEABILITY.md#f81) | `F81` | [readCopilotContext](ENDPOINTS.md#readcopilotcontext), [createWork](ENDPOINTS.md#creatework) |
| [F82](../discovery/REQUIREMENTS_TRACEABILITY.md#f82) | `F82` | [downloadExternalPackage](ENDPOINTS.md#downloadexternalpackage), [inspectExternalReceipt](ENDPOINTS.md#inspectexternalreceipt), [importExternalReceipt](ENDPOINTS.md#importexternalreceipt) |
| [F83](../discovery/REQUIREMENTS_TRACEABILITY.md#f83) | `F83` | [authBootstrap](ENDPOINTS.md#authbootstrap), [login](ENDPOINTS.md#login), [readSession](ENDPOINTS.md#readsession), [logout](ENDPOINTS.md#logout), [requestPasswordReset](ENDPOINTS.md#requestpasswordreset), [resetPassword](ENDPOINTS.md#resetpassword), [changePassword](ENDPOINTS.md#changepassword), [acceptInvitation](ENDPOINTS.md#acceptinvitation), [verifyEmail](ENDPOINTS.md#verifyemail) |

## Registered action keys

An action can open a local editor. Its listed mutation runs at the associated commit, not on opening a modal. Client actions update presentation or draft input; any consequent data read follows the route contract. Fixture actions retain demo-only behavior outside production. The [source action index](../discovery/evidence/SOURCE_COMMANDS.jsonl) identifies active and legacy handlers.

| Action | Sample feature IDs | API operation(s) or disposition |
| --- | --- | --- |
| `activate-engagement` | `F20` | [advanceEngagement](ENDPOINTS.md#advanceengagement) |
| `add-evidence` | Conditional source action | [linkDocument](ENDPOINTS.md#linkdocument) |
| `add-recovery` | Conditional source action | [recordLossReceipt](ENDPOINTS.md#recordlossreceipt) |
| `approval-cancel-draft` | Conditional source action | [discardApprovalDraft](ENDPOINTS.md#discardapprovaldraft) |
| `approval-export` | Conditional source action | [exportApproval](ENDPOINTS.md#exportapproval) |
| `approval-new` | `F46` | [createApproval](ENDPOINTS.md#createapproval) |
| `approval-withdraw` | Conditional source action | [advanceApproval](ENDPOINTS.md#advanceapproval) |
| `arp-export-assignments` | `F16`, `F72` | [exportAssessmentInsights](ENDPOINTS.md#exportassessmentinsights) |
| `arp-export-history` | `F16`, `F72` | [exportAssessmentInsights](ENDPOINTS.md#exportassessmentinsights) |
| `assessment-save` | Conditional source action | [saveCycle](ENDPOINTS.md#savecycle) |
| `assessment-submit` | Conditional source action | [submitCycle](ENDPOINTS.md#submitcycle) |
| `assign-requirement` | Conditional source action | [readProgram](ENDPOINTS.md#readprogram), [updateAdoption](ENDPOINTS.md#updateadoption) |
| `at-assign` | `F08`, `F13` | [createAssignment](ENDPOINTS.md#createassignment), [updateAssignment](ENDPOINTS.md#updateassignment) |
| `at-assign-edit` | Conditional source action | [createAssignment](ENDPOINTS.md#createassignment), [updateAssignment](ENDPOINTS.md#updateassignment) |
| `at-export-submission` | Conditional source action | [exportAssessments](ENDPOINTS.md#exportassessments) |
| `at-history-export` | `F14` | [exportAssessments](ENDPOINTS.md#exportassessments) |
| `at-reassign-review` | Conditional source action | [updateAssignment](ENDPOINTS.md#updateassignment) |
| `at-revision` | Conditional source action | [startCycle](ENDPOINTS.md#startcycle) |
| `ax211-adoption-fix` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `ax211-intake-fix` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `ax211-vendor-work` | Conditional source action | [updateVendorDossier](ENDPOINTS.md#updatevendordossier) |
| `br-add-decision` | Conditional source action | [saveReportPack](ENDPOINTS.md#savereportpack) |
| `br-export-brief` | `F72` | [exportReportAnalytics](ENDPOINTS.md#exportreportanalytics) |
| `br-followup` | `F03`, `F72` | [createWork](ENDPOINTS.md#creatework) |
| `br-remove-decision` | Conditional source action | [saveReportPack](ENDPOINTS.md#savereportpack) |
| `br-use-suggestion` | Conditional source action | [saveReportPack](ENDPOINTS.md#savereportpack) |
| `clear-matrix` | `F25` | Browser interaction; authorized data refresh follows route/filter contract |
| `close-dialog` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `control-detail` | `F30` | [readControl](ENDPOINTS.md#readcontrol) |
| `cp-close` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `cp-open` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `cp-review` | Conditional source action | [createWork](ENDPOINTS.md#creatework) |
| `cp-task` | Conditional source action | [createWork](ENDPOINTS.md#creatework) |
| `cx-add` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-add-check` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-add-table` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-add-type` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-calculation` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-clear-scope` | `F80` | Browser interaction; authorized data refresh follows route/filter contract |
| `cx-column` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-column-add` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-column-delete` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-column-source` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-drill-scope` | `F25` | Browser interaction; authorized data refresh follows route/filter contract |
| `cx-duplicate` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-format` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-insert` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-option-add` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-option-remove` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-reset-scope` | `F72`, `F80` | Browser interaction; authorized data refresh follows route/filter contract |
| `cx-row-add` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-row-remove` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-rules` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-source` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-source-column` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-source-mode` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `cx-test-source` | Conditional source action | Demo fixture only; approval O14 for any future production analogue |
| `cx-use-template` | `F10` | [createForm](ENDPOINTS.md#createform) |
| `d210-link-document` | Conditional source action | [linkDocument](ENDPOINTS.md#linkdocument) |
| `dm212-clear-filters` | `F45` | Browser interaction; authorized data refresh follows route/filter contract |
| `dm212-edit` | Conditional source action | [updateDocument](ENDPOINTS.md#updatedocument) |
| `dm212-expand-preview` | `F46` | Browser interaction; authorized data refresh follows route/filter contract |
| `doc-archive` | `F46` | [advanceDocument](ENDPOINTS.md#advancedocument) |
| `doc-archived` | `F45` | Browser interaction; authorized data refresh follows route/filter contract |
| `doc-attach` | Conditional source action | [linkDocument](ENDPOINTS.md#linkdocument) |
| `doc-attach-upload` | Conditional source action | [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes), [createDocument](ENDPOINTS.md#createdocument), [linkDocument](ENDPOINTS.md#linkdocument) |
| `doc-browse` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `doc-bulk-archive` | `F45` | [bulkDocuments](ENDPOINTS.md#bulkdocuments) |
| `doc-bulk-move` | `F45` | [bulkDocuments](ENDPOINTS.md#bulkdocuments) |
| `doc-clear-selected` | `F45` | Browser interaction; authorized data refresh follows route/filter contract |
| `doc-download` | `F46` | [downloadDocumentVersion](ENDPOINTS.md#downloaddocumentversion) |
| `doc-evidence-upload` | Conditional source action | [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes), [createDocument](ENDPOINTS.md#createdocument), [linkDocument](ENDPOINTS.md#linkdocument) |
| `doc-export` | `F45` | [exportDocuments](ENDPOINTS.md#exportdocuments) |
| `doc-export-health` | `F77` | [exportDataHealth](ENDPOINTS.md#exportdatahealth) |
| `doc-folder` | `F45` | Browser interaction; authorized data refresh follows route/filter contract |
| `doc-form-file` | `F12` | [linkDocument](ENDPOINTS.md#linkdocument) |
| `doc-help` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `doc-move` | `F46` | [updateDocument](ENDPOINTS.md#updatedocument) |
| `doc-new-folder` | `F45` | [createFolder](ENDPOINTS.md#createfolder) |
| `doc-open-pdf` | Conditional source action | [readDocumentPreview](ENDPOINTS.md#readdocumentpreview) |
| `doc-remove-upload` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `doc-replace` | `F46`, `F49` | [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes) |
| `doc-save-report` | Conditional source action | [copyPackToDocuments](ENDPOINTS.md#copypacktodocuments) |
| `doc-save-upload` | Conditional source action | [createDocument](ENDPOINTS.md#createdocument), [createDocumentVersion](ENDPOINTS.md#createdocumentversion) |
| `doc-upload` | `F45`, `F47`, `F48` | [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes) |
| `doc-upload-cancel` | Conditional source action | [cancelUpload](ENDPOINTS.md#cancelupload) |
| `evidence-detail` | Conditional source action | [readEvidence](ENDPOINTS.md#readevidence) |
| `ex212-assign` | `F17` | [createAssignment](ENDPOINTS.md#createassignment), [updateAssignment](ENDPOINTS.md#updateassignment) |
| `ex212-create` | Conditional source action | [createExternalRequest](ENDPOINTS.md#createexternalrequest) |
| `ex212-edit` | Conditional source action | [updateExternalRequest](ENDPOINTS.md#updateexternalrequest) |
| `ex212-export` | Conditional source action | [issueExternalRequest](ENDPOINTS.md#issueexternalrequest), [downloadExternalPackage](ENDPOINTS.md#downloadexternalpackage) |
| `ex212-receive` | Conditional source action | [inspectExternalReceipt](ENDPOINTS.md#inspectexternalreceipt), [importExternalReceipt](ENDPOINTS.md#importexternalreceipt) |
| `ex212-reissue` | Conditional source action | [reissueExternalRequest](ENDPOINTS.md#reissueexternalrequest) |
| `ex212-revoke` | Conditional source action | [revokeExternalRequest](ENDPOINTS.md#revokeexternalrequest) |
| `export-losses` | Conditional source action | [exportLossEvents](ENDPOINTS.md#exportlossevents) |
| `export-programs` | Conditional source action | [exportPrograms](ENDPOINTS.md#exportprograms) |
| `export-state` | `F79` | Demo fixture only; approval O14 for any future production analogue |
| `fa-add` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `fa-add-row` | `F12` | [saveCycle](ENDPOINTS.md#savecycle) |
| `fa-add-type` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `fa-attach` | `F10` | [linkDocument](ENDPOINTS.md#linkdocument) |
| `fa-bind` | Conditional source action | [createAssignment](ENDPOINTS.md#createassignment), [updateAssignment](ENDPOINTS.md#updateassignment) |
| `fa-column-add` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `fa-column-remove` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `fa-columns` | Conditional source action | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `fa-create` | `F10` | [createForm](ENDPOINTS.md#createform) |
| `fa-example` | `F12` | Demo fixture only; approval O14 for any future production analogue |
| `fa-export` | Conditional source action | [readFormRevision](ENDPOINTS.md#readformrevision) |
| `fa-export-run` | Conditional source action | [exportCheckRun](ENDPOINTS.md#exportcheckrun) |
| `fa-inspector` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `fa-move` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `fa-paste` | `F12` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `fa-publish` | `F11` | [publishForm](ENDPOINTS.md#publishform) |
| `fa-remove` | `F11` | [updateFormRevision](ENDPOINTS.md#updateformrevision) |
| `fa-remove-row` | `F12` | [saveCycle](ENDPOINTS.md#savecycle) |
| `fa-run` | Conditional source action | [createCheckRun](ENDPOINTS.md#createcheckrun) |
| `fa-run-detail` | Conditional source action | [readCheckRun](ENDPOINTS.md#readcheckrun) |
| `fa-select` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `fa-settings` | `F11` | Browser interaction; authorized data refresh follows route/filter contract |
| `fa-submit` | `F12` | [submitCycle](ENDPOINTS.md#submitcycle) |
| `fill-assessment` | Conditional source action | Demo fixture only; approval O14 for any future production analogue |
| `fl-approval-save-return` | Conditional source action | [updateApproval](ENDPOINTS.md#updateapproval) |
| `fl-assessment-correction` | Conditional source action | [startCycle](ENDPOINTS.md#startcycle) |
| `fl-assessment-history` | Conditional source action | [listCycles](ENDPOINTS.md#listcycles), [readSubmission](ENDPOINTS.md#readsubmission) |
| `fl-assessment-save-return` | Conditional source action | [saveCycle](ENDPOINTS.md#savecycle) |
| `fl-evidence-refresh` | `F49` | [decideEvidence](ENDPOINTS.md#decideevidence), [linkDocument](ENDPOINTS.md#linkdocument) |
| `fl-evidence-upload` | Conditional source action | [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes), [createDocument](ENDPOINTS.md#createdocument), [linkDocument](ENDPOINTS.md#linkdocument) |
| `fl-form-correction` | Conditional source action | [startCycle](ENDPOINTS.md#startcycle) |
| `fl-form-save-return` | Conditional source action | [saveCycle](ENDPOINTS.md#savecycle) |
| `fl-reopen-case` | Conditional source action | [advancePrivacyCase](ENDPOINTS.md#advanceprivacycase) |
| `fl-reset-preview` | `F12` | Demo fixture only; approval O14 for any future production analogue |
| `fl-task-reopen` | Conditional source action | [advanceWork](ENDPOINTS.md#advancework) |
| `gi-apply-role` | Conditional source action | [advanceAccessChange](ENDPOINTS.md#advanceaccesschange) |
| `gi-approval-refresh` | Conditional source action | [updateApproval](ENDPOINTS.md#updateapproval) |
| `gi-discard-open` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `gi-focus-policy-test` | `F71` | Browser interaction; authorized data refresh follows route/filter contract |
| `gi-inbox-source` | `F63` | [readWork](ENDPOINTS.md#readwork), [readApproval](ENDPOINTS.md#readapproval), [readSubmission](ENDPOINTS.md#readsubmission) |
| `gi-policy-scenario` | `F71` | [simulateEscalation](ENDPOINTS.md#simulateescalation) |
| `gi-renew-access` | Conditional source action | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-add-level` | `F71` | [saveEscalationPolicy](ENDPOINTS.md#saveescalationpolicy) |
| `gv-assign-role` | `F68` | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-clone-role` | `F66` | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-direct-rule` | `F68` | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-discard-policy` | `F71` | [discardEscalationDraft](ENDPOINTS.md#discardescalationdraft) |
| `gv-discard-role` | `F67` | [discardAccessDraft](ENDPOINTS.md#discardaccessdraft) |
| `gv-export-access` | `F68` | [exportAccess](ENDPOINTS.md#exportaccess) |
| `gv-export-simulation` | Conditional source action | [simulateEscalation](ENDPOINTS.md#simulateescalation) |
| `gv-new-policy` | `F70` | [createEscalationPolicy](ENDPOINTS.md#createescalationpolicy) |
| `gv-new-role` | `F66` | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-remove-level` | `F71` | [saveEscalationPolicy](ENDPOINTS.md#saveescalationpolicy) |
| `gv-review-assignment` | `F68` | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-revoke-assignment` | `F68` | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-revoke-direct` | Conditional source action | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-save-policy` | `F71` | [publishEscalationPolicy](ENDPOINTS.md#publishescalationpolicy) |
| `gv-save-role` | `F67` | [createAccessChange](ENDPOINTS.md#createaccesschange), [saveAccessChange](ENDPOINTS.md#saveaccesschange) |
| `gv-select-policy` | `F70` | Browser interaction; authorized data refresh follows route/filter contract |
| `inspect-question` | `F10` | Browser interaction; authorized data refresh follows route/filter contract |
| `ix-create-cycle` | Conditional source action | [publishKriCycle](ENDPOINTS.md#publishkricycle) |
| `ix-cycle-step` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `ix-detail-export` | `F04` | [exportInsightDetail](ENDPOINTS.md#exportinsightdetail) |
| `ix-export-kri` | Conditional source action | [exportKri](ENDPOINTS.md#exportkri) |
| `ix-export-pack` | Conditional source action | [exportReportPack](ENDPOINTS.md#exportreportpack) |
| `ix-kri-branch` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `ix-new-cycle` | `F36`, `F37`, `F39` | [createKriCycle](ENDPOINTS.md#createkricycle) |
| `ix-new-report` | `F16`, `F44`, `F72`, `F73` | [createReportPack](ENDPOINTS.md#createreportpack) |
| `ix-open-view` | Conditional source action | [readReportAnalytics](ENDPOINTS.md#readreportanalytics), [readLossAnalytics](ENDPOINTS.md#readlossanalytics), [readAssessmentInsights](ENDPOINTS.md#readassessmentinsights) |
| `ix-publish-report` | Conditional source action | [publishReportPack](ENDPOINTS.md#publishreportpack) |
| `ix-report-step` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `ix-return-sample` | Conditional source action | Demo fixture only; approval O14 for any future production analogue |
| `ix-return-save` | `F38` | [saveKriReturn](ENDPOINTS.md#savekrireturn) |
| `ix-return-submit` | Conditional source action | [advanceKriReturn](ENDPOINTS.md#advancekrireturn) |
| `ix-save-view` | `F16`, `F44`, `F72` | [saveReportView](ENDPOINTS.md#savereportview) |
| `ix-start-return` | Conditional source action | [listKriReturns](ENDPOINTS.md#listkrireturns), [readKriReturn](ENDPOINTS.md#readkrireturn) |
| `j-add-row` | Conditional source action | [saveActivityVersion](ENDPOINTS.md#saveactivityversion), [saveDpia](ENDPOINTS.md#savedpia), [savePrivacyCase](ENDPOINTS.md#saveprivacycase), [updateSetupDraft](ENDPOINTS.md#updatesetupdraft) |
| `j-discard-draft` | Conditional source action | [discardSetupDraft](ENDPOINTS.md#discardsetupdraft), [discardPrivacyDraft](ENDPOINTS.md#discardprivacydraft) |
| `j-edit-activity` | Conditional source action | [createActivityVersion](ENDPOINTS.md#createactivityversion) |
| `j-edit-dpia` | `F57` | [readDpia](ENDPOINTS.md#readdpia), [saveDpia](ENDPOINTS.md#savedpia) |
| `j-export-activity` | `F54` | [exportActivities](ENDPOINTS.md#exportactivities) |
| `j-export-ropa` | `F53` | [exportActivities](ENDPOINTS.md#exportactivities) |
| `j-inspect-revision` | Conditional source action | [readActivityVersion](ENDPOINTS.md#readactivityversion) |
| `j-new-case` | `F53`, `F60` | [createPrivacyCase](ENDPOINTS.md#createprivacycase) |
| `j-next` | Conditional source action | [saveActivityVersion](ENDPOINTS.md#saveactivityversion), [saveDpia](ENDPOINTS.md#savedpia), [savePrivacyCase](ENDPOINTS.md#saveprivacycase), [updateSetupDraft](ENDPOINTS.md#updatesetupdraft) |
| `j-remove-row` | Conditional source action | [saveActivityVersion](ENDPOINTS.md#saveactivityversion), [saveDpia](ENDPOINTS.md#savedpia), [savePrivacyCase](ENDPOINTS.md#saveprivacycase), [updateSetupDraft](ENDPOINTS.md#updatesetupdraft) |
| `j-save-exit` | Conditional source action | [saveActivityVersion](ENDPOINTS.md#saveactivityversion), [saveDpia](ENDPOINTS.md#savedpia), [savePrivacyCase](ENDPOINTS.md#saveprivacycase), [updateSetupDraft](ENDPOINTS.md#updatesetupdraft) |
| `j-start-dpia` | `F54` | [createDpia](ENDPOINTS.md#createdpia) |
| `j-step` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `j-submit` | Conditional source action | [advanceActivityVersion](ENDPOINTS.md#advanceactivityversion), [advanceDpia](ENDPOINTS.md#advancedpia), [advancePrivacyCase](ENDPOINTS.md#advanceprivacycase), [createRisk](ENDPOINTS.md#createrisk), [createRcsaCycle](ENDPOINTS.md#creatercsacycle) |
| `k28-answer` | `F38` | [saveKriReturn](ENDPOINTS.md#savekrireturn) |
| `k28-correction` | Conditional source action | [advanceKriReturn](ENDPOINTS.md#advancekrireturn) |
| `k28-create-cycle` | Conditional source action | [publishKriCycle](ENDPOINTS.md#publishkricycle) |
| `k28-cycle-step` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `k28-discard-cycle` | Conditional source action | [discardKriCycle](ENDPOINTS.md#discardkricycle) |
| `k28-export` | `F37` | [exportKri](ENDPOINTS.md#exportkri) |
| `k28-export-return` | `F38` | [exportKri](ENDPOINTS.md#exportkri) |
| `k28-link-evidence` | Conditional source action | [linkDocument](ENDPOINTS.md#linkdocument) |
| `k28-policy` | `F36` | [readIndicator](ENDPOINTS.md#readindicator), [listKriQuestions](ENDPOINTS.md#listkriquestions) |
| `k28-review` | `F38` | [advanceKriReturn](ENDPOINTS.md#advancekrireturn) |
| `l29-close` | Conditional source action | [advanceLoss](ENDPOINTS.md#advanceloss) |
| `l29-correct` | Conditional source action | [saveLoss](ENDPOINTS.md#saveloss), [advanceLoss](ENDPOINTS.md#advanceloss) |
| `l29-discard` | Conditional source action | [discardLossDraft](ENDPOINTS.md#discardlossdraft) |
| `l29-export` | `F40` | [exportLossEvents](ENDPOINTS.md#exportlossevents) |
| `l29-import-distinct` | Conditional source action | [commitLossImport](ENDPOINTS.md#commitlossimport) |
| `l29-reopen` | Conditional source action | [advanceLoss](ENDPOINTS.md#advanceloss) |
| `l29-reverse` | Conditional source action | [recordLossReversal](ENDPOINTS.md#recordlossreversal) |
| `l29-review` | Conditional source action | [advanceLoss](ENDPOINTS.md#advanceloss) |
| `l29-review-close` | Conditional source action | [advanceLoss](ENDPOINTS.md#advanceloss) |
| `l29-review-receipt` | Conditional source action | [decideLossReceipt](ENDPOINTS.md#decidelossreceipt) |
| `l29-review-reverse` | Conditional source action | [decideLossReversal](ENDPOINTS.md#decidelossreversal) |
| `l29-template` | `F43` | [downloadLossTemplate](ENDPOINTS.md#downloadlosstemplate) |
| `loss-detail` | Conditional source action | [readLoss](ENDPOINTS.md#readloss) |
| `lrp-export-cohort` | `F44`, `F72` | [exportLossAnalytics](ENDPOINTS.md#exportlossanalytics) |
| `lrp-export-receipts` | `F44`, `F72` | [exportLossAnalytics](ENDPOINTS.md#exportlossanalytics) |
| `matrix-filter` | `F25` | Browser interaction; authorized data refresh follows route/filter contract |
| `menu` | `F80` | Browser interaction; authorized data refresh follows route/filter contract |
| `menu-close` | `F80` | Browser interaction; authorized data refresh follows route/filter contract |
| `n-ack` | Conditional source action | [updateNotification](ENDPOINTS.md#updatenotification) |
| `n-archive` | `F63` | [updateNotification](ENDPOINTS.md#updatenotification) |
| `n-bulk` | `F63` | [bulkNotifications](ENDPOINTS.md#bulknotifications) |
| `n-category` | `F63` | Browser interaction; authorized data refresh follows route/filter contract |
| `n-clear-filters` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `n-follow-up` | Conditional source action | [createNotificationFollowUp](ENDPOINTS.md#createnotificationfollowup) |
| `n-mark-unread` | Conditional source action | [updateNotification](ENDPOINTS.md#updatenotification) |
| `n-new-mention` | `F63` | [createDiscussion](ENDPOINTS.md#creatediscussion) |
| `n-open-task` | Conditional source action | [readWork](ENDPOINTS.md#readwork), [readApproval](ENDPOINTS.md#readapproval), [readSubmission](ENDPOINTS.md#readsubmission) |
| `n-reset-refinements` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `n-resolve-thread` | Conditional source action | [resolveDiscussion](ENDPOINTS.md#resolvediscussion) |
| `n-snooze` | `F63` | [updateNotification](ENDPOINTS.md#updatenotification) |
| `n-toggle-read` | `F63` | [updateNotification](ENDPOINTS.md#updatenotification) |
| `n-unsnooze` | Conditional source action | [updateNotification](ENDPOINTS.md#updatenotification) |
| `n-view` | `F63` | Browser interaction; authorized data refresh follows route/filter contract |
| `new-action` | `F61` | [createWork](ENDPOINTS.md#creatework) |
| `new-control` | `F30` | [createControl](ENDPOINTS.md#createcontrol) |
| `new-cycle` | `F28` | [createSetupDraft](ENDPOINTS.md#createsetupdraft), [createRcsaCycle](ENDPOINTS.md#creatercsacycle) |
| `new-indicator` | `F34` | [createIndicator](ENDPOINTS.md#createindicator) |
| `new-loss` | `F25`, `F26`, `F40` | [createLoss](ENDPOINTS.md#createloss) |
| `new-processing` | `F53`, `F55` | [createActivity](ENDPOINTS.md#createactivity) |
| `new-risk` | `F25` | [createSetupDraft](ENDPOINTS.md#createsetupdraft), [createRisk](ENDPOINTS.md#createrisk) |
| `new-vendor` | `F19` | [createVendorDossier](ENDPOINTS.md#createvendordossier) |
| `observe-indicator` | `F34`, `F35` | [readIndicator](ENDPOINTS.md#readindicator), [recordObservation](ENDPOINTS.md#recordobservation) |
| `op211-export-drill` | Conditional source action | [exportLossAnalytics](ENDPOINTS.md#exportlossanalytics) |
| `op211-loss-field` | Conditional source action | [saveLoss](ENDPOINTS.md#saveloss), [saveReportPack](ENDPOINTS.md#savereportpack) |
| `op211-report-field` | Conditional source action | [saveLoss](ENDPOINTS.md#saveloss), [saveReportPack](ENDPOINTS.md#savereportpack) |
| `pd213-display` | `F79` | Browser interaction; authorized data refresh follows route/filter contract |
| `print` | `F16`, `F44`, `F72` | Browser interaction; authorized data refresh follows route/filter contract |
| `processing-detail` | Conditional source action | [readActivity](ENDPOINTS.md#readactivity) |
| `program-requirement` | `F08` | [readRequirementReview](ENDPOINTS.md#readrequirementreview), [decideRequirement](ENDPOINTS.md#deciderequirement) |
| `publish-review` | Conditional source action | [publishAdoption](ENDPOINTS.md#publishadoption) |
| `pv211-run-check` | `F75` | [createCheckRun](ENDPOINTS.md#createcheckrun) |
| `question-fixture` | Conditional source action | Demo fixture only; approval O14 for any future production analogue |
| `question-rule` | Conditional source action | [readProgram](ENDPOINTS.md#readprogram), [updateAdoption](ENDPOINTS.md#updateadoption) |
| `re212-lens` | `F01` | [updatePreferences](ENDPOINTS.md#updatepreferences) |
| `report-export` | `F72` | [exportReportAnalytics](ENDPOINTS.md#exportreportanalytics) |
| `reset` | `F79` | Demo fixture only; approval O14 for any future production analogue |
| `risk-detail` | `F25` | [readRisk](ENDPOINTS.md#readrisk) |
| `run-fixtures` | `F75` | Demo fixture only; approval O14 for any future production analogue |
| `sa215-reset-filters` | `F16`, `F44`, `F72` | Browser interaction; authorized data refresh follows route/filter contract |
| `sa215-revert-filters` | `F16`, `F44`, `F72` | Browser interaction; authorized data refresh follows route/filter contract |
| `save-draft` | `F06` | [readProgram](ENDPOINTS.md#readprogram), [updateAdoption](ENDPOINTS.md#updateadoption) |
| `scope-type` | `F06` | Browser interaction; authorized data refresh follows route/filter contract |
| `search` | `F80` | [searchWorkspace](ENDPOINTS.md#searchworkspace) |
| `select-framework` | `F05` | Browser interaction; authorized data refresh follows route/filter contract |
| `start-adoption` | `F05` | [createAdoption](ENDPOINTS.md#createadoption) |
| `tailor` | `F06` | [readProgram](ENDPOINTS.md#readprogram), [updateAdoption](ENDPOINTS.md#updateadoption) |
| `task-detail` | `F03`, `F72` | [readWork](ENDPOINTS.md#readwork), [readApproval](ENDPOINTS.md#readapproval), [readSubmission](ENDPOINTS.md#readsubmission) |
| `test-draft` | Conditional source action | [discardSetupDraft](ENDPOINTS.md#discardsetupdraft), [discardPrivacyDraft](ENDPOINTS.md#discardprivacydraft) |
| `theme` | `F79`, `F80` | Browser interaction; authorized data refresh follows route/filter contract |
| `ui211-clear-filters` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `ui211-discard` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `ui211-focus` | `F41` | Browser interaction; authorized data refresh follows route/filter contract |
| `ui211-keep-editing` | Conditional source action | Browser interaction; authorized data refresh follows route/filter contract |
| `vendor-assess` | `F20` | [listAssignments](ENDPOINTS.md#listassignments), [readEngagement](ENDPOINTS.md#readengagement) |
| `vendor-portal` | `F20` | [listAssignments](ENDPOINTS.md#listassignments), [readEngagement](ENDPOINTS.md#readengagement) |
| `vo-activate` | Conditional source action | [advanceEngagement](ENDPOINTS.md#advanceengagement) |
| `vo-correct` | Conditional source action | [advanceVendorDossier](ENDPOINTS.md#advancevendordossier) |
| `vo-discard` | Conditional source action | [discardVendorDossier](ENDPOINTS.md#discardvendordossier) |
| `vo-document-link` | Conditional source action | [updateDiligence](ENDPOINTS.md#updatediligence), [linkDocument](ENDPOINTS.md#linkdocument) |
| `vo-document-review` | Conditional source action | [createApproval](ENDPOINTS.md#createapproval), [updateDiligence](ENDPOINTS.md#updatediligence) |
| `vo-document-upload` | Conditional source action | [createUpload](ENDPOINTS.md#createupload), [uploadBytes](ENDPOINTS.md#uploadbytes), [createDocument](ENDPOINTS.md#createdocument), [updateDiligence](ENDPOINTS.md#updatediligence) |
| `vo-review` | Conditional source action | [advanceVendorDossier](ENDPOINTS.md#advancevendordossier) |
| `vo-start-existing` | `F19`, `F20` | [createVendorDossier](ENDPOINTS.md#createvendordossier) |
| `vo-use-supplier` | Conditional source action | [updateVendorDossier](ENDPOINTS.md#updatevendordossier) |
| `wf29-control-edit` | `F31` | [readControl](ENDPOINTS.md#readcontrol) |
| `wf29-control-save` | Conditional source action | [createControl](ENDPOINTS.md#createcontrol), [updateControl](ENDPOINTS.md#updatecontrol) |
| `wf29-control-test` | `F31` | [createControlTest](ENDPOINTS.md#createcontroltest) |
| `wf29-discard` | Conditional source action | [discardSetupDraft](ENDPOINTS.md#discardsetupdraft), [discardPrivacyDraft](ENDPOINTS.md#discardprivacydraft) |
| `wf29-rcsa-exit` | `F29` | [saveRcsaReview](ENDPOINTS.md#savercsareview) |
| `wf29-risk-edit` | `F26` | [readRisk](ENDPOINTS.md#readrisk) |
| `wf29-risk-save` | Conditional source action | [updateRisk](ENDPOINTS.md#updaterisk) |
| `wf29-save-exit` | Conditional source action | [saveActivityVersion](ENDPOINTS.md#saveactivityversion), [saveDpia](ENDPOINTS.md#savedpia), [savePrivacyCase](ENDPOINTS.md#saveprivacycase), [updateSetupDraft](ENDPOINTS.md#updatesetupdraft) |
| `wf29-test-correct` | Conditional source action | [advanceControlTest](ENDPOINTS.md#advancecontroltest) |
| `wf29-test-submit` | Conditional source action | [advanceControlTest](ENDPOINTS.md#advancecontroltest) |
| `wf29-vendor-correct` | Conditional source action | [advanceEngagement](ENDPOINTS.md#advanceengagement) |
| `wf29-vendor-start` | Conditional source action | [readEngagement](ENDPOINTS.md#readengagement), [advanceEngagement](ENDPOINTS.md#advanceengagement) |
| `wf29-vendor-submit` | Conditional source action | [advanceEngagement](ENDPOINTS.md#advanceengagement) |
| `wizard-step` | `F06` | Browser interaction; authorized data refresh follows route/filter contract |

For exact delegated submit targets and browser controls see [Delegated controls](DELEGATED_CONTROLS.md). A machine-readable [rendered control crosswalk](rendered-control-crosswalk.jsonl) joins field/selector/link evidence to route targets.

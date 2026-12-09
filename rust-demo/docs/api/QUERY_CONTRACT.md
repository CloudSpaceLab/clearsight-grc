# Endpoint query contract

Every list supports an opaque cursor, bounded page size, authorized search and a stable sort with ID tie-break. The following filter and sort identifiers are allowlists. Scope and filter authorization run before count and cursor calculations. Export lists reuse the register filters with their own export gate. See [the HTTP conventions](HTTP_CONVENTIONS.md).

| Operation | Additional filters | Sort keys |
| --- | --- | --- |
| [listPrograms](ENDPOINTS.md#listprograms) | `status`, `ownerId`, `editionId`, `targetId` | `name`, `status`, `dueOn`, `updatedAt` |
| [listFrameworks](ENDPOINTS.md#listframeworks) | `status` | `name`, `code`, `publishedAt` |
| [listForms](ENDPOINTS.md#listforms) | `status`, `mode` | `name`, `updatedAt` |
| [listAssignments](ENDPOINTS.md#listassignments) | `status`, `targetId`, `programId`, `formId`, `respondentId`, `reviewerId`, `dueFrom`, `dueTo` | `dueOn`, `updatedAt` |
| [listCycles](ENDPOINTS.md#listcycles) | `status` | `cycleNumber`, `openedAt` |
| [listExternalRequests](ENDPOINTS.md#listexternalrequests) | `status`, `assignmentId`, `cycleId`, `expiresBefore` | `expiresAt`, `updatedAt` |
| [listVendors](ENDPOINTS.md#listvendors) | `status` | `legalName`, `updatedAt` |
| [listEngagements](ENDPOINTS.md#listengagements) | `status`, `vendorId`, `ownerId`, `criticality`, `reviewDueBefore` | `serviceName`, `reviewDue`, `updatedAt` |
| [listVendorDossiers](ENDPOINTS.md#listvendordossiers) | `status`, `engagementId`, `ownerId`, `reviewerId` | `updatedAt` |
| [listRisks](ENDPOINTS.md#listrisks) | `status`, `ownerId`, `taxonomyCode`, `appetiteState`, `likelihood`, `impact` | `name`, `updatedAt` |
| [listRcsaCycles](ENDPOINTS.md#listrcsacycles) | `status`, `ownerId`, `period` | `dueOn`, `updatedAt` |
| [listControls](ENDPOINTS.md#listcontrols) | `status`, `ownerId`, `kind`, `riskId`, `requirementId` | `name`, `updatedAt` |
| [listControlTests](ENDPOINTS.md#listcontroltests) | `status`, `result`, `testerId`, `reviewerId` | `testOn`, `updatedAt` |
| [listIndicators](ENDPOINTS.md#listindicators) | `status`, `ownerId`, `freshness`, `thresholdState`, `category` | `name`, `updatedAt` |
| [listKriQuestions](ENDPOINTS.md#listkriquestions) | `status`, `category` | `code`, `name` |
| [listKriCycles](ENDPOINTS.md#listkricycles) | `status`, `reportingPeriod` | `reportingPeriod`, `dueOn` |
| [listKriReturns](ENDPOINTS.md#listkrireturns) | `status`, `cycleId`, `respondentId`, `reviewerId` | `updatedAt` |
| [listLossEvents](ENDPOINTS.md#listlossevents) | `status`, `classification`, `currency`, `basis`, `from`, `to`, `reportingPeriod`, `ownerId`, `riskId`, `lossGroup` | `occurredOn`, `recognizedOn`, `reportingPeriod`, `grossMinor`, `updatedAt` |
| [listDocuments](ENDPOINTS.md#listdocuments) | `folderId`, `archived`, `format`, `status`, `ownerId`, `classification`, `reviewState`, `linkedKind`, `linkedId`, `tag` | `title`, `updatedAt`, `createdAt`, `reviewOn` |
| [listFolders](ENDPOINTS.md#listfolders) | `parentId` | `name` |
| [listDocumentVersions](ENDPOINTS.md#listdocumentversions) | — | `versionNumber`, `createdAt` |
| [listEvidence](ENDPOINTS.md#listevidence) | `status`, `programId`, `targetId`, `sourceSubjectId`, `reviewerId`, `freshness` | `expiresOn`, `updatedAt` |
| [listApprovals](ENDPOINTS.md#listapprovals) | `status`, `ownerId`, `reviewerId`, `queue`, `sourceSubjectId` | `dueOn`, `updatedAt` |
| [listActivities](ENDPOINTS.md#listactivities) | `status`, `ownerId`, `lawfulBasis` | `name`, `updatedAt` |
| [listDpias](ENDPOINTS.md#listdpias) | `status`, `activityId`, `ownerId`, `reviewerId` | `dueOn`, `updatedAt` |
| [listPrivacyCases](ENDPOINTS.md#listprivacycases) | `status`, `kind`, `activityId`, `ownerId`, `reviewerId` | `dueAt`, `updatedAt` |
| [listWork](ENDPOINTS.md#listwork) | `owner`, `ownerId`, `lane`, `workType`, `status`, `sourceSubjectId`, `dueFrom`, `dueTo` | `dueOn`, `priority`, `updatedAt` |
| [listNotifications](ENDPOINTS.md#listnotifications) | `mailbox`, `category`, `priority`, `sourceKind`, `dueFrom`, `dueTo`, `read` | `createdAt`, `priority`, `dueOn` |
| [listPeopleAccess](ENDPOINTS.md#listpeopleaccess) | `status`, `roleId`, `reviewDueBefore`, `on` | `name`, `reviewDue` |
| [listRoles](ENDPOINTS.md#listroles) | `status` | `name`, `updatedAt` |
| [listAccessChanges](ENDPOINTS.md#listaccesschanges) | `status`, `kind`, `reviewerId` | `submittedAt`, `updatedAt` |
| [listEscalationPolicies](ENDPOINTS.md#listescalationpolicies) | `status`, `trigger`, `severity` | `name`, `updatedAt` |
| [listSavedViews](ENDPOINTS.md#listsavedviews) | `perspective` | `name`, `updatedAt` |
| [listReportPacks](ENDPOINTS.md#listreportpacks) | `status`, `perspective`, `ownerId` | `publishedAt`, `updatedAt` |
| [listIntegrations](ENDPOINTS.md#listintegrations) | `status`, `adapterKind` | `name`, `updatedAt` |
| [listCheckRuns](ENDPOINTS.md#listcheckruns) | `status`, `execution`, `result`, `quality`, `integrationId`, `sourceSubjectId`, `from`, `to` | `requestedAt`, `completedAt` |
| [readDataHealth](ENDPOINTS.md#readdatahealth) | `status`, `sourceKind`, `code`, `from`, `to` | `detectedAt` |
| [listAuditEvents](ENDPOINTS.md#listauditevents) | `eventCode`, `actorId`, `sourceSubjectId`, `from`, `to` | `occurredAt` |
| [searchWorkspace](ENDPOINTS.md#searchworkspace) | `kind` | `relevance` |

## Analytics, detail and export selectors

| Operation | Filters and selectors |
| --- | --- |
| [compareDocumentVersions](ENDPOINTS.md#comparedocumentversions) | `compareVersionId` |
| [exportAccess](ENDPOINTS.md#exportaccess) | `status`, `roleId`, `reviewDueBefore`, `on`, `q`, `sort`, `direction` |
| [exportActivities](ENDPOINTS.md#exportactivities) | `activityId`, `revisionId`, `status`, `ownerId`, `lawfulBasis`, `q`, `sort`, `direction` |
| [exportApproval](ENDPOINTS.md#exportapproval) | — |
| [exportAssessmentInsights](ENDPOINTS.md#exportassessmentinsights) | `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [exportAssessments](ENDPOINTS.md#exportassessments) | `assignmentId`, `submissionId`, `formId`, `programId`, `targetId`, `respondentId`, `status`, `view` |
| [exportDataHealth](ENDPOINTS.md#exportdatahealth) | `status`, `sourceKind`, `code`, `from`, `to`, `q`, `sort`, `direction` |
| [exportDocuments](ENDPOINTS.md#exportdocuments) | `documentIds`, `folderId`, `archived`, `format`, `status`, `ownerId`, `classification`, `reviewState`, `linkedKind`, `linkedId`, `tag`, `q`, `sort`, `direction` |
| [exportInsightDetail](ENDPOINTS.md#exportinsightdetail) | `sourceSubjectId`, `metric`, `key`, `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [exportKri](ENDPOINTS.md#exportkri) | `cycleId`, `returnId`, `view` |
| [exportLossAnalytics](ENDPOINTS.md#exportlossanalytics) | `cohortKind`, `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [exportLossEvents](ENDPOINTS.md#exportlossevents) | `status`, `classification`, `currency`, `basis`, `from`, `to`, `reportingPeriod`, `ownerId`, `riskId`, `lossGroup`, `q`, `sort`, `direction` |
| [exportPrograms](ENDPOINTS.md#exportprograms) | `status`, `ownerId`, `editionId`, `targetId`, `q`, `sort`, `direction` |
| [exportReportAnalytics](ENDPOINTS.md#exportreportanalytics) | `exportKind`, `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [listProgramRequirements](ENDPOINTS.md#listprogramrequirements) | `targetId`, `applicability` |
| [readAssessmentInsights](ENDPOINTS.md#readassessmentinsights) | `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [readCopilotContext](ENDPOINTS.md#readcopilotcontext) | `sourceSubjectId`, `contextKind` |
| [readDashboard](ENDPOINTS.md#readdashboard) | `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [readDocumentPreview](ENDPOINTS.md#readdocumentpreview) | `mode` |
| [readInsightDetail](ENDPOINTS.md#readinsightdetail) | `sourceSubjectId`, `metric`, `key`, `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [readLossAnalytics](ENDPOINTS.md#readlossanalytics) | `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [readMyAccess](ENDPOINTS.md#readmyaccess) | `locationId`, `capability`, `on` |
| [readProgram](ENDPOINTS.md#readprogram) | `targetId` |
| [readRcsaCycle](ENDPOINTS.md#readrcsacycle) | `riskId` |
| [readReportAnalytics](ENDPOINTS.md#readreportanalytics) | `perspective`, `periodDays`, `from`, `to`, `basis`, `reportingPeriod`, `currency`, `cycleId`, `group`, `status`, `ownerId`, `respondentId`, `reviewerId`, `targetId`, `programId`, `formId`, `category`, `approvedOnly`, `cashFrom`, `cashTo` |
| [readRequirementReview](ENDPOINTS.md#readrequirementreview) | `targetId`, `requirementId`, `sourceRevisionId` |

# Interaction map

**Observed** The [rendered control index](evidence/RENDERED_CONTROLS.jsonl) records exact runtime HTML elements for sampled paths and identities, including table and form instances, choices, constraints, links and chart containers. The [source control index](evidence/SOURCE_CONTROLS.jsonl) adds conditional branches, templates and helper calls. Query these files by route or by file, line, owner, helper, action or field name. The placeholder ⟦expr⟧ represents a runtime expression. Representative labels below omit repetitions. Source entries can include replaced adapters. Runtime load order determines the active branch.

The [command index](evidence/SOURCE_COMMANDS.jsonl) links action keys and delegated event listeners to called functions. [Validation and authorization expressions](evidence/SOURCE_VALIDATION.jsonl) and [state writes and effects](evidence/SOURCE_STATE_AND_EFFECTS.jsonl) identify enforcement and simulations. File/line references in evidence JSONL are relative to the original assets directory.

## Shared shell and navigation

| Navigation item across sampled actors | Target |
| --- | --- |
| My workspace | `#/my-workspace` |
| Scope dashboard | `#/home` |
| Inbox | `#/inbox` |
| Work & approvals | `#/work` |
| Programs | `#/programs` |
| Forms & assessments | `#/forms` |
| Vendors | `#/vendors` |
| Risk & losses | `#/risks` |
| Privacy | `#/privacy` |
| Documents | `#/documents` |
| Reports & insights | `#/reports` |
| Framework library | `#/frameworks` |
| My access | `#/my-access` |
| Settings | `#/settings` |
| Roles & access | `#/roles` |
| Escalation matrix | `#/escalation-matrix` |

- **Buttons** `Close navigation [menu-close]`, `Open navigation [menu]`, `Search ClearSight⌘ K [search]`, `Toggle light or dark theme [theme]`, `Clear branch scope [cx-clear-scope]`, `Clear all [cx-reset-scope]`, `Clear department scope [cx-clear-scope]`, `Clear unit scope [cx-clear-scope]`.
- **Destinations** `#/my-workspace`, `#/home`, `#/inbox`, `#/work`, `#/programs`, `#/forms`, `#/vendors`, `#/risks`, `#/privacy`, `#/documents`, `#/reports`, `#/frameworks`, `#/my-access`, `#/settings`, `#/roles`, `#/escalation-matrix`.
- **Fields and filters** `scope-branch (select)`, `scope-department (select)`, `scope-unit (select)`.

See [shell controls](evidence/SHELL_CONTROLS.jsonl) for each sampled item and option. Search, drawer, modal lifecycle, focus restoration and toast status are specified in [Shell](../modules/SHELL.md).

## my-workspace

Switch demo identity, responsibility lens and scope; open prioritized tasks and source records. Source `role-experience.js:233`, `role-experience.js:234`. Expected operation and guards in [F01](REQUIREMENTS_TRACEABILITY.md#f01).

- **Destinations** `#/my-access`, `#/inbox`, `#/document`, `#/kri-return`, `#/activity`, `#/rcsa-review`, `#/documents`, `#/work`, `#/home`, `#/reports`, `#/settings`, `#/work-item`, `#/program`, `#/kri-returns`, `#/risks`, `#/vendors`, `#/escalation-matrix`, `#/privacy-case`, `#/access-review`, `#/roles`.
- **Fields and filters** `Working identity (select)`.
- **Buttons** `All responsibilities [re212-lens]`, `Independent review [re212-lens]`, `Leadership reporting [re212-lens]`, `Capture & respond [re212-lens]`, `Program ownership [re212-lens]`, `Access administration [re212-lens]`.
- **Sections and chart headings** `Your next actions`, `Manage documents`, `Independent review queue`, `Review scoped insights`, `Management reports`, `Programs you are accountable for`, `Prepare branch returns`, `Maintain risks & controls`, `Onboard a supplier`, `Test escalation routing`, `No open actions assigned to you in this view`, `Review people’s access`, `Review role policy`.
- **Table columns** `Your next action`, `Source / responsibility`, `Due`, `Next action`, `Program`, `Target / due`, `Response progress`.

## my-access

Inspect effective access, assignments, restrictions and explanations. Source `role-experience.js:233`, `role-experience.js:234`. Expected operation and guards in [F02](REQUIREMENTS_TRACEABILITY.md#f02).

- **Destinations** `#/my-workspace`, `#/my-access`, `#/settings`.
- **Fields and filters** `Working identity (select)`, `permission (select)`, `scope (select)`.
- **Sections and chart headings** `Capabilities in the selected location`, `Why this action is available or blocked`, `Active assignments and restrictions`.
- **Table columns** `Module`, `View`, `Create / edit`, `Submit`, `Approve`, `Export`, `Manage`, `Policy source`, `Effect`, `Assignment scope`.
- **Form bindings** `data-re212-access`.
- **Buttons** `Inspect decision`.

## home

Change scope and period, inspect metrics and open source drill-downs. Source `app.js:73`. Expected operation and guards in [F03](REQUIREMENTS_TRACEABILITY.md#f03).

- **Destinations** `#/reports`, `#/my-workspace`, `#/insight-detail`, `#/risk`, `#/kri-return`, `#/program`, `#/settings`, `#/home`.
- **Fields and filters** `Loss summary period (select)`, `KRI reporting period (select)`.
- **Sections and chart headings** `Priorities for this location`, `Core banking service interruption`, `Unauthorized privileged access`, `Third-party data exposure`, `Cash shortages`, `Reporting confidence`, `Assessment targets within the selected location`, `Compare branches`, `Recorded net loss by location`, `Reporting boundary`, `No exceptions in the available records`, `No assessed target is confined to this location`, `Compare units`.
- **Buttons** `Assign follow-up [br-followup]`, `Review existing action [task-detail]`.
- **Table columns** `Program / target`, `Assessment boundary`, `Current accepted result`, `Branch`, `Risks / above appetite`, `Recorded net loss · NGN`, `Periodic KRI coverage`, `Overdue actions`, `Category`, `Value`, `Context`, `Unit`.
- **Disclosures** `View chart data`.

## insight-detail

Open driver, location or exception detail and its source; export where offered. Source `board-reports.js:194`, `insights.js:258`, `insights.js:260`. Expected operation and guards in [F04](REQUIREMENTS_TRACEABILITY.md#f04).

- **Destinations** `#/reports`, `#/risk`, `#/loss`, `#/settings`.
- **Buttons** `Export these loss rows [ix-detail-export]`.
- **Sections and chart headings** `3 risk exceptions · ₦18.0m recorded net loss`, `Residual ratings and appetite`, `Recorded net loss by event`, `Risk records`, `Linked loss records`.
- **Disclosures** `View chart data`.
- **Table columns** `Category`, `Value`, `Context`, `Risk / accountable unit`, `Residual vs appetite`, `Owner`, `Next action`, `Event`, `Occurred / location`, `Gross`, `Recovered`, `Net`.

## frameworks

Select framework, browse requirements and mapped questions, start or resume adoption. Source `app.js:73`. Expected operation and guards in [F05](REQUIREMENTS_TRACEABILITY.md#f05).

- **Destinations** `#/adopt`, `#/settings`.
- **Buttons** `BABanking assurance baselineInternal baseline · Seed edition 1.0Governance, access, data protection and operational resilience.8 requirements15 linked questionsMonitoring defaults included [select-framework]`, `TPThird-party assuranceContractual assurance · Seed edition 1.0Service-specific checks for outsourced technology and data services.5 requirements9 linked questionsMonitoring defaults included [select-framework]`, `OROperational resilienceInternal baseline · Seed edition 1.0Recovery testing, incident handling and ownership.3 requirements6 linked questionsMonitoring defaults included [select-framework]`, `Adopt this framework [start-adoption]`.
- **Sections and chart headings** `Banking assurance baseline`, `Third-party assurance`, `Operational resilience`, `Adoption creates a program`, `Review requirements`, `Review data quality`, `Assign & publish`.

## adopt

Step through requirements, tailoring/applicability, quality rules, people and publish. Source `app.js:73`. Expected operation and guards in [F06](REQUIREMENTS_TRACEABILITY.md#f06).

- **Destinations** `#/home`, `#/frameworks`, `#/form-builder`, `#/settings`.
- **Buttons** `Save draft [save-draft]`, `1RequirementsScope, applicability and questions [wizard-step]`, `2Data quality & monitoringFreshness, validation and evidence [wizard-step]`, `3People & publishingOwner, respondents and cadence [wizard-step]`, `Bank [scope-type]`, `Internal units [scope-type]`, `Vendor engagements [scope-type]`, `Review [tailor]`, `Continue [wizard-step]`.
- **Sections and chart headings** `Program scope`, `Review requirements`, `Banking assurance baseline · 2026`, `Included targets`, `Assessment forms included in this seed`.
- **Fields and filters** `data-draft (input)`, `Include Assign accountable ownership (checkbox)`, `Include Maintain approved policies (checkbox)`, `Include Protect privileged access (checkbox)`, `Include Review access rights (checkbox)`, `Include Protect sensitive information (checkbox)`, `Include Test service recovery (checkbox)`, `Include Oversee outsourced services (checkbox)`, `Include Manage and learn from incidents (checkbox)`, `data-fa-seed (checkbox)`.
- **Disclosures** `View source and linked questions`.

## programs

Search/filter program catalog and open a program. Source `app.js:73`. Expected operation and guards in [F07](REQUIREMENTS_TRACEABILITY.md#f07).

- **Destinations** `#/adopt`, `#/program`, `#/settings`.
- **Fields and filters** `Search programs (input)`.
- **Table columns** `Program & framework`, `Scope`, `Assessment coverage`, `Satisfied requirements`, `Owner`.

## program

Switch target and overview/requirements/assessments/documents/monitoring/activity tabs. Source `app.js:73`. Expected operation and guards in [F08](REQUIREMENTS_TRACEABILITY.md#f08).

- **Destinations** `#/assessment-history`, `#/home`, `#/programs`, `#/assessment`, `#/program`, `#/settings`, `#/documents`, `#/document`.
- **Buttons** `Assign a named respondent [at-assign]`, `Inspect [program-requirement]`.
- **Fields and filters** `Assessment target (select)`, `Demo user (select)`, `data-program-target (select)`, `Search named respondents, forms or reviewers (input)`.
- **Sections and chart headings** `Requirement outcomes`, `Next response responsibility`, `Source & accountability`, `Named response assignments`, `No named response assignments`, `Program requirements`, `Documents`, `Quality & monitoring policies`, `Program activity`, `No new activity`.
- **Table columns** `Requirement`, `Conclusion`, `Reviewed`, `Requirement & expectation`, `Applicability`, `Respondents`, `Evaluation`, `Document / assessment context`, `Submitted by / assigned reviewer`, `Dates`, `Review state`, `Question`, `Freshness`, `Documents`, `Verification`.

## requirement-review

Inspect answers and document provenance; record requirement decision/rationale. Source `journeys.js:260`. Expected operation and guards in [F09](REQUIREMENTS_TRACEABILITY.md#f09).

- **Destinations** `#/program`, `#/settings`.
- **Fields and filters** `Demo user (select)`.
- **Sections and chart headings** `Current accepted conclusion`, `Choose the accepted response source`, `No current accepted response source`.

## forms

Browse instruments and smart questions, preview or open builder. Source `app.js:73`. Expected operation and guards in [F10](REQUIREMENTS_TRACEABILITY.md#f10).

- **Buttons** `New form [fa-create]`, `Control assessmentRatings, supporting documents and sign-off.9 questions [cx-use-template]`, `Vendor reviewQuestionnaire and service-by-service table.7 questions [cx-use-template]`, `Automated checksAvailability, response time and data checks.5 checks [cx-use-template]`, `Assign [fa-attach]`, `Inspect [inspect-question]`, `Create form [fa-create]`, `Attach [fa-attach]`.
- **Sections and chart headings** `Start with a template`, `Your forms 3`, `No named response assignments`, `Question library`, `Human input. Live-source fields. Or both.`, `Branch control self-assessment`, `Technical control verification`, `Outsourced service assurance`.
- **Destinations** `#/forms`, `#/check-runs`, `#/form-builder`, `#/form-response`, `#/settings`, `#/assessment-history`, `#/external-assessments`, `#/adopt`.
- **Fields and filters** `Find a form (input)`, `Demo user (select)`, `Search named respondents, forms or reviewers (input)`, `Search questions (input)`, `Search forms (input)`.
- **Table columns** `Form`, `Contents`, `Status`, `Question`, `Linked requirements`, `Type`, `Freshness`.

## form-builder

Add/reorder/duplicate/remove fields and edit type, conditions, grid, options, validators and settings; preview/publish. Source `forms.js:209`. Expected operation and guards in [F11](REQUIREMENTS_TRACEABILITY.md#f11).

- **Destinations** `#/forms`, `#/form-response`, `#/settings`.
- **Buttons** `Settings [fa-settings]`, `Publish [fa-publish]`, `Question [cx-add]`, `Table [cx-add-table]`, `Automated check [cx-add-check]`, `Duplicate [cx-duplicate]`, `Move up [fa-move]`, `Move down [fa-move]`, `Delete [fa-remove]`, `Remove choice 1 [cx-option-remove]`, `Remove choice 2 [cx-option-remove]`, `Remove choice 3 [cx-option-remove]`, `+ Add choice [cx-option-add]`, `Dropdown ▾ [cx-format]`, `Person answers [cx-source]`, `Rules [cx-rules]`, `Insert question after question 1 [cx-insert]`, `Date ▾ [cx-format]`, `Insert question after question 2 [cx-insert]`, `Remove choice 4 [cx-option-remove]`, `+ Choice [cx-option-add]`, `Remove row 1 [cx-row-remove]`, `Remove row 2 [cx-row-remove]`, `Remove row 3 [cx-row-remove]`, `+ Add row [cx-row-add]`, `Rating grid ▾ [cx-format]`, `Insert question after question 3 [cx-insert]`, `Multi-choice grid ▾ [cx-format]`, `Insert question after question 4 [cx-insert]`, `Text answer [cx-column]`, `Dropdown [cx-column]`, `Choose several [cx-column]` and 21 more in rendered evidence.
- **Fields and filters** `Form title (input)`, `Form introduction (textarea)`, `Question 1 title (input)`, `Question 1 guidance (input)`, `Choice 1 (input)`, `Choice 2 (input)`, `Choice 3 (input)`, `data-cx-required (checkbox)`, `Question 2 title (input)`, `Question 2 guidance (input)`, `Question 3 title (input)`, `Question 3 guidance (input)`, `Choice 4 (input)`, `Row 1 (input)`, `Daily cash reconciliation Effective sample answer (radio)`, `Daily cash reconciliation Partially effective sample answer (radio)`, `Daily cash reconciliation Ineffective sample answer (radio)`, `Daily cash reconciliation Not applicable sample answer (radio)`, `Row 2 (input)`, `Dual approval of payments Effective sample answer (radio)`, `Dual approval of payments Partially effective sample answer (radio)`, `Dual approval of payments Ineffective sample answer (radio)`, `Dual approval of payments Not applicable sample answer (radio)`, `Row 3 (input)`, `User access review Effective sample answer (radio)`, `User access review Partially effective sample answer (radio)`, `User access review Ineffective sample answer (radio)`, `User access review Not applicable sample answer (radio)`, `Question 4 title (input)`, `Question 4 guidance (input)`, `Cash reconciliation Policy sample answer (checkbox)`, `Cash reconciliation System log sample answer (checkbox)` and 38 more in rendered evidence.
- **Disclosures** `···`.
- **Table columns** `Assessment item`, `+ Choice`, `Text answer`, `Dropdown`, `Choose several`, `Number`, `Calculation`, `Date`.

## form-response

Enter responses or grid cells; attach documents; save/submit and revisit history. Source `forms.js:209`. Expected operation and guards in [F12](REQUIREMENTS_TRACEABILITY.md#f12).

- **Destinations** `#/form-builder`, `#/forms`, `#/check-runs`, `#/settings`.
- **Buttons** `Load example answers [fa-example]`, `Add row [fa-add-row]`, `Remove last row [fa-remove-row]`, `Paste table (TSV) [fa-paste]`, `Attach document [doc-form-file]`, `Save designer preview [fa-submit]`, `Reset response preview [fl-reset-preview]`.
- **Sections and chart headings** `Branch or operating unit *`, `Assessment date *`, `Control operating effectiveness *`, `Evidence available for each control *`, `Risk and control assessment grid *`, `Is multi-factor authentication enforced for all privileged accounts? *`, `Date of the latest privileged-access review *`, `Privileged-access review evidence *`, `Are there unresolved exceptions? *`, `Remediation action register`, `I confirm these answers reflect the scoped assessment *`, `Assessment status`, `Assessment rules`.
- **Fields and filters** `fa-branch (select)`, `fa-period (date)`, `controls-0 (radio)`, `controls-1 (radio)`, `controls-2 (radio)`, `channels-0 (checkbox)`, `channels-1 (checkbox)`, `channels-2 (checkbox)`, `Cash reconciliation — Control / risk (text)`, `Cash reconciliation — Design (select)`, `Cash reconciliation — Test methods (select)`, `Cash reconciliation — Likelihood (number)`, `Cash reconciliation — Impact (number)`, `Cash reconciliation — Evidence reference (text)`, `Payment authorization — Control / risk (text)`, `Payment authorization — Design (select)`, `Payment authorization — Test methods (select)`, `Payment authorization — Likelihood (number)`, `Payment authorization — Impact (number)`, `Payment authorization — Evidence reference (text)`, `fa-mfa (radio)`, `fa-access_review (date)`, `fa-exceptions (radio)`, `Action 1 — Action (text)`, `Action 1 — Owner (text)`, `Action 1 — Due date (date)`, `fa-signoff (checkbox)`, `Required only when technical checks are missing, stale or unknown. (textarea)`.
- **Table columns** `Assessment item`, `Effective`, `Partially effective`, `Ineffective`, `Not applicable`, `Daily cash reconciliation`, `Dual approval of payments`, `User access review`, `Policy`, `System log`, `Sample testing`, `Walkthrough`, `Cash reconciliation`, `Payment authorization`, `User access`, `Control / risk`, `Design`, `Test methods`, `Likelihood`, `Impact`, `Residual scoreCalculated`, `Evidence reference`, `Action`, `Owner`, `Due date`.

## assessment

Open named response, answer, link supporting documents, save and submit. Source `app.js:73`. Expected operation and guards in [F13](REQUIREMENTS_TRACEABILITY.md#f13).

- **Destinations** `#/program`, `#/settings`.
- **Buttons** `Assign a respondent [at-assign]`.
- **Fields and filters** `Demo user (select)`.
- **Sections and chart headings** `No named response assignments`.

## assessment-history

Filter respondents/state, open exact response and export history. Source `assessment-tracking.js:160`, `assessment-tracking.js:161`. Expected operation and guards in [F14](REQUIREMENTS_TRACEABILITY.md#f14).

- **Destinations** `#/programs`, `#/assessment-history`, `#/settings`.
- **Buttons** `Export history [at-history-export]`.
- **Fields and filters** `Demo user (select)`, `data-at-filter (select)`.
- **Sections and chart headings** `Assignments and current responsibility`, `No named response assignments`, `Every submitted response`, `No submitted responses yet`, `Assignment and response activity`, `No new activity recorded`.

## assessment-review

Review submitted answer set and document versions; approve, return or challenge where offered. Source `assessment-tracking.js:160`, `assessment-tracking.js:161`. Expected operation and guards in [F15](REQUIREMENTS_TRACEABILITY.md#f15).

- **Destinations** `#/assessment-history`, `#/settings`.

## assessment-insights

Open response accountability and filter, apply/revert, drill in, export or prepare pack. Source `assessment-reporting.js:57`, `assessment-reporting.js:59`. Expected operation and guards in [F16](REQUIREMENTS_TRACEABILITY.md#f16).

- **Buttons** `Save live view [ix-save-view]`, `Export accountability CSV [arp-export-assignments]`, `Prepare board pack [ix-new-report]`, `Apply view`, `Revert edits [sa215-revert-filters]`, `Clear response filters [sa215-reset-filters]`, `Export submission history [arp-export-history]`, `Print this view [print]`.
- **Destinations** `#/programs`, `#/reports`, `#/settings`, `#/assessment-insights`.
- **Form bindings** `data-sa215-applied={"program":"","person":"","reviewer":"","state":""} data-sa215-valid=true`.
- **Fields and filters** `program (select)`, `person (select)`, `reviewer (select)`, `state (select)`.
- **Sections and chart headings** `All branches / All departments / All units`, `Current response position`, `Independent review queue`, `Management follow-up`, `No outstanding response follow-up in this view`, `Named response register`, `No matching records`, `Submitted-cycle history`, `Head Office`.
- **Disclosures** `View chart data`, `0 captured submission records`, `Population, attribution and interpretation`.
- **Table columns** `Category`, `Value`, `Context`, `Respondent / capture identity`, `Program / target / cycle`, `Current review position`, `Assigned reviewer / due`, `Submission / source`, `Respondent / submitted by`, `Submitted / state`, `Independent review`, `Source fingerprint`.

## external-assessments

Browse and filter external request register and open request. Source `external-assessments.js:221`, `external-assessments.js:222`. Expected operation and guards in [F17](REQUIREMENTS_TRACEABILITY.md#f17).

- **Buttons** `Assign an external respondent [ex212-assign]`.
- **Destinations** `#/forms`, `#/check-runs`, `#/external-assessments`, `#/settings`, `#/my-access`.
- **Fields and filters** `Demo user (select)`, `Search recipient, assessment or current request (input)`.
- **Sections and chart headings** `Named external responses`, `No external response assignments in this view`.

## external-assessment-request

Prepare request or select pinned references, export recipient HTML, inspect/import response and manage lifecycle. Source `external-assessments.js:221`, `external-assessments.js:222`. Expected operation and guards in [F18](REQUIREMENTS_TRACEABILITY.md#f18).

- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/external-assessments`, `#/settings`.

## vendors

Search/filter engagements and switch assessment/onboarding tabs. Source `app.js:73`. Expected operation and guards in [F19](REQUIREMENTS_TRACEABILITY.md#f19).

- **Destinations** `#/vendors`, `#/vendor`, `#/vendor-review`, `#/settings`, `#/program`.
- **Buttons** `Onboard a vendor [new-vendor]`, `Complete onboarding [vo-start-existing]`.
- **Fields and filters** `Search supplier, service, owner or lifecycle state (input)`, `Working identity (select)`.
- **Sections and chart headings** `Service engagements`, `Prepare the dossier`, `Confirm & approve`, `Complete due diligence`, `Review activation`, `Onboarding dossiers`, `Start the first structured intake`, `Complete existing onboarding records`, `Third-party assurance programs`.
- **Table columns** `Supplier / service`, `Location / owner`, `Lifecycle`, `Review checkpoint`, `Owner / location`, `Current stage`, `Program`, `Engagements`, `Owner`.

## vendor

Inspect engagement tabs, assessment, document and lifecycle links. Source `app.js:73`. Expected operation and guards in [F20](REQUIREMENTS_TRACEABILITY.md#f20).

- **Buttons** `Complete onboarding [vo-start-existing]`, `Assess this engagement [vendor-assess]`, `Named supplier requests [vendor-portal]`, `Review lifecycle [activate-engagement]`.
- **Destinations** `#/home`, `#/vendors`, `#/program`, `#/documents`, `#/document`, `#/vendor`, `#/vendor-review`, `#/settings`.
- **Sections and chart headings** `Service-specific assurance`, `Documents`, `Other services from this supplier`, `Relationship details`, `Onboarding gates`, `Periodic review and service lifecycle`.
- **Table columns** `Document / assessment context`, `Submitted by / assigned reviewer`, `Dates`, `Review state`.

## vendor-intake

Capture vendor, service, criticality, scope, data/access and accountability in guided steps. Source `vendor-onboarding.js:214`, `vendor-onboarding.js:215`. Expected operation and guards in [F21](REQUIREMENTS_TRACEABILITY.md#f21).

- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/vendors`, `#/settings`.

## vendor-onboarding

Review readiness, assign work, follow due diligence and activate where eligible. Source `vendor-onboarding.js:214`, `vendor-onboarding.js:215`. Expected operation and guards in [F22](REQUIREMENTS_TRACEABILITY.md#f22).

- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/vendors`, `#/settings`.

## vendor-requests

Prepare and inspect vendor assessment requests and respond via canonical handoff. Source `vendor-onboarding.js:214`, `vendor-onboarding.js:215`. Expected operation and guards in [F23](REQUIREMENTS_TRACEABILITY.md#f23).

- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/vendors`, `#/settings`.

## vendor-review

Record periodic review, remediation or lifecycle decision. Source `workflow-completion.js:112`, `workflow-completion.js:114`. Expected operation and guards in [F24](REQUIREMENTS_TRACEABILITY.md#f24).

- **Fields and filters** `Working identity (select)`.
- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/vendors`, `#/settings`.

## risks

Filter risk register, view heatmap and open risk records. Source `app.js:73`. Expected operation and guards in [F25](REQUIREMENTS_TRACEABILITY.md#f25).

- **Buttons** `Record loss [new-loss]`, `Add risk [new-risk]`, `Head Office1 loss event · 0 near misses₦12,000,000 [cx-drill-scope]`, `Ikeja2 loss events · 1 near miss₦11,500,000 [cx-drill-scope]`, `Enugu1 loss event · 0 near misses₦1,000,000 [cx-drill-scope]`, `Clear matrix filter [clear-matrix]`, `5 [matrix-filter]`, `10 [matrix-filter]`, `15 [matrix-filter]`, `20 [matrix-filter]`, `25 [matrix-filter]`, `4 [matrix-filter]`, `8 [matrix-filter]`, `12 [matrix-filter]`, `16 [matrix-filter]`, `3 [matrix-filter]`, `6 [matrix-filter]`, `9 [matrix-filter]`, `212 [matrix-filter]`, `115 [matrix-filter]`, `2 [matrix-filter]`, `26 [matrix-filter]`, `18 [matrix-filter]`, `1 [matrix-filter]`, `Open [risk-detail]`.
- **Destinations** `#/risks`, `#/rcsa`, `#/indicators`, `#/losses`, `#/controls`, `#/settings`.
- **Sections and chart headings** `Losses in this scope`, `Losses by branch`, `Residual risk distribution`, `Risk register 6`.
- **Fields and filters** `Loss summary period (select)`, `Search risk title, owner or category (input)`.
- **Table columns** `Risk`, `Location / owner`, `Inherent`, `Residual`, `Appetite`, `Treatment`.

## risk

Inspect overview, assurance and related controls, RCSA, loss and dependencies. Source `journeys.js:260`. Expected operation and guards in [F26](REQUIREMENTS_TRACEABILITY.md#f26).

- **Destinations** `#/risks`, `#/risk`, `#/loss-insights`, `#/rcsa-review`, `#/settings`.
- **Buttons** `Record linked loss [new-loss]`, `Edit risk context [wf29-risk-edit]`.
- **Sections and chart headings** `Risk statement`, `Current baseline & appetite`, `Continue the current risk assessment`.

## risk-edit

Edit risk context and save. Source `workflow-completion.js:112`, `workflow-completion.js:114`. Expected operation and guards in [F27](REQUIREMENTS_TRACEABILITY.md#f27).

- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/risks`, `#/settings`.

## rcsa

Pick cycle, review progress and open risk assessment. Source `app.js:73`. Expected operation and guards in [F28](REQUIREMENTS_TRACEABILITY.md#f28).

- **Buttons** `Create cycle [new-cycle]`.
- **Destinations** `#/risks`, `#/rcsa`, `#/indicators`, `#/losses`, `#/controls`, `#/rcsa-review`, `#/settings`.
- **Sections and chart headings** `Technology · Q4 2026`, `Payments · Q4 2026`, `Retail Operations · Q4 2026`, `Assessment lifecycle`, `Assess & substantiate`, `Challenge or accept`, `Update the register`.

## rcsa-review

Edit draft, submit for review or independently decide. Source `app.js:73`. Expected operation and guards in [F29](REQUIREMENTS_TRACEABILITY.md#f29).

- **Destinations** `#/home`, `#/rcsa`, `#/rcsa-review`, `#/settings`.
- **Sections and chart headings** `Cycle population`, `Unauthorized privileged access`, `First-line assessment`.
- **Form bindings** `data-submit=rcsa-submit data-cycle=RCSA-01 data-risk=RSK-01 data-wf29-rcsa=true`.
- **Fields and filters** `effectiveness (select)`, `evidence (select)`, `likelihood (select)`, `impact (select)`, `rationale (textarea)`.
- **Buttons** `Save & exit [wf29-rcsa-exit]`, `Submit for independent review`.

## controls

Filter register and open controls or draft editor. Source `app.js:73`. Expected operation and guards in [F30](REQUIREMENTS_TRACEABILITY.md#f30).

- **Buttons** `Add control [new-control]`, `Inspect [control-detail]`.
- **Destinations** `#/risks`, `#/rcsa`, `#/indicators`, `#/losses`, `#/controls`, `#/settings`.
- **Fields and filters** `Search controls (input)`, `Business unit filter (select)`.
- **Sections and chart headings** `Implemented controls`.
- **Table columns** `Control`, `Owner / unit`, `Effectiveness`, `Requirement mappings`, `Risk links`.

## control

Inspect implementation, links, testing and evidence; start permitted work. Source `journeys.js:260`, `workflow-completion.js:112`. Expected operation and guards in [F31](REQUIREMENTS_TRACEABILITY.md#f31).

- **Buttons** `Edit implementation [wf29-control-edit]`, `Record a control test [wf29-control-test]`.
- **Sections and chart headings** `How the control operates`, `Requirement and risk context`, `Control tests and independent conclusions`, `No documented test runs`, `Implementation history`, `No changes recorded`.
- **Destinations** `#/risk`, `#/settings`.

## control-editor

Create/edit controls and link implementation scope, owner and risks. Source `workflow-completion.js:112`, `workflow-completion.js:114`. Expected operation and guards in [F32](REQUIREMENTS_TRACEABILITY.md#f32).

- **Destinations** `#/controls`, `#/settings`.

## control-test

Capture test draft/evidence, submit and review. Source `workflow-completion.js:112`, `workflow-completion.js:114`. Expected operation and guards in [F33](REQUIREMENTS_TRACEABILITY.md#f33).

- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/controls`, `#/settings`.

## indicators

Filter indicators/threshold status and navigate to branch returns or library. Source `app.js:73`. Expected operation and guards in [F34](REQUIREMENTS_TRACEABILITY.md#f34).

- **Buttons** `Add indicator [new-indicator]`, `Record observation [observe-indicator]`.
- **Destinations** `#/kri-returns`, `#/indicators`, `#/kri-library`, `#/reports`, `#/settings`.
- **Fields and filters** `Search indicator or risk (input)`.
- **Table columns** `Indicator`, `Current observation`, `Threshold`, `Condition`, `Observed`.

## indicator

Inspect threshold boundaries, observations and owner, or configure where offered. Source `branch-kri.js:328`, `branch-kri.js:330`. Expected operation and guards in [F35](REQUIREMENTS_TRACEABILITY.md#f35).

- **Destinations** `#/indicators`, `#/risk`, `#/work`, `#/escalation-matrix`, `#/settings`.
- **Buttons** `Record observation [observe-indicator]`.
- **Sections and chart headings** `Observation history`, `No dated history`, `Response and accountability`.

## kri-library

Search canonical question catalog, inspect configuration and export mapping. Source `branch-kri.js:328`, `branch-kri.js:330`. Expected operation and guards in [F36](REQUIREMENTS_TRACEABILITY.md#f36).

- **Buttons** `Create reporting cycle [ix-new-cycle]`, `Inspect rule [k28-policy]`.
- **Destinations** `#/kri-returns`, `#/indicators`, `#/kri-library`, `#/reports`, `#/settings`.
- **Fields and filters** `Search question, type or source column (input)`.
- **Sections and chart headings** `Reporting definitions`.
- **Table columns** `Question / workbook column`, `Type`, `Interpretation`, `Follow-up`.

## kri-returns

Select cycle and location, inspect return states and open a branch worksheet. Source `branch-kri.js:328`, `insights.js:258`, `insights.js:260`. Expected operation and guards in [F37](REQUIREMENTS_TRACEABILITY.md#f37).

- **Buttons** `New reporting cycle [ix-new-cycle]`, `Export accepted answers [k28-export]`.
- **Destinations** `#/kri-returns`, `#/indicators`, `#/kri-library`, `#/reports`, `#/kri-return`, `#/settings`.
- **Sections and chart headings** `Every exception needs an explanation and an owner.`, `Reporting population`, `What happens after submission?`, `Question and policy provenance`.
- **Fields and filters** `KRI reporting period (select)`, `Find a branch, owner or return status (input)`.
- **Table columns** `Branch / region`, `Accountable owner`, `State`, `Completeness`, `Current return findings`, `Due`.

## kri-return

Fill structured grid, mark data states, save, submit, review or request changes. Source `branch-kri.js:328`, `insights.js:258`, `insights.js:260`. Expected operation and guards in [F38](REQUIREMENTS_TRACEABILITY.md#f38).

- **Destinations** `#/kri-returns`, `#/kri-return`, `#/settings`.
- **Buttons** `Save draft [ix-return-save]`, `Review & submit [k28-review]`, `Export return [k28-export-return]`, `Yes [k28-answer]`, `No [k28-answer]`.
- **Fields and filters** `sourceRef (text)`, `region (text)`, `directorate (text)`, `remarks (textarea)`, `Cash overages (number)`, `Cash overages availability (select)`, `Inspection register / ticket / evidence reference (input)`, `Cash shortages (number)`, `Cash shortages availability (select)`, `Cash suppressed (number)`, `Cash suppressed availability (select)`, `Cash-receiving tellers (number)`, `Cash-receiving tellers availability (select)`, `Functional thermal printers (number)`, `Functional thermal printers availability (select)`, `Faulty UV lights (number)`, `Faulty UV lights availability (select)`, `Foreign currency detector faulty availability (select)`, `Very dirty naira notes received availability (select)`.
- **Sections and chart headings** `Cash & counter operations`, `Cash overages`, `Cash shortages`, `Cash suppressed`, `Cash-receiving tellers`, `Functional thermal printers`, `Faulty UV lights`, `Foreign currency detector faulty`, `Very dirty naira notes received`, `Version and review history`.
- **Disclosures** `Question, source and interpretation`.

## kri-cycle

Configure reporting period, branch coverage, owners and review routing. Source `branch-kri.js:328`, `insights.js:258`, `insights.js:260`. Expected operation and guards in [F39](REQUIREMENTS_TRACEABILITY.md#f39).

- **Sections and chart headings** `No cycle in preparation`.
- **Buttons** `Start setup [ix-new-cycle]`.
- **Destinations** `#/settings`.

## losses

Search/filter list, inspect measures and open capture, import or workspace. Source `app.js:73`. Expected operation and guards in [F40](REQUIREMENTS_TRACEABILITY.md#f40).

- **Buttons** `Record loss / near miss [new-loss]`, `Apply`, `Export filtered register [l29-export]`.
- **Destinations** `#/loss-insights`, `#/risks`, `#/rcsa`, `#/indicators`, `#/losses`, `#/controls`, `#/access-review`, `#/loss-import`, `#/loss`, `#/settings`.
- **Fields and filters** `data-l29-actor (select)`, `q (search)`, `currency (select)`, `basis (select)`, `from (date)`, `to (date)`, `state (select)`.
- **Form bindings** `data-l29-form=filters`.
- **Sections and chart headings** `Loss events`, `Source-aligned capture`.
- **Table columns** `Event / reference`, `Location / classification`, `Dates`, `Workflow`, `Gross / verified / unrecovered`.

## loss

Review event, request changes, record financial corrections, receipts/reversals, estimates and closure. Source `journeys.js:260`. Expected operation and guards in [F41](REQUIREMENTS_TRACEABILITY.md#f41).

- **Destinations** `#/losses`, `#/access-review`, `#/loss-insights`, `#/risk`, `#/settings`.
- **Fields and filters** `data-l29-actor (select)`.
- **Buttons** `Propose correction`, `Add received recovery`, `Request closure`, `Facts [ui211-focus]`, `Recoveries [ui211-focus]`, `Action plan [ui211-focus]`, `History [ui211-focus]`, `Request reversal`.
- **Sections and chart headings** `Financial record & transaction context`, `Recovery ledger`, `Remediation & recovery pursuit`, `Review history`.
- **Table columns** `Receipt / source`, `Received`, `Amount`, `State / verification`.

## loss-intake

Capture actual loss/near miss in guided steps and save or submit. Source —. Expected operation and guards in [F42](REQUIREMENTS_TRACEABILITY.md#f42).

- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/losses`, `#/settings`.

## loss-import

Download template, parse worksheet, review rows/errors and stage valid drafts. Source —. Expected operation and guards in [F43](REQUIREMENTS_TRACEABILITY.md#f43).

- **Destinations** `#/losses`, `#/access-review`, `#/loss-insights`, `#/loss-import`, `#/settings`.
- **Buttons** `Download column template [l29-template]`, `Review import`.
- **Fields and filters** `data-l29-actor (select)`, `data-l29-csv (file)`, `csv (textarea)`.
- **Sections and chart headings** `Load a CSV copy of the loss worksheet`.
- **Form bindings** `data-l29-form=import`.

## loss-insights

Filter cohort and receipts, apply/revert, drill/export/save view or prepare pack. Source `loss-reporting.js:95`, `loss-reporting.js:97`. Expected operation and guards in [F44](REQUIREMENTS_TRACEABILITY.md#f44).

- **Buttons** `Save live view [ix-save-view]`, `Export loss cohort [lrp-export-cohort]`, `Prepare board pack [ix-new-report]`, `Apply view`, `Revert edits [sa215-revert-filters]`, `Reset loss view [sa215-reset-filters]`, `Export receipt activity [lrp-export-receipts]`, `Print this view [print]`.
- **Destinations** `#/losses`, `#/reports`, `#/loss`, `#/loss-insights`, `#/settings`.
- **Form bindings** `data-sa215-applied={"basis":"recognition","from":"2026-08-16","to":"2026-11-13","currency":"NGN"} data-sa215-valid=true`.
- **Fields and filters** `basis (select)`, `from (date)`, `to (date)`, `currency (select)`, `Loss concentration grouping (select)`.
- **Sections and chart headings** `All branches / All departments / All units · NGN · Date of occurrence`, `Management follow-up`, `Hosting outage response`, `Document exposure response`, `Payment settlement error`, `Branch reconciliation correction`, `Where the unrecovered amount concentrates`, `Confidence and reporting boundaries`, `Age of unrecovered losses`, `How long losses take to be recognised`, `Recovery prospects recorded by management`, `Cash recovery activity in the selected window`, `Reviewed losses by the selected date basis`, `Source reconciliation`, `No matching records`, `Ikeja · NGN · Date of recognition`, `No open actual-loss balances in this cohort`.
- **Disclosures** `View chart data`, `5 reviewed loss records in the selected cohort`, `3 cash-receipt entries in the selected window`, `0 approved recovery reversals in the selected window`, `Definitions and limitations`, `0 reviewed loss records in the selected cohort`, `1 cash-receipt entries in the selected window`, `2 accepted records excluded because the selected date basis is missing`.
- **Table columns** `Category`, `Value`, `Context`, `Event / account / group`, `Occurrence / recognition / reporting`, `Location / owner`, `Gross / retained recovery / unrecovered`, `Receipt / loss`, `Date`, `Verified amount`, `Source / reviewer`, `Reversal date`, `Amount reversed`, `Reason / reviewer`, `Loss record`, `Occurrence`, `Recognition`, `Reporting month`.

## documents

Browse folders, search, filter archive/format/status/sort and bulk select, upload/manage or open exact version. Source `documents.js:465`, `documents.js:467`. Expected operation and guards in [F45](REQUIREMENTS_TRACEABILITY.md#f45).

- **Buttons** `Upload files [doc-upload]`, `Clear document filters [dm212-clear-filters]`, `All documents [doc-folder]`, `Compliance [doc-folder]`, `Operations [doc-folder]`, `Third parties [doc-folder]`, `Privacy [doc-folder]`, `Management reports [doc-folder]`, `New folder [doc-new-folder]`, `Archived [doc-archived]`, `Export displayed document register [doc-export]`, `Move [doc-bulk-move]`, `Archive [doc-bulk-archive]`, `Clear [doc-clear-selected]`, `Upload documents [doc-upload]`.
- **Destinations** `#/documents`, `#/approvals`, `#/data-health`, `#/document`, `#/settings`.
- **Fields and filters** `docOwner (select)`, `docClass (select)`, `docLife (select)`, `docLinked (select)`, `Search documents (input)`, `File format (select)`, `Document state (select)`, `Sort documents (select)`, `Select all displayed documents (checkbox)`, `Select Access review procedure (checkbox)`, `Select Ikeja payment observations · October (checkbox)`, `Select Hosting service review notes (checkbox)`, `Select Privileged-account extract.csv (checkbox)`, `Select Reconciliation sample.csv (checkbox)`, `Select Service recovery test.pdf (checkbox)`, `Select Atlas hosting assurance.pdf (checkbox)`, `Select Access review sign-off.pdf (checkbox)`, `Select Cedar data handling policy.pdf (checkbox)`, `data-d210-actor (select)`.
- **Sections and chart headings** `Folders`, `Document review queue`, `No matching records`, `No documents match`.
- **Table columns** `Document`, `Location / owner`, `Version`, `State`, `Document / assessment context`, `Submitted by / assigned reviewer`, `Dates`, `Review state`.

## document

Open details/preview/compare and exact-version download; manage metadata or archive/restore. Source `documents.js:465`, `documents.js:467`. Expected operation and guards in [F46](REQUIREMENTS_TRACEABILITY.md#f46).

- **Destinations** `#/documents`, `#/document`, `#/settings`.
- **Buttons** `Request approval [approval-new]`, `Upload new version [doc-replace]`, `Download [doc-download]`, `Expand preview [dm212-expand-preview]`, `Move to folder [doc-move]`, `Archive [doc-archive]`.
- **Fields and filters** `data-dm212-version (select)`.
- **Sections and chart headings** `Document preview`, `Document details`, `Ownership and review dates`, `Exact file and provenance`, `Choose another version`, `Check the source link`.
- **Disclosures** `File integrity`, `Verify exact file`.

## document-upload

Choose context/file, metadata, folder and version target and save/replace. Source `documents.js:465`, `documents.js:467`. Expected operation and guards in [F47](REQUIREMENTS_TRACEABILITY.md#f47).

- **Destinations** `#/documents`, `#/settings`.
- **Sections and chart headings** `No upload in progress`.
- **Buttons** `Choose files [doc-upload]`.

## evidence

Use legacy Documents/Evidence entry to review contextual evidence. Source `app.js:73`. Expected operation and guards in [F48](REQUIREMENTS_TRACEABILITY.md#f48).

- **Buttons** `Upload documents [doc-upload]`.
- **Fields and filters** `data-d210-actor (select)`.
- **Destinations** `#/documents`, `#/document`, `#/settings`.
- **Sections and chart headings** `Document review queue`.
- **Table columns** `Document / assessment context`, `Submitted by / assigned reviewer`, `Dates`, `Review state`.

## evidence-review

Inspect exact file version, provenance and freshness; accept, challenge or return where applicable. Source `journeys.js:260`. Expected operation and guards in [F49](REQUIREMENTS_TRACEABILITY.md#f49).

- **Destinations** `#/documents`, `#/document`, `#/program`, `#/settings`.
- **Buttons** `Upload new version [doc-replace]`, `Submit refreshed document [fl-evidence-refresh]`.
- **Fields and filters** `data-d210-actor (select)`.
- **Sections and chart headings** `Assessment context`, `Submission and decision history`.

## approvals

Browse requests and navigate to preparation/review. Source `documents.js:465`, `documents.js:467`. Expected operation and guards in [F50](REQUIREMENTS_TRACEABILITY.md#f50).

- **Destinations** `#/work`, `#/approvals`, `#/settings`.
- **Fields and filters** `Demo user (select)`.
- **Sections and chart headings** `Your pending reviews`, `No requests in this view`.

## approval-request

Prepare package with subject, reviewer and selected exact files. Source `documents.js:465`, `documents.js:467`, `governance-interactions.js:170`. Expected operation and guards in [F51](REQUIREMENTS_TRACEABILITY.md#f51).

- **Destinations** `#/documents`, `#/settings`.

## approval

Inspect exact snapshot and record approval decision. Source `documents.js:465`, `documents.js:467`, `governance-interactions.js:170`. Expected operation and guards in [F52](REQUIREMENTS_TRACEABILITY.md#f52).

- **Destinations** `#/approvals`, `#/settings`.

## privacy

Switch privacy overview/register/DPIA/case surfaces and filter/open records. Source `app.js:73`. Expected operation and guards in [F53](REQUIREMENTS_TRACEABILITY.md#f53).

- **Buttons** `Register activity [new-processing]`, `Log rights request [j-new-case]`, `Report privacy incident [j-new-case]`, `Export register [j-export-ropa]`.
- **Destinations** `#/privacy`, `#/work`, `#/activity`, `#/settings`, `#/privacy-case`.
- **Sections and chart headings** `Needs a decision`, `Register health`, `Related privacy work`, `Saved privacy work`, `No saved drafts`, `Requests & incidents`, `Processing register`.
- **Table columns** `Case`, `Type / activity`, `Owner`, `Received`, `Target / basis`, `State`, `Activity / purpose`, `Accountable location`, `Record state`, `Next review`.
- **Fields and filters** `Search activity, owner or purpose (input)`.

## activity

Inspect processing activity, history, linked DPIA and documents. Source `journeys.js:260`. Expected operation and guards in [F54](REQUIREMENTS_TRACEABILITY.md#f54).

- **Destinations** `#/privacy`, `#/activity`, `#/control`, `#/dpia`, `#/settings`.
- **Buttons** `Export record [j-export-activity]`, `Start linked DPIA [j-start-dpia]`.
- **Sections and chart headings** `Activity overview`, `Linked work`, `Programs & assurance`, `Control implementations`, `Privacy impact assessments`.

## activity-wizard

Register/edit activity across capture steps and prepare for review. Source `journeys.js:260`. Expected operation and guards in [F55](REQUIREMENTS_TRACEABILITY.md#f55).

- **Buttons** `Start registration [new-processing]`.
- **Destinations** `#/settings`.

## activity-version

Compare exact processing version and record review outcome. Source `journeys.js:260`. Expected operation and guards in [F56](REQUIREMENTS_TRACEABILITY.md#f56).

- **Destinations** `#/privacy`, `#/settings`.

## dpia

Review impact assessment, mitigations, source and decisions. Source `journeys.js:260`. Expected operation and guards in [F57](REQUIREMENTS_TRACEABILITY.md#f57).

- **Destinations** `#/privacy`, `#/activity`, `#/dpia`, `#/settings`.
- **Buttons** `Continue assessment [j-edit-dpia]`.
- **Sections and chart headings** `Processing & proportionality`, `Privacy risks`, `Identity misuse following exposure of biometric information`.

## dpia-wizard

Capture DPIA context, risk, mitigation and approvals. Source `journeys.js:260`. Expected operation and guards in [F58](REQUIREMENTS_TRACEABILITY.md#f58).

- **Destinations** `#/privacy`, `#/settings`.

## privacy-case

Inspect timeline, tasks, documents, deadlines and closure/escalation actions. Source `journeys.js:260`. Expected operation and guards in [F59](REQUIREMENTS_TRACEABILITY.md#f59).

- **Destinations** `#/privacy`, `#/activity`, `#/privacy-case`, `#/settings`.
- **Sections and chart headings** `Case context`, `Verify, collect and prepare the response`, `Case facts`, `Review not pending`.
- **Form bindings** `data-j-submit=case-update data-id=PRIV-REQ-01`.
- **Fields and filters** `identity (select)`, `identityRef (text)`, `scopeNote (textarea)`, `outcome (textarea)`, `evidenceRef (text)`, `status (hidden)`.
- **Buttons** `Save progress`, `Submit for review`.

## case-intake

Capture case type, scope, details, related activity and initial due action. Source `journeys.js:260`. Expected operation and guards in [F60](REQUIREMENTS_TRACEABILITY.md#f60).

- **Buttons** `Rights request [j-new-case]`, `Privacy incident [j-new-case]`.
- **Destinations** `#/settings`.

## work

Filter by owner/lane/type/search and select task, approval or action. Source `app.js:73`, `governance-interactions.js:170`. Expected operation and guards in [F61](REQUIREMENTS_TRACEABILITY.md#f61).

- **Buttons** `Create action [new-action]`, `Apply filters`.
- **Fields and filters** `Working identity (select)`, `owner (select)`, `kind (select)`, `q (search)`, `lane (hidden)`.
- **Destinations** `#/work`, `#/document`, `#/kri-return`, `#/activity`, `#/rcsa-review`, `#/settings`, `#/work-item`.
- **Form bindings** `data-gi-filter=work`.
- **Sections and chart headings** `Accountable work`, `No work matches this view`.
- **Table columns** `Work / next step`, `Accountable owner`, `Due`, `State`, `Next action`.

## work-item

Inspect owner, due date and exact source; record eligible changes and return. Source `governance-interactions.js:169`, `governance-interactions.js:170`. Expected operation and guards in [F62](REQUIREMENTS_TRACEABILITY.md#f62).

- **Sections and chart headings** `Check the source link`.
- **Destinations** `#/work`, `#/settings`.

## inbox

Switch mailbox, search/filter/sort, select rows and apply bulk state actions. Source `governance-interactions.js:170`, `inbox.js:283`, `inbox.js:284`. Expected operation and guards in [F63](REQUIREMENTS_TRACEABILITY.md#f63).

- **Destinations** `#/notification-preferences`, `#/notification`, `#/settings`.
- **Buttons** `Mention a colleague [n-new-mention]`, `All notifications4 [n-view]`, `Unread4 [n-view]`, `Needs action3 [n-view]`, `Mentions0 [n-view]`, `Snoozed0 [n-view]`, `Archived0 [n-view]`, `All categories [n-category]`, `Mentions [n-category]`, `Programs [n-category]`, `Data quality [n-category]`, `Document expiry [n-category]`, `Deadlines [n-category]`, `Approvals [n-category]`, `Escalations [n-category]`, `Mark read [n-bulk]`, `Archive [n-bulk]`, `Snooze [n-snooze]`, `Review submission [gi-inbox-source]`, `Mark read: Document ready for review: Cedar data handling policy.pdf [n-toggle-read]`, `Archive: Document ready for review: Cedar data handling policy.pdf [n-archive]`, `Review action [gi-inbox-source]`, `Mark read: Due soon: Review Atlas hosting assurance [n-toggle-read]`, `Archive: Due soon: Review Atlas hosting assurance [n-archive]`, `Mark read: Document ready for review: Atlas hosting assurance.pdf [n-toggle-read]`, `Archive: Document ready for review: Atlas hosting assurance.pdf [n-archive]`, `Open next step [gi-inbox-source]`, `Mark read: Your program is ready for a completeness review [n-toggle-read]`, `Archive: Your program is ready for a completeness review [n-archive]`, `All notifications5 [n-view]`, `Unread5 [n-view]`, `Needs action4 [n-view]` and 12 more in rendered evidence.
- **Fields and filters** `Preview inbox for (select)`, `Search mentions, sources or people (search)`, `Notification priority (select)`, `Notification source (select)`, `data-gi-inbox (select)`, `Select all 4 visible notifications (checkbox)`, `data-n-select (checkbox)`, `Select all 5 visible notifications (checkbox)`.
- **Sections and chart headings** `Categories`.

## notification

Read, acknowledge, archive/restore, snooze, reply/mention or create follow-up. Source `governance-interactions.js:170`, `inbox.js:283`, `inbox.js:284`. Expected operation and guards in [F64](REQUIREMENTS_TRACEABILITY.md#f64).

- **Destinations** `#/inbox`, `#/settings`.

## notification-preferences

Set category/channel, digest, quiet hours and defaults. Source `inbox.js:283`, `inbox.js:284`. Expected operation and guards in [F65](REQUIREMENTS_TRACEABILITY.md#f65).

- **Destinations** `#/inbox`, `#/settings`.
- **Form bindings** `data-n-form=preferences`.
- **Sections and chart headings** `In-app notifications`, `Delivery settings`.
- **Fields and filters** `inApp-mention (checkbox)`, `inApp-program (checkbox)`, `inApp-quality (checkbox)`, `inApp-document (checkbox)`, `inApp-deadline (checkbox)`, `inApp-approval (checkbox)`, `inApp-escalation (checkbox)`, `email (select)`, `digestAt (time)`, `quietStart (time)`, `quietEnd (time)`, `weekdaysOnly (checkbox)`.
- **Buttons** `Save preferences`.

## roles

Browse/compare roles and inspect capability matrix or start new role. Source `governance-interactions.js:170`, `governance.js:121`, `governance.js:123`. Expected operation and guards in [F66](REQUIREMENTS_TRACEABILITY.md#f66).

- **Buttons** `Create role [gv-new-role]`, `Duplicate [gv-clone-role]`.
- **Fields and filters** `Working identity (select)`.
- **Destinations** `#/roles`, `#/access-review`, `#/escalation-matrix`, `#/role-detail`, `#/settings`.
- **Sections and chart headings** `Workspace administrator`, `Branch risk contributor`, `Independent risk reviewer`, `Chief risk officer`, `Board observer`, `Internal audit`.

## role-detail

Edit eligible permissions/scope and submit role change. Source `governance-interactions.js:170`, `governance.js:121`, `governance.js:123`. Expected operation and guards in [F67](REQUIREMENTS_TRACEABILITY.md#f67).

- **Destinations** `#/roles`, `#/access-review`, `#/escalation-matrix`, `#/settings`.
- **Buttons** `Review changes [gv-save-role]`, `Discard changes [gv-discard-role]`.
- **Fields and filters** `Working identity (select)`, `data-gv-role (input)`, `data-gv-role (select)`, `data-gv-role (textarea)`, `data-gv-role (number)`, `data-gv-role (checkbox)`, `Programs & requirements — View (select)`, `Programs & requirements — Create / edit (select)`, `Programs & requirements — Submit (select)`, `Programs & requirements — Approve (select)`, `Programs & requirements — Export (select)`, `Programs & requirements — Manage (select)`, `KRIs & branch returns — View (select)`, `KRIs & branch returns — Create / edit (select)`, `KRIs & branch returns — Submit (select)`, `KRIs & branch returns — Approve (select)`, `KRIs & branch returns — Export (select)`, `KRIs & branch returns — Manage (select)`, `Risks, RCSA & losses — View (select)`, `Risks, RCSA & losses — Create / edit (select)`, `Risks, RCSA & losses — Submit (select)`, `Risks, RCSA & losses — Approve (select)`, `Risks, RCSA & losses — Export (select)`, `Risks, RCSA & losses — Manage (select)`, `Documents — View (select)`, `Documents — Create / edit (select)`, `Documents — Submit (select)`, `Documents — Approve (select)`, `Documents — Export (select)`, `Documents — Manage (select)`, `Vendors & privacy — View (select)`, `Vendors & privacy — Create / edit (select)` and 23 more in rendered evidence.
- **Sections and chart headings** `Permission matrix`, `Independent preparation and approval`, `Current assignments`.
- **Table columns** `Module`, `View`, `Create / edit`, `Submit`, `Approve`, `Export`, `Manage`, `Programs & requirements`, `KRIs & branch returns`, `Risks, RCSA & losses`, `Documents`, `Vendors & privacy`, `Reports & board packs`, `Access administration`, `Escalation policies`, `Person / role`, `Location`, `Validity`, `Access review`.

## access-review

Review people/assignments/direct rules; simulate effective access and perform eligible access actions. Source `governance-interactions.js:170`, `governance.js:121`, `governance.js:123`. Expected operation and guards in [F68](REQUIREMENTS_TRACEABILITY.md#f68).

- **Buttons** `Assign role [gv-assign-role]`, `Apply filters`, `Review [gv-review-assignment]`, `Revoke [gv-revoke-assignment]`, `Add direct rule [gv-direct-rule]`, `Export scoped access register [gv-export-access]`, `Explain decision`.
- **Fields and filters** `Working identity (select)`, `tab (hidden)`, `person (select)`, `state (select)`, `q (search)`, `userId (select)`, `permission (select)`, `scopeId (select)`, `on (date)`, `own (checkbox)`.
- **Destinations** `#/roles`, `#/escalation-matrix`, `#/access-review`, `#/settings`.
- **Form bindings** `data-gi-filter=access-review`, `data-gv-form=simulate-access`.
- **Sections and chart headings** `Assignments to review`, `Explain effective access`.
- **Table columns** `Person / role`, `Location`, `Validity`, `Access review`, `Actions`.
- **Disclosures** `Explain a specific person’s effective access`.

## role-change-review

Inspect proposed difference and make independent change decision. Source `governance-interactions.js:169`, `governance-interactions.js:170`. Expected operation and guards in [F69](REQUIREMENTS_TRACEABILITY.md#f69).

- **Destinations** `#/roles`, `#/settings`.

## escalation-matrix

Browse applicable policies, simulate timing/recipient and export trace. Source `governance.js:121`, `governance.js:123`. Expected operation and guards in [F70](REQUIREMENTS_TRACEABILITY.md#f70).

- **Buttons** `Create policy [gv-new-policy]`, `Simulate [gv-select-policy]`, `Run simulation`.
- **Destinations** `#/roles`, `#/access-review`, `#/escalation-matrix`, `#/escalation-policy`, `#/settings`.
- **Sections and chart headings** `Owner → independent review → executive attention`, `Configured response policies`, `Test a real response path`.
- **Table columns** `Policy / signal`, `Scope`, `Escalation levels`, `Clock / stop`, `Action`.
- **Form bindings** `data-gv-form=simulate-escalation`.
- **Fields and filters** `policyId (select)`, `severity (select)`, `scopeId (select)`, `ownerId (select)`, `at (datetime-local)`, `ackAfter (number)`, `resolvedAfter (number)`.

## escalation-policy

Edit trigger, timing basis, stop condition, owner and ordered levels. Source `governance-interactions.js:170`, `governance.js:121`, `governance.js:123`. Expected operation and guards in [F71](REQUIREMENTS_TRACEABILITY.md#f71).

- **Destinations** `#/escalation-matrix`, `#/roles`, `#/access-review`, `#/settings`.
- **Buttons** `Save policy [gv-save-policy]`, `Test draft routing [gi-focus-policy-test]`, `Add level [gv-add-level]`, `Remove escalation level 1 [gv-remove-level]`, `Remove escalation level 2 [gv-remove-level]`, `Remove escalation level 3 [gv-remove-level]`, `Discard changes [gv-discard-policy]`, `No response [gi-policy-scenario]`, `Missing owner [gi-policy-scenario]`, `Friday afternoon [gi-policy-scenario]`, `Acknowledged after 1h [gi-policy-scenario]`, `Resolved after 1h [gi-policy-scenario]`, `Run draft test`.
- **Fields and filters** `Working identity (select)`, `data-gv-policy (input)`, `data-gv-level (select)`, `data-gv-level (number)`, `data-gv-policy (textarea)`, `scopeId (select)`, `ownerId (select)`, `severity (select)`, `at (datetime-local)`, `ackAfter (number)`, `resolvedAfter (number)`.
- **Sections and chart headings** `Timed escalation levels`, `Before saving`, `Test this draft before saving`.
- **Form bindings** `data-gi-form=policy-test`.

## reports

Switch among 10 perspectives, inspect charts and source tables, apply filters, export, save or start pack. Source `app.js:73`. Expected operation and guards in [F72](REQUIREMENTS_TRACEABILITY.md#f72).

- **Buttons** `Save live view [ix-save-view]`, `Export source data [report-export]`, `Prepare board pack [ix-new-report]`, `Export briefing CSV [br-export-brief]`, `Print this view [print]`, `Assign follow-up [br-followup]`, `Review existing action [task-detail]`, `Review [task-detail]`, `Export loss cohort [lrp-export-cohort]`, `Apply view`, `Revert edits [sa215-revert-filters]`, `Reset loss view [sa215-reset-filters]`, `Export receipt activity [lrp-export-receipts]`, `Export accountability CSV [arp-export-assignments]`, `Clear response filters [sa215-reset-filters]`, `Export submission history [arp-export-history]`, `Clear all locations [cx-reset-scope]`.
- **Fields and filters** `Loss summary period (select)`, `KRI reporting period (select)`, `Loss grouping (select)`, `basis (select)`, `from (date)`, `to (date)`, `currency (select)`, `Loss concentration grouping (select)`, `program (select)`, `person (select)`, `reviewer (select)`, `state (select)`.
- **Destinations** `#/reports`, `#/insight-detail`, `#/risk`, `#/kri-return`, `#/settings`, `#/losses`, `#/kri-returns`, `#/controls`, `#/rcsa-review`, `#/evidence`, `#/vendors`, `#/privacy`, `#/vendor`, `#/indicators`, `#/risks`, `#/rcsa`, `#/loss`, `#/loss-insights`, `#/programs`, `#/my-workspace`, `#/my-access`.
- **Sections and chart headings** `The decisions behind the numbers`, `Priority management questions`, `Core banking service interruption`, `Unauthorized privileged access`, `Third-party data exposure`, `Cash shortages`, `All CCTV cameras working`, `KRI reporting confidence`, `Loss concentration`, `Current residual risk distribution`, `Loss occurrence and recovery`, `Cameras not working optimally`, `Hours without power this month`, `Where management attention is concentrated`, `Compare departments`, `Recorded net loss by location`, `Reporting boundary`, `What is driving recorded loss`, `Recorded loss over time`, `Current and prior windows`, `Losses in this scope`, `Recorded loss drivers`, `Period comparison`, `Loss reconciliation by driver`, `Exceptions need context and a response`, `Return coverage`, `Interpret the aggregate`, `KRI results and reporting coverage`, `Exceptions and missing responses`, `Comparable KRI history`, `Track assurance and delivery separately`, `Assurance by original target within this location` and 41 more in rendered evidence.
- **Disclosures** `View risk positions`, `View chart data`, `Cash & counter operations8 indicators · 0 unknown / unreported observations1 breaches`, `Premises & utilities5 indicators · 0 unknown / unreported observations1 breaches`, `Physical security13 indicators · 0 unknown / unreported observations2 breaches`, `Conduct & data protection4 indicators · 0 unknown / unreported observationsNo observed breach`, `Fire safety8 indicators · 0 unknown / unreported observationsNo observed breach`, `Customer service2 indicators · 0 unknown / unreported observationsNo observed breach`, `Environment & community7 indicators · 0 unknown / unreported observationsNo observed breach`, `People & safety4 indicators · 0 unknown / unreported observationsNo observed breach`, `Calculation definitions and source traceability`, `3 reviewed loss records in the selected cohort`, `1 cash-receipt entries in the selected window`, `0 approved recovery reversals in the selected window`, `Definitions and limitations`, `0 captured submission records`, `Population, attribution and interpretation`, `0 reviewed loss records in the selected cohort`, `2 accepted records excluded because the selected date basis is missing`.
- **Table columns** `Risk`, `Likelihood`, `Impact`, `Rating`, `Appetite`, `Occurrence interval`, `Gross`, `Recovered`, `Net`, `Actual events`, `Department`, `Risks / above appetite`, `Recorded net loss · NGN`, `Periodic KRI coverage`, `Overdue actions`, `Category`, `Value`, `Context`, `Driver`, `Risks above appetite`, `Events / near misses`, `Indicator`, `Observed result`, `Reporting coverage`, `Exceptions / interpretation`, `Cycle`, `Approved`, `Submitted`, `Not approved`, `Action`, `Owner`, `Due / state` and 35 more in rendered evidence.
- **Form bindings** `data-sa215-applied={"basis":"recognition","from":"2026-01-01","to":"2026-11-13","currency":"NGN"} data-sa215-valid=true`, `data-sa215-applied={"program":"","person":"","reviewer":"","state":""} data-sa215-valid=true`.

## report-builder

Review captured sections, add commentary/decisions, save or publish. Source `board-reports.js:194`, `insights.js:258`, `insights.js:260`. Expected operation and guards in [F73](REQUIREMENTS_TRACEABILITY.md#f73).

- **Sections and chart headings** `No report in preparation`.
- **Buttons** `Start board pack [ix-new-report]`.
- **Destinations** `#/settings`.

## report-pack

Inspect published pack and use authorized export, print or file-copy commands. Source `board-reports.js:194`, `insights.js:258`, `insights.js:260`. Expected operation and guards in [F74](REQUIREMENTS_TRACEABILITY.md#f74).

- **Sections and chart headings** `Report not found`.
- **Destinations** `#/reports`, `#/settings`.

## integrations

Inspect adapters and run permitted fixture checks/configure workflow. Source `app.js:73`. Expected operation and guards in [F75](REQUIREMENTS_TRACEABILITY.md#f75).

- **Destinations** `#/forms`, `#/settings`.
- **Buttons** `Run all checks [run-fixtures]`, `Run this check [pv211-run-check]`.
- **Sections and chart headings** `Identity protection`, `Cloud configuration`, `Document freshness`, `Check history`, `No checks run yet`.

## check-runs

Browse technical history and open source context. Source `forms.js:209`. Expected operation and guards in [F76](REQUIREMENTS_TRACEABILITY.md#f76).

- **Destinations** `#/forms`, `#/check-runs`, `#/external-assessments`, `#/form-response`, `#/settings`.
- **Sections and chart headings** `Execution ledger`, `No checks run yet`.

## data-health

Inspect integrity and coverage problems and export checks. Source `documents.js:465`, `documents.js:467`. Expected operation and guards in [F77](REQUIREMENTS_TRACEABILITY.md#f77).

- **Buttons** `Export checks [doc-export-health]`.
- **Sections and chart headings** `Integrity results`, `Shared contracts`.
- **Destinations** `#/settings`.

## setup

Choose guided workflow and complete or resume steps. Source `journeys.js:260`. Expected operation and guards in [F78](REQUIREMENTS_TRACEABILITY.md#f78).

- **Destinations** `#/risks`, `#/vendors`, `#/settings`.

## settings

Open display, demo reset, activity, people and administration shortcuts. Source `app.js:73`. Expected operation and guards in [F79](REQUIREMENTS_TRACEABILITY.md#f79).

- **Sections and chart headings** `Access, accountability and response`, `Demo controls`, `Supporting workspaces`, `Display preferences`, `Activity history`, `No new activity`.
- **Destinations** `#/roles`, `#/escalation-matrix`, `#/integrations`, `#/settings`, `#/controls`, `#/evidence`.
- **Buttons** `Toggle theme [theme]`, `Export workspace metadata [export-state]`, `Reset demonstration data [reset]`, `Adjust display [pd213-display]`.

## Conditional dialogs, file and export controls

- 121 openDialog call sites, plus literal dialog templates and shared shell. Search openDialog and helper arguments for titles, submit paths and continuation states.
- Source controls and effects index download calls, CSV helpers, print, file/preview operations and recipient package controls. Search by owning asset or see the relevant module. Authored and hosted recipient behavior remains a distinct open decision.

## Charts, metrics and output families

The [visuals and outputs index](evidence/VISUALS_AND_OUTPUTS.jsonl) locates individual metric calls, chart renderers, markup and export commands. Static entries can include a legacy layer. Live output depends on the effective renderer, scope and record state.

| Surface | Chart, metric or output behavior |
| --- | --- |
| Overview and insights | Scoped headline counts and confidence, residual/appetite and net loss, branch/location comparisons, KRI coverage, outstanding work and target outcomes. Chart equivalents disclose rows. Drill-down links open source lists and permit scoped exports where offered. |
| Executive reporting | Loss time series, residual risk heatmap, KRI comparative trend, action aging, assurance and coverage comparisons. Live and frozen presentations use different authoritative populations. |
| Other reporting perspectives | Location and driver comparisons, assurance status, dependency exposure, check quality, KRI cycles, loss operations and response accountability. Loss charts show concentration, age, recognition lag, recovery prospects, cash activity and date-basis series. Response charts compare completion/current position and accountability groupings. |
| Domain registers and detail | Risk, RCSA, controls, forms/checks, KRI, loss, evidence, vendors, privacy, work, access and escalation have local metrics, progress or status summaries. The exact labels, filters, containers and source indexes are above. |
| CSV and JSON | Program, KRI/mapping, losses/import template, response history/analytics, adapters and quality, insight/report, escalation simulation and demo workspace outputs use scoped source data or fixtures as applicable. |
| File and print | Exact document exports, supported previews, version comparison, report-to-Documents capture and native report print. External output is isolated request HTML, explicitly allowed reference downloads and response JSON. |

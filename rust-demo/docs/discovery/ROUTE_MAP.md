# Route map

**Observed** Individual HTML entries use the body data-start value when no fragment is present. Hash navigation uses #/route?key=value and URLSearchParams. The standalone and index start at My workspace. Dashboard starts at the organization overview. The unknown-route fallback is not-found, outside the 79 registered views. External recipients use generated HTML with its own runtime.

Query keys below are observed in requests and emitted links. The [source query index](evidence/SOURCE_QUERY_PARAMETERS.jsonl) includes conditional reads and writes. Invalid organization routes are normalized before rendering. Some prototype detail views choose a seed record when an ID is omitted. Protected or absent sources can show recovery, empty or denied states. Account lifecycle pages have no existing route.

| Hash route | Individual HTML entries | Registration/title source | Sampled query keys | Presentation adapter |
| --- | --- | --- | --- | --- |
| [my-workspace](INTERACTION_MAP.md#my-workspace) | `index.html`, `my-workspace.html` | `role-experience.js:233`, `role-experience.js:234` | `cycle`, `org`, `period` | `premium-workspaces` |
| [my-access](INTERACTION_MAP.md#my-access) | `my-access.html` | `role-experience.js:233`, `role-experience.js:234` | `permission`, `scope` | `premium-workspaces` |
| [home](INTERACTION_MAP.md#home) | `dashboard.html` | `app.js:73` | `cycle`, `org`, `period` | `premium-reporting` |
| [insight-detail](INTERACTION_MAP.md#insight-detail) | `insight-detail.html` | `board-reports.js:194`, `insights.js:258`, `insights.js:260` | `cycle`, `id`, `kind`, `org`, `period` | `premium-reporting` |
| [frameworks](INTERACTION_MAP.md#frameworks) | `framework-library.html` | `app.js:73` | — | `premium-programs` |
| [adopt](INTERACTION_MAP.md#adopt) | `framework-adoption.html` | `app.js:73` | — | `premium-programs` |
| [programs](INTERACTION_MAP.md#programs) | `programs.html` | `app.js:73` | `cycle`, `org`, `period` | `premium-programs` |
| [program](INTERACTION_MAP.md#program) | `program-workspace.html` | `app.js:73` | `cycle`, `id`, `org`, `period`, `responsibility`, `tab`, `target` | `premium-forms`, `premium-programs` |
| [requirement-review](INTERACTION_MAP.md#requirement-review) | `requirement-review.html` | `journeys.js:260` | `id`, `requirement`, `target` | `premium-forms` |
| [forms](INTERACTION_MAP.md#forms) | `forms.html` | `app.js:73` | `responsibility`, `tab` | `premium-programs` |
| [form-builder](INTERACTION_MAP.md#form-builder) | `form-builder.html` | `forms.js:209` | `form`, `id`, `inspect` | `premium-forms`, `premium-programs` |
| [form-response](INTERACTION_MAP.md#form-response) | `form-response.html` | `forms.js:209` | `form` | `premium-forms` |
| [assessment](INTERACTION_MAP.md#assessment) | `assessment-workspace.html` | `app.js:73` | `id`, `target` | `premium-forms` |
| [assessment-history](INTERACTION_MAP.md#assessment-history) | `assessment-history.html` | `assessment-tracking.js:160`, `assessment-tracking.js:161` | `id`, `target` | `premium-forms` |
| [assessment-review](INTERACTION_MAP.md#assessment-review) | `assessment-response-review.html` | `assessment-tracking.js:160`, `assessment-tracking.js:161` | — | `premium-forms` |
| [assessment-insights](INTERACTION_MAP.md#assessment-insights) | `assessment-insights.html` | `assessment-reporting.js:57`, `assessment-reporting.js:59` | `cycle`, `org`, `period` | `premium-reporting` |
| [external-assessments](INTERACTION_MAP.md#external-assessments) | `external-assessments.html` | `external-assessments.js:221`, `external-assessments.js:222` | — | `premium-forms` |
| [external-assessment-request](INTERACTION_MAP.md#external-assessment-request) | `external-assessment-request.html` | `external-assessments.js:221`, `external-assessments.js:222` | `id` | `premium-forms` |
| [vendors](INTERACTION_MAP.md#vendors) | `vendors.html` | `app.js:73` | `cycle`, `org`, `period`, `tab` | `premium-risk` |
| [vendor](INTERACTION_MAP.md#vendor) | `vendor-engagement.html` | `app.js:73` | `cycle`, `id`, `org`, `period` | `premium-forms` |
| [vendor-intake](INTERACTION_MAP.md#vendor-intake) | `vendor-intake.html` | `vendor-onboarding.js:214`, `vendor-onboarding.js:215` | — | `premium-forms` |
| [vendor-onboarding](INTERACTION_MAP.md#vendor-onboarding) | `vendor-onboarding.html` | `vendor-onboarding.js:214`, `vendor-onboarding.js:215` | — | `premium-forms` |
| [vendor-requests](INTERACTION_MAP.md#vendor-requests) | `vendor-requests.html` | `vendor-onboarding.js:214`, `vendor-onboarding.js:215` | — | `premium-forms` |
| [vendor-review](INTERACTION_MAP.md#vendor-review) | `vendor-review.html` | `workflow-completion.js:112`, `workflow-completion.js:114` | `id` | `premium-forms` |
| [risks](INTERACTION_MAP.md#risks) | `risks.html` | `app.js:73` | `cycle`, `org`, `period` | `premium-risk` |
| [risk](INTERACTION_MAP.md#risk) | `risk-workspace.html` | `journeys.js:260` | `cycle`, `id`, `org`, `period`, `tab` | `premium-risk` |
| [risk-edit](INTERACTION_MAP.md#risk-edit) | `risk-editor.html` | `workflow-completion.js:112`, `workflow-completion.js:114` | `id` | `premium-risk` |
| [rcsa](INTERACTION_MAP.md#rcsa) | `rcsa.html` | `app.js:73` | `cycle`, `org`, `period` | `premium-risk` |
| [rcsa-review](INTERACTION_MAP.md#rcsa-review) | `rcsa-review.html` | `app.js:73` | `cycle`, `id`, `mode`, `org`, `period`, `risk` | `premium-risk` |
| [controls](INTERACTION_MAP.md#controls) | `controls.html` | `app.js:73` | `cycle`, `org`, `period` | `premium-risk` |
| [control](INTERACTION_MAP.md#control) | `control-workspace.html` | `journeys.js:260`, `workflow-completion.js:112` | `id` | `premium-risk` |
| [control-editor](INTERACTION_MAP.md#control-editor) | `control-editor.html` | `workflow-completion.js:112`, `workflow-completion.js:114` | `id` | `premium-risk` |
| [control-test](INTERACTION_MAP.md#control-test) | `control-test.html` | `workflow-completion.js:112`, `workflow-completion.js:114` | — | `premium-forms`, `premium-risk` |
| [indicators](INTERACTION_MAP.md#indicators) | `key-indicators.html` | `app.js:73` | `cycle`, `org`, `period` | `premium-risk` |
| [indicator](INTERACTION_MAP.md#indicator) | `indicator-workspace.html` | `branch-kri.js:328`, `branch-kri.js:330` | `id` | `premium-risk` |
| [kri-library](INTERACTION_MAP.md#kri-library) | `kri-question-library.html` | `branch-kri.js:328`, `branch-kri.js:330` | — | `premium-risk` |
| [kri-returns](INTERACTION_MAP.md#kri-returns) | `branch-kri-returns.html` | `branch-kri.js:328`, `insights.js:258`, `insights.js:260` | `cycle`, `org`, `period` | `premium-risk` |
| [kri-return](INTERACTION_MAP.md#kri-return) | `branch-kri-return.html` | `branch-kri.js:328`, `insights.js:258`, `insights.js:260` | `cycle`, `filter`, `focus`, `id`, `org`, `period` | `premium-forms` |
| [kri-cycle](INTERACTION_MAP.md#kri-cycle) | `kri-cycle-setup.html` | `branch-kri.js:328`, `insights.js:258`, `insights.js:260` | — | `premium-forms` |
| [losses](INTERACTION_MAP.md#losses) | `losses.html` | `app.js:73` | `basis`, `currency`, `cycle`, `from`, `group`, `org`, `period`, `to` | `premium-risk` |
| [loss](INTERACTION_MAP.md#loss) | `loss-workspace.html` | `journeys.js:260` | `basis`, `currency`, `cycle`, `from`, `group`, `id`, `org`, `period`, `to` | `premium-forms` |
| [loss-intake](INTERACTION_MAP.md#loss-intake) | `loss-intake.html` | — | — | `premium-forms` |
| [loss-import](INTERACTION_MAP.md#loss-import) | `loss-import.html` | — | — | `premium-forms` |
| [loss-insights](INTERACTION_MAP.md#loss-insights) | `loss-insights.html` | `loss-reporting.js:95`, `loss-reporting.js:97` | `basis`, `cohort`, `currency`, `cycle`, `focus`, `from`, `group`, `inspect`, `org`, `period`, `to` | `premium-reporting` |
| [documents](INTERACTION_MAP.md#documents) | `documents.html` | `documents.js:465`, `documents.js:467` | `archive`, `docLife`, `docOwner`, `org`, `queue`, `view` | `premium-utilities` |
| [document](INTERACTION_MAP.md#document) | `document-workspace.html` | `documents.js:465`, `documents.js:467` | `id`, `org`, `returnTo`, `review`, `tab`, `version` | `premium-forms` |
| [document-upload](INTERACTION_MAP.md#document-upload) | `document-upload.html` | `documents.js:465`, `documents.js:467` | — | `premium-forms` |
| [evidence](INTERACTION_MAP.md#evidence) | `evidence.html` | `app.js:73` | `cycle`, `org`, `period` | `premium-utilities` |
| [evidence-review](INTERACTION_MAP.md#evidence-review) | `evidence-review.html` | `journeys.js:260` | `id` | `premium-forms` |
| [approvals](INTERACTION_MAP.md#approvals) | `approval-inbox.html` | `documents.js:465`, `documents.js:467` | `tab` | `premium-utilities` |
| [approval-request](INTERACTION_MAP.md#approval-request) | `approval-request.html` | `documents.js:465`, `documents.js:467`, `governance-interactions.js:170` | — | `premium-forms` |
| [approval](INTERACTION_MAP.md#approval) | `approval-review.html` | `documents.js:465`, `documents.js:467`, `governance-interactions.js:170` | — | `premium-forms` |
| [privacy](INTERACTION_MAP.md#privacy) | `privacy.html` | `app.js:73` | `cycle`, `org`, `period`, `state`, `tab` | `premium-privacy` |
| [activity](INTERACTION_MAP.md#activity) | `processing-activity.html` | `journeys.js:260` | `id`, `tab` | `premium-privacy` |
| [activity-wizard](INTERACTION_MAP.md#activity-wizard) | `processing-registration.html` | `journeys.js:260` | — | `premium-privacy` |
| [activity-version](INTERACTION_MAP.md#activity-version) | `processing-version.html` | `journeys.js:260` | — | `premium-privacy` |
| [dpia](INTERACTION_MAP.md#dpia) | `privacy-impact-assessment.html` | `journeys.js:260` | `id`, `tab` | `premium-privacy` |
| [dpia-wizard](INTERACTION_MAP.md#dpia-wizard) | `privacy-impact-wizard.html` | `journeys.js:260` | — | `premium-privacy` |
| [privacy-case](INTERACTION_MAP.md#privacy-case) | `privacy-case.html` | `journeys.js:260` | `id`, `tab` | `premium-privacy` |
| [case-intake](INTERACTION_MAP.md#case-intake) | `privacy-case-intake.html` | `journeys.js:260` | — | `premium-privacy` |
| [work](INTERACTION_MAP.md#work) | `work-approvals.html` | `app.js:73`, `governance-interactions.js:170` | `lane`, `owner`, `tab` | `premium-workspaces` |
| [work-item](INTERACTION_MAP.md#work-item) | `work-item.html` | `governance-interactions.js:169`, `governance-interactions.js:170` | `id`, `wlane`, `wowner` | `premium-workspaces` |
| [inbox](INTERACTION_MAP.md#inbox) | `inbox.html` | `governance-interactions.js:170`, `inbox.js:283`, `inbox.js:284` | `tab` | `premium-workspaces` |
| [notification](INTERACTION_MAP.md#notification) | `notification-detail.html` | `governance-interactions.js:170`, `inbox.js:283`, `inbox.js:284` | `id` | `premium-workspaces` |
| [notification-preferences](INTERACTION_MAP.md#notification-preferences) | `notification-preferences.html` | `inbox.js:283`, `inbox.js:284` | — | `premium-workspaces` |
| [roles](INTERACTION_MAP.md#roles) | `roles-permissions.html` | `governance-interactions.js:170`, `governance.js:121`, `governance.js:123` | — | `premium-workspaces` |
| [role-detail](INTERACTION_MAP.md#role-detail) | `role-detail.html` | `governance-interactions.js:170`, `governance.js:121`, `governance.js:123` | `id` | `premium-workspaces` |
| [access-review](INTERACTION_MAP.md#access-review) | `access-review.html` | `governance-interactions.js:170`, `governance.js:121`, `governance.js:123` | `state`, `tab` | `premium-workspaces` |
| [role-change-review](INTERACTION_MAP.md#role-change-review) | `role-change-review.html` | `governance-interactions.js:169`, `governance-interactions.js:170` | — | `premium-workspaces`, `premium-forms` |
| [escalation-matrix](INTERACTION_MAP.md#escalation-matrix) | `escalation-matrix.html` | `governance.js:121`, `governance.js:123` | — | `premium-workspaces` |
| [escalation-policy](INTERACTION_MAP.md#escalation-policy) | `escalation-policy.html` | `governance-interactions.js:170`, `governance.js:121`, `governance.js:123` | `id` | `premium-workspaces` |
| [reports](INTERACTION_MAP.md#reports) | `reports.html` | `app.js:73` | `basis`, `currency`, `cycle`, `from`, `group`, `org`, `period`, `to`, `view` | `premium-reporting` |
| [report-builder](INTERACTION_MAP.md#report-builder) | `report-builder.html` | `board-reports.js:194`, `insights.js:258`, `insights.js:260` | — | `premium-reporting` |
| [report-pack](INTERACTION_MAP.md#report-pack) | `report-pack.html` | `board-reports.js:194`, `insights.js:258`, `insights.js:260` | — | `premium-reporting` |
| [integrations](INTERACTION_MAP.md#integrations) | `integrations.html` | `app.js:73` | — | `premium-privacy` |
| [check-runs](INTERACTION_MAP.md#check-runs) | `check-runs.html` | `forms.js:209` | — | `premium-programs` |
| [data-health](INTERACTION_MAP.md#data-health) | `data-checks.html` | `documents.js:465`, `documents.js:467` | — | `premium-privacy` |
| [setup](INTERACTION_MAP.md#setup) | `guided-setup.html` | `journeys.js:260` | — | `premium-forms`, `premium-programs` |
| [settings](INTERACTION_MAP.md#settings) | `settings.html` | `app.js:73` | `tab` | `premium-utilities` |

- Reports has ten perspectives. Documents preserves exact version and return filters. Work detail preserves owner, lane, type and search while current scope remains authoritative.
- Wizard routes can depend on a draft created by their originating action. Prototype fallbacks are not approved API resource lookup semantics.

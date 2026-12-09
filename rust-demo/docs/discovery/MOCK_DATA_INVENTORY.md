# Mock data inventory

**Observed** The synthetic operating scenario is 13 November 2026 and schema 3. The release date and wall-clock external expiry are distinct. The runtime loads assets/seed.js. Seed JSON is its companion. Forms uses inline form seeds with a companion assets/form-seeds.json. The KRI and loss mapping JSON under docs describe workbook mappings. Raw workbooks are absent.

| Seed property | Shape and field coverage |
| --- | --- |
| `schemaVersion` | int `3` |
| `asOf` | str `2026-11-13` |
| `organization` | str `Meridian Bank` |
| `requirements` | 8 list entries with fields `code`, `group`, `id`, `questions`, `source`, `title`, `version` |
| `questions` | 15 list entries with fields `connector`, `evidence`, `freshDays`, `id`, `title`, `type` |
| `frameworks` | 3 list entries with fields `color`, `description`, `id`, `name`, `reqs`, `short`, `type`, `version` |
| `units` | 6 list entries |
| `people` | 5 list entries |
| `programs` | 2 list entries with fields `activity`, `assignments`, `cadence`, `created`, `due`, `evaluations`, `excluded`, `frameworkId`, `frameworkVersion`, `id`, `name`, `overrides`, `owner`, `reqs`, `respondents`, `reviewer`, `rules`, `scopeType`, `targets` |
| `vendors` | 4 list entries with fields `contact`, `country`, `id`, `name` |
| `engagements` | 5 list entries with fields `criticality`, `data`, `id`, `owner`, `renewal`, `service`, `status`, `unit`, `vendorId` |
| `controls` | 5 list entries with fields `effectiveness`, `id`, `owner`, `reqs`, `risks`, `title`, `unit` |
| `risks` | 6 list entries with fields `appetite`, `category`, `cause`, `control`, `event`, `id`, `impact`, `inherent`, `owner`, `residual`, `status`, `title`, `unit` |
| `losses` | 5 list entries with fields `date`, `gross`, `id`, `owner`, `recoveries`, `risk`, `status`, `title`, `type`, `unit` |
| `indicators` | 5 list entries with fields `direction`, `freshDays`, `history`, `id`, `observed`, `risk`, `threshold`, `title`, `type`, `unit`, `value`, `warning` |
| `cycles` | 3 list entries with fields `due`, `id`, `name`, `owner`, `reviewer`, `reviews`, `risks`, `unit` |
| `evidence` | 6 list entries with fields `expires`, `id`, `name`, `observed`, `owner`, `program`, `question`, `size`, `status`, `target` |
| `tasks` | 3 list entries with fields `due`, `id`, `kind`, `owner`, `ref`, `route`, `status`, `title` |
| `processing` | 2 list entries with fields `data`, `dpia`, `id`, `name`, `owner`, `purpose`, `retention`, `unit`, `vendor` |
| `assessments` | 0 map entries |
| `activity` | 0 list entries |
| `fixtureRuns` | 0 list entries |
| `draft` | NoneType `None` |
| `theme` | str `light` |

## Inline and derived fixtures

| Source | Fixture or derivation |
| --- | --- |
| experience.js and records.js | ORG has 19 location nodes. REC_PEOPLE maps the five seed names to demo identity IDs. Typed subjects link across domain collections. |
| forms.js | faSeeds builds starter instruments, grids and seeded revisions. faFixture returns scenario-specific observations for simulated checks. Check and form types are defined in the same source. |
| insights.js, kri-schema.js, branch-kri.js | Seed cycles, branch owners, threshold catalogs and source-keyed branch samples and accepted history. Branch KRI mappings retain workbook semantics. |
| loss-schema.js, loss-register.js | Worksheet schema, sample CSV rows, currency/reference vocabulary, legacy ledger migration and import defaults. |
| journeys.js, flow-polish.js, privacy-interactions.js | Processing records, DPIA fixtures, privacy cases, state/version migration and workflow defaults. |
| documents.js, document-store.js, documents-unified.js | Seed document metadata, exact versions, sample readable content/bytes, evidence context and approval examples. User uploads have a separate byte path. |
| governance.js, governance-interactions.js | Roles, assignments and direct restrictions, escalation conditions/levels, simulator record, access/change workflows. |
| inbox.js | Seeded recipient notifications and discussions, plus source-derived tasks/deadlines, evidence, approvals and escalation events. |
| assessment-tracking.js, assessment-reporting.js | Named fixture assignments, historical or migrated submitted responses and derived response metrics. |
| vendor-onboarding.js, workflow-completion.js | Vendor diligence requirements, draft and lifecycle state, periodic review, control test and RCSA defaults. |
| board-reports.js, loss-reporting.js, scoped-analytics.js | Reporting baselines, configurations, filters, report snapshot construction and cross-source derivations. |
| external-assessments.js | Request schema/defaults and isolated standalone runtime. Canonical assessment and document stores own imported data. |
| role-experience.js, premium-foundation.js | Personal responsibility lenses, role-aware catalogs and display defaults. |
| copilot.js | Deterministic prompts, explanations and proposal templates derived from authorized source facts. |

The [literal catalog](evidence/SOURCE_LITERAL_CATALOGS.jsonl) locates source array/object constants for configuration, references and fixtures. The [state and effect index](evidence/SOURCE_STATE_AND_EFFECTS.jsonl) locates initializers and simulated operations. Treat workbook mappings and illustrative baselines as reference inputs. Confirm licensed content, customer/supplier data use, taxonomy and migration before production import. [O04](OPEN_QUESTIONS.md#o04) [O08](OPEN_QUESTIONS.md#o08) [O14](OPEN_QUESTIONS.md#o14)

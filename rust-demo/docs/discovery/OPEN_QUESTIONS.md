# Open questions

These decisions are unresolved. Source defaults describe the prototype. The decisions below govern later requirements, service contracts and acceptance. Authentication and organization boundaries are immediate architecture blockers. Domain decisions block the affected vertical slice.

| Priority | Decisions |
| --- | --- |
| Before architecture and authentication | O01, O02, O03, O06 and O16 |
| Before domain contracts | O04, O05, O07, O08, O09, O10, O11, O12 and O13 |
| Before production scope and release | O14, O15 and O17 |

## O01

**Account lifecycle.** Who provisions internal users, when are invitation, activation and email verification needed, and is public registration appropriate? Confirm identity provider or password account model, MFA, revocation/session expiry, recovery and account ownership. Source only has a demo actor selector. Project security rules already apply to any chosen mechanism.

## O02

**Organization and tenancy.** Is this one bank or multi-tenant? Define organization boundary, hierarchy creation and moves, cross-branch duties and reporting population rules. Confirm handling for missing, moved, invalid and historical scopes.

## O03

**Access administration.** Confirm production role/capability catalog, initial administrator, assignment approvers, separation of duties, shared document readers and rules for historical memberships. Confirm whether role/lens choices or actor preview remain administrator-only demo tools.

## O04

**Frameworks and adoption.** Confirm licensed source material, edition and amendment workflow, admissible overrides and exclusion approvals, how applicability and cadence are governed, and which fixtures become development seeds.

## O05

**Assessments and smart instruments.** Confirm eligible respondent/coordinator/reviewer types, reassignment, assignment triggers and cycles, parallel respondents, review deadlines, acceptable outcomes and required evidence policy. Confirm retention and handling of established instrument vintages.

## O06

**External exchange.** Decide whether to support offline package, hosted portal or both. Define recipient proof, invitation delivery, expiry/revocation, permitted download, real expiry clock, legal/privacy terms, identity replay controls and unsubmitted draft policy. Local checksum comparisons establish integrity only.

## O07

**Vendor readiness and file approvals.** Confirm criticality and document requirements, exception/waiver authority, reuse of past decisions, owner and risk-review responsibilities, periodic review/cadence, suspension/exit and escalation.

## O08

**Operational risk models.** Confirm risk taxonomy, score scales/appetite, control testing frequency and closure criteria, KRI workbook version and thresholds, accepted reporting locations, loss classifications/currencies, materiality and duplicate decisions, receipt/reversal verification and source-of-record. Prototype keeps reporting, recognition, occurrence and receipt dates separate.

## O09

**Document byte custody and lifecycle.** Confirm storage location, privacy/access classes, upload/preview limits, malware scan or quarantine, audit and retention, legal hold/purge, exact content export and access after archival. Confirm DOCX/XLSX fidelity targets and external file rules.

## O10

**Reporting.** Confirm official metric definitions and cohorts, currency aggregation and any FX policy, source of reporting period cutoffs, authorized exports and board-pack approvers. Define board publication/retention, immutability and access as scope changes.

## O11

**Connectors and monitoring.** Which systems will supply data, through what approved credentials, and at which schedules? Confirm freshness, coverage, failure/unknown treatment, retries, validation thresholds and who can run manual checks. Fixture fail/unavailable states do not imply a live connector.

## O12

**Privacy workflows.** Confirm privacy jurisdiction, policy-defined lawful basis, review roles, case categories, deadlines/clock, escalation, evidence and sensitive retention. The reference shows illustrative labels and clock logic.

## O13

**Work, notifications and escalation.** Define task ownership/reassignment, event dedupe, channels, mandatory notifications, delivery reliability, snooze, digest/timezone, business calendar, holidays, fallback recipients and retention. Confirm cross-module event transaction boundaries.

## O14

**Demo and workspace utilities.** Decide lifecycle for demo reset, fixture runs, actor preview, workspace export and old local state. Decide which preference state stays browser-local or follows account. Confirm the initial development seed data and rules for any real import.

## O15

**Copilot.** Decide whether to ship deterministic explanations and manually confirmed work proposals, or approve a live model. If approved, define authorized context, permitted use, provider, residency, retention, citations, safety limits and acceptance.

## O16

**Framework/runtime and deployment.** Verify Loco.rs with actual MySQL 8.x and SeaORM migrations. If incompatible, apply the approved Axum fallback. Confirm deployment topology, secrets, durable files, backup/recovery and MySQL isolation in the next phases.

## O17

**Browser and acceptance.** Confirm supported browsers, accessibility target and test accounts/fixtures. Establish native history/focus/drawer, file previews/downloads, report print, isolation and responsive visual baselines before touching the frontend.

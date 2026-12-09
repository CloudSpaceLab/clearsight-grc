# Where every screen's data comes from

Measured on 2026-12-08 against the running application. Verified by changing
values **directly in MySQL with SQL** and reloading — no frontend file touched —
then confirming the change appeared on screen.

## Summary

Nothing the application renders is immutable now. Everything is read from MySQL
on boot and can be changed in MySQL. What differs between categories is only
**where a record's first value came from**, not whether it is live.

| Category | Where the first value comes from | In MySQL? | Editable in MySQL? |
| --- | --- | --- | --- |
| A. Core business records | Backend seeder, from `frontend/assets/seed.json` | Yes | Yes |
| B. Derived workflow records | Client JS fixtures, generated once at first boot, then written to MySQL | Yes, after first boot | Yes |
| C. Organization and locations | Backend seeder, into the `organizations` and `locations` **tables** | Yes | Yes |
| D. Interface vocabulary | Code | No | N/A — this is UI, not data |

## A. Core business records — 24 document keys

Seeded by `backend/src/demo_seed.rs` from `seed.json` into `workspace_states`.

`requirements` · `questions` · `frameworks` · `units` · `people` · `programs` ·
`vendors` · `engagements` · `controls` · `risks` · `losses` · `indicators` ·
`cycles` · `evidence` · `tasks` · `processing` · `assessments` · `activity` ·
`organization` · `asOf` · `theme` · `draft` · `fixtureRuns` · `schemaVersion`

**Proof.** `UPDATE workspace_states SET document = JSON_SET(document,
'$.risks[0].title', 'PROOF: this title lives in MySQL')` — on reload the risk
register showed `PROOF: this title lives in MySQL`.

## B. Derived workflow records — 23 document keys

The inbox, work queue, documents, KRI returns, forms, privacy cases and the rest
are **generated at first boot** by the preserved client modules from fixtures in
their own source (`inbox.js`, `kri-schema.js`, `forms.js`, `loss-schema.js`,
`journeys.js`, `privacy-interactions.js`, …), then persisted to MySQL with every
other record.

`accessControl` · `assessmentTracking` · `branchKri` · `documentWorkspace` ·
`dpias` · `formStudio` · `governance` · `insightCycle` · `insightView` ·
`journeyDrafts` · `lossPeriod` · `lossRegister` · `notificationsV28` ·
`orgSchema` · `privacyCases` · `privacyVersion` · `reportPacks` ·
`roleExperience` · `savedInsightViews` · `scope` · `scopeInvalid` ·
`vendorOnboarding` · `workflowCompletion`

The document grows from 19 KB (seed) to ~200 KB on first boot and then stays
constant: six consecutive fresh sign-ins left the version and byte size
unchanged, so generation converges and is not re-run.

**These are live MySQL records** — archiving a notification writes
`notificationsV28.events[].receipts.USR-01.archivedAt` to MySQL, and a different
browser reads it back. What has not moved to the backend is the *generation
logic* that produces their first values.

### Known limitation

Some generated records froze a location name into their display text when they
were created — a KRI task reads `All CCTV cameras working · Ikeja`. Renaming
that location in `locations` afterwards does not retro-update the stored string,
because it is text, not a reference. The identifier beside it (`…::B-IK`) is a
real reference and does follow. Normalizing these records removes the duplication.

## C. Organization and locations — relational tables

Previously rendered from JavaScript literals and never stored. **Fixed in this
session.**

| Was | Now |
| --- | --- |
| `<strong>Meridian Bank</strong>` written into the shell markup in `app.js:71` and `role-experience.js:192` | `organizations.name`, applied to the sidebar name and its logo initial after each render |
| `const ORG = [19 nodes]` in `experience.js:6`, driving the Branch / Department / Unit selectors, every location label and every scope check | 19 rows in the `locations` table with real `parent_id` foreign keys, served by `GET /api/v1/me/live-workspace` and used to refill `ORG` before the first render |

Records reference locations by business code (`B-HO`, `D-HO-TECH`, …), so
`locations.code` carries that identifier and the API returns it as `id`. Every
existing reference keeps working.

**Proof.** `UPDATE organizations SET name = 'Kano Commercial Bank'` and
`UPDATE locations SET name = 'Lagos Island' WHERE code = 'B-IK'` — on reload the
sidebar read `Kano Commercial Bank` with a `K` initial, and all three scope
selectors plus the role assignment read `Lagos Island`.

## D. Interface vocabulary — stays in code

Route titles, column headings, status words (`Satisfied`, `Above appetite`),
icon paths, severity labels, empty-state copy and help text are presentation,
not records. They belong in the source and are not candidates for the database.

## What would change next

Category B is the remaining work, and it is the same work as the normalization
in [Workspace state](WORKSPACE_STATE.md): move each module's records into its own
tables with its own endpoints and server-enforced rules. That replaces the
client-side generation with a backend seeder per module and removes the frozen
display strings noted above.

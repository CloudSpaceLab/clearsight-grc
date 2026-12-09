# Workspace state: how the application reads and writes MySQL

**Status** Implemented and verified on 2026-12-08. Approved by the product owner
in session as "server state document now, normalize after".

## The problem this solves

The preserved frontend is a single-page application in which **every one of the
83 views renders from one global state object**, `S`. The original build seeded
`S` from `frontend/assets/seed.json` and persisted edits to `localStorage`
(`frontend/assets/app.js:8` and `:45`). About 2.5 MB of vanilla JavaScript reads
and writes that object directly; no screen calls an API.

Two routes to MySQL were available:

1. **Server state document.** Move the *source* of `S` from the browser to an
   authenticated endpoint backed by MySQL, leaving the render code untouched.
2. **Normalized entities.** Build the 130 designed tables and 235 REST
   operations, converting the 26 modules one at a time.

Option 1 was chosen and implemented. Option 2 remains the target architecture.

## Why

Option 1 makes **all** 83 views server-backed and durable immediately, without
editing a single line of render code, so the preserved interface cannot regress.
Option 2 is architecturally correct but converts one module at a time; until it
finished, most of the application would still be showing browser-held demo data,
which is the exact problem being fixed.

**The cost, stated plainly:** business rules stay in client JavaScript. The
server stores and returns the document without interpreting it. A determined
client can therefore write a document that breaks the application's own domain
rules. This is acceptable for a development and demonstration deployment with
trusted, authenticated operators, and is **not** acceptable for production
multi-tenant use. Normalizing the modules is what removes it.

## Contract

| | |
| --- | --- |
| `GET /api/v1/workspace/state` | Returns `{version, state}` for the session's organization. `version: 0` with `state: null` means no document exists yet. |
| `PUT /api/v1/workspace/state` | Takes `{version, state}`. Compare-and-set on the version last read; returns the new version, or `409 state_conflict`. |

Both are documented in `backend/openapi.foundation.yaml` and served at
`/api/v1/openapi.yaml`.

### Controls on the endpoint

- **Scope is server-derived.** The organization comes from the session row, never
  from the request body, query or header. One tenant cannot name another.
- **CSRF.** The write requires the session's own `X-CSRF-Token` and a
  same-origin `Origin`. A proof belonging to another session is rejected.
- **Optimistic concurrency.** The update matches on `state_version`; a losing
  writer changes no rows and receives `409` instead of overwriting.
- **Size.** 4 MiB, enforced by `DefaultBodyLimit` before the body is buffered and
  again after decoding.
- **Shape.** The document must be a JSON object. The column is MySQL `JSON` with
  `CHECK (JSON_TYPE(document) = 'OBJECT')`.
- **Opaque to the server.** The document is never interpreted, never used for an
  authorization decision and never rendered as markup by the backend.

### Storage

`workspace_states` — one row per organization, created by migration
`m20261208_000003_create_workspace_state` (`backend/src/workspace_state.sql`).
`org_id` is the primary key and a foreign key to `organizations`; `updated_by`
references `accounts`.

The MySQL driver cannot decode a `JSON` column into a Rust string, so reads
select `CAST(document AS CHAR)`.

## How the browser is wired to it

`frontend/assets/live-bootstrap.js` replaces the original
`frontend/assets/bootstrap.js` as the last script on each page. It:

1. clears the legacy `clearsight-v2.*` `localStorage` keys so stale browser
   records can never shadow the server's document;
2. reads the session, then `GET /api/v1/workspace/state`;
3. refills `CS_SEED` **in place** and assigns `S`, then runs the original init
   chain and `render()` unchanged.

Step 3 refills rather than reassigns because modules capture
`CS_SEED.requirements`, `.questions`, `.frameworks` and `.people` by reference at
load time (`app.js:10`, `journeys.js:5`, `records.js:6`). Refilling the same
arrays keeps those references valid, so the reference catalogue is server-sourced
too — not only the records.

### Sign out

The preserved application has no sign-out control, because it had no session.
`live-bootstrap.js` mounts one into the sidebar footer (`.side-foot`), beside
"My access" and "Settings", using the same `nav-link` class as those entries. It
therefore inherits their icon, label, hover state and responsive rules: the label
collapses to an icon on tablet, and on mobile it appears in the slide-out menu,
where the top bar hides the profile entirely. Mounting after each render means no
preserved file changes.

A first attempt placed it in the top bar with `btn quiet small`, whose border and
background are transparent. It rendered as bare text at the far right edge and
was not findable. The sidebar footer is where this interface keeps account
actions, so that is where it belongs.

`save()` is replaced with a writer that sends on the **leading edge**: the first
change after a quiet period is written immediately, and further changes while
that request is in flight coalesce into one trailing write.

An earlier version debounced every write by 350 ms, with a `pagehide` hook as the
safety net. Both were wrong:

- A change made and then followed by leaving the page inside 350 ms was lost,
  because the timer never fired. 350 ms is well within human reach — click, then
  close the tab.
- The safety net could never have run. It used `fetch(..., {keepalive: true})`,
  which the Fetch standard caps at **64 KiB**, against a **214 KB** document. The
  request failed every time, silently.

Writing on the leading edge means the request is already on the wire before the
page can be left. The unload hook remains as a backstop and now uses `keepalive`
only when the body is actually small enough for it.

**Residual limitation.** A full page navigation within roughly 20 ms of a change
still aborts the request in flight, and that one change is lost. In-app
navigation does not, because the application uses hash routing and never reloads
the page. Verified as persisting: in-app navigation, refresh, tab close, typing a
new URL, and sign-out. Sending a diff instead of the whole document, or
compressing it under the keepalive limit, would close the remaining gap; both are
part of normalizing the modules.

The footer reports the save state — "Saving to the server…", "All changes saved
to the server · revision N" — replacing the original build's "Changes saved in
this browser", which this work made untrue.

**If the server cannot be reached the application does not start.** It shows an
error panel built from the application's own `panel`/`empty` styles and never
silently falls back to the bundled seed, so no screen can quietly show demo data.

`frontend/assets/seed.js` is still served because `app.js` needs `CS_SEED` to
exist at parse time, but every value in it is replaced before the first render.

## Routing and deep links

The preserved application uses **hash routing** (`#/inbox`), set in `app.js:49-50`
and used by all 81 in-app links. It was the only option for a build that had to
run from `file://` with no server, and it is unchanged: `app.js` is byte-identical
to the original.

Adding the sign-in gate introduced one problem the original could not have. A
request for `/#/inbox` without a session redirects to `/login`; the browser
carries the fragment across, giving `/login#/inbox`, but signing in then sent the
person to `/` and the intended route was silently dropped.

`workspace-live.mjs` now returns them to that route after sign-in, and
`live-bootstrap.js` carries the current route into `/login` when a session
expires. Only a plain in-app route is honoured — `#/name` with an optional query
— so a crafted link cannot turn sign-in into an open redirect. Verified:
`#//evil.example/path`, `#/javascript:alert(1)`, `#/../../etc/passwd` and
`#/https://evil.example` all fall back to the workspace home.

Moving to History API routing (`/inbox` with no `#`) would mean rewriting the
router and all 81 links in preserved files, for cosmetic URLs. It is not
proposed.

## Identity

The records reference people by **display name**, not by identifier, so
`organizations.name` and `accounts.display_name` are seeded *from* the workspace
document (`backend/src/demo_seed.rs`). Both therefore agree: the signed-in
account is "Amina Bello" of "Meridian Bank", which is who the records point at.
Seeding the other way round — naming the account independently — orphans every
record that refers to `people[0]` and the inbox refuses to build.

## What this does not do

- Business rules are not enforced server-side. See the cost above.
- The document is replaced whole on each write, so two people editing the same
  workspace at once will see a conflict-and-reload rather than a merge. Acceptable
  for the current single-operator development workspace; normalizing to
  per-entity writes removes it.
- The application's own "working identity" selector still switches the acting
  person in the browser. It is a demonstration role lens, not an authorization
  boundary, and the server does not honour it.

## Next step

Normalize module by module against `docs/architecture/DATABASE_DESIGN_AND_MIGRATIONS.md`
and `docs/api/openapi.yaml`. Each converted module moves its slice out of the
document and into its own tables and endpoints, with its rules enforced in the
service layer. The document shrinks as modules land; it is removed when the last
one does.

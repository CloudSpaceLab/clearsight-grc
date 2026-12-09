# Authentication, sessions and authorization

Phase 4 proposes opaque, revocable MySQL-backed sessions for the existing same-origin frontend. Provisioning, activation, identity provider, MFA and administrator bootstrap need approval. The auth pages will reuse the approved ClearSight design system. [Design system](../discovery/DESIGN_SYSTEM.md) · [Approval register](APPROVAL_REGISTER.md)

## Authentication and session lifecycle

| Stage | Proposed boundary |
| --- | --- |
| Bootstrap and sign in | An unauthenticated bootstrap issues a short-lived signed, Secure, HttpOnly pre-auth cookie bound to a random CSRF challenge. Return the challenge to the same-origin caller. Validate origin and proof on credential submissions. Discard the pre-auth cookie when a session is issued. Seek an approved identity and eligible membership. Return generic failures for imaginary, disabled, ineligible or invalid accounts, with equivalent password-work/timing defenses. Enforce configurable durable limits per account identifier and trusted request source. |
| Password storage | Use Argon2id with measured cost configuration and unique salts. Keep the PHC hash on the account credential. Rehash on successful sign-in when approved parameters change. Never emit hashes, raw passwords, OTP, reset or session tokens to diagnostic logs. |
| Session issuance | Generate at least 256 random bits. Store only a digest and bind membership, organization, credential epoch, issuance, idle and absolute expiry, revocation and CSRF state. Cookie name __Host-clearsight-session, Path=/, Secure, HttpOnly, no Domain, SameSite=Lax as the same-origin design default subject to security review. Issue a new identifier and CSRF token at sign-in, organization boundary change and approved privilege elevation. |
| Authentication on each request | Recompute token digest, verify active account/membership, credential epoch, idle and absolute deadlines and active organization. A throttled sliding idle renewal must never extend past the absolute deadline. Recheck session presence and authorization under mutation locking where commit can race with revocation. |
| CSRF | Require a session-bound header token on state changes, combined with Origin validation under approved proxy/trusted-origin configuration. Public credential endpoints use the pre-auth context. Treat SameSite as supplementary. Tokens held in browser memory are refreshed on bootstrap/rotation. Fetch with same-origin credentials. |
| Recovery and verification | Generic reset acknowledgement. Issue expiring high-entropy opaque token, store a digest scoped to account and purpose, consume once atomically. Password reset updates credential epoch, revokes active sessions and outstanding reset tokens and records an audit receipt. Signed-in password change reauthenticates and applies equivalent rotation. Email/activation and invitation endpoints are approval-gated. Use a one-time secret transport for email delivery with restricted, short-lived encrypted payload or provider dispatch handoff. |
| Logout, expiry and restricted state | Revoke in MySQL and clear the cookie. Concurrent invalidation must prevent further writes by the old actor. Expiry returns 401 so the adapter can display session expiry and preserve a safe same-origin navigation destination. Authenticated scope denial remains 403 or concealed 404 when the resource is sensitive. |
| External recipient | An offline package carries a purpose-specific manifest, expiry and bound reference permissions. Package signature/integrity proves origin. Receipt content is still untrusted and imported by an authorized coordinator. A hosted identity, recipient token lifecycle and invite delivery are conditional on O06. |

Idle/absolute lifetime, rate thresholds, reset expiry, MFA assurance, credential provider and secure delivery parameters stay configurable and pending approval. The Phase 3 proof covers intended database semantics but remains unexecuted. Browser security guidance informs the session design. [OWASP session management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)

## Effective authorization

For every protected operation, derive the actor from the session, resolve an exact object/scope within the organization, apply active role versions and dated scope assignments (including descendant rights), then apply direct rules. Explicit deny has precedence and unset is denied. Apply named respondent/owner/reviewer duties, sensitivity and evidence audience rules, and enforce maker/checker separation. A token, role lens, visible UI entry, submitted URL filter or stale grant conveys no authority. Read-only reports may require full coverage of all requested locations. An explicit limited projection must accurately name its population and preserve unavailable values.

| API policy annotation | Meaning |
| --- | --- |
| public | Pre-auth/session issuance or approved link flow. Apply origin/CSRF context and throttling to writes. |
| self | Require active session and bind actor-owned or recipient-owned state. Recheck linked source before exposing sensitive detail. |
| module.view/edit/submit/approve/export/manage | Apply capability on exact scope and aggregate with independent role and source conditions. Export and read are separate. |
| module.workflow | Resolve the action against its state table and use edit, submit, approve or manage as appropriate. Require assignment and independent review for the corresponding steps. |
| domain or source | Resolve capability module from server-owned type. Framework/forms/program/assessment → programs. Indicator/KRI → kri. Risk/control/RCSA/loss → risks. Vendor/privacy → vendors. Documents/evidence/file approval → documents, plus originating subject visibility. Reporting → reports. Access and escalation → their own modules. Source-less ordinary work uses the accountable operational domain resolved at creation. |
| combined capability | Require both capabilities and all ordinary source checks. A report copied into Documents requires report export and document creation. |

Project role names in the matrix below are observed development fixtures. Production role grants, shared audience policy and which changes need independent authorization are approval-dependent. Role administration is not an operational reviewer grant. Effective access views can describe historical policy but do not impersonate the selected person.

## Observed role and permission matrix

The table was extracted from the reference fixture. Letters are V view, E edit, S submit, A approve, X export, M manage. An em dash means unset. Rules operate per assignment date/scope and direct restrictions can override grants.

| Fixture role | programs | kri | risks | documents | vendors | reports | access | escalation |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Workspace administrator | V | V | V | V | V | V | V E X M | V E X M |
| Branch risk contributor | V E S deny A | V E S deny A | V E S deny A | V E S deny A | V E S deny A | — | — | — |
| Independent risk reviewer | V A | V deny E deny S A | V A | V A | V A | V X | — | — |
| Chief risk officer | V | V | V A X | V | V | V A X | — | V M |
| Board observer | — | — | — | — | — | V X | — | — |
| Internal audit | V X | V X | V X | V X | V X | V X | V X | V X |

Evidence comes from the runtime fixture. [Original governance source](../../frontend/assets/governance.js)

# Authentication and session lifecycle

## Observed workflow

The observed frontend has a working-identity selector and permission-blocked view content. Project scope adds login, password recovery/reset, signed-in password change, logout, expired session and denied access. Registration versus invitation and activation/verification depend on provisioning. MFA needs approval. The project security contract requires secure HttpOnly cookies with SameSite, CSRF, rotation/revocation, modern password hashing, rate limiting, non-enumerating responses and independent object authorization.

[Feature F83](../discovery/REQUIREMENTS_TRACEABILITY.md#f83) is a shared, embedded or missing surface.

## Source and test evidence

- Runtime [app.js](../../../clearsight-v2.15/assets/app.js), [records.js](../../../clearsight-v2.15/assets/records.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [premium-foundation.js](../../../clearsight-v2.15/assets/premium-foundation.js), [premium-utilities.js](../../../clearsight-v2.15/assets/premium-utilities.js).
- Presentation [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [premium-foundation.css](../../../clearsight-v2.15/assets/premium-foundation.css), [premium-utilities.css](../../../clearsight-v2.15/assets/premium-utilities.css).
- Source notes [PREMIUM_DESIGN_V213.md](../../../clearsight-v2.15/docs/PREMIUM_DESIGN_V213.md), [ROLE_EXPERIENCE_V212.md](../../../clearsight-v2.15/docs/ROLE_EXPERIENCE_V212.md).
- Existing access tests cover demo roles, source visibility and blocked routes. No account lifecycle/session tests exist in the reference. Auth page styling uses the [design system](../discovery/DESIGN_SYSTEM.md).

## Inferred backend contract

- **Operations and API candidates** `/auth/session`, `/auth/password-reset`, `/auth/invitations (subject to provisioning policy)`. Final schemas and methods follow later contracts.
- **Candidate records** Account, credential, session, expiring single-use token, security event, invitation if selected.
- **Validation and authorization** Project requirements cover server-derived identity, secure session and CSRF, password hashing, rate limits, enumeration prevention, token expiry and revocation. Reviewed authentication scope depends on provisioning policy.

## Unresolved decisions

- [O01](../discovery/OPEN_QUESTIONS.md#o01)
- [O02](../discovery/OPEN_QUESTIONS.md#o02)
- [O06](../discovery/OPEN_QUESTIONS.md#o06)

## Project-required account states

| Surface | Candidate production behavior | Confirmation needed |
| --- | --- | --- |
| Login and logout | Establish or revoke the server session. Keep workflow authorization derived from the session. | Provisioning and identity provider. |
| Forgot and reset password | Issue an expiring single-use reset credential with generic acknowledgement. Rotate/revoke relevant sessions after reset. | Verified delivery channel and account recovery policy. |
| Change password | Require a current authorized session, validate the account transition and rotate/revoke relevant sessions. | Provider and re-authentication policy. |
| Registration or invite, activation and verification | Verify the chosen onboarding path and bind account to the permitted organization/role. | Self-registration versus invitation and activation criteria. |
| Session expired and access denied | Use the shared form/notice pattern, safe continuation and a clear exit path. | Expiry parameters and safe continuation policy. |
| MFA | Add enrolment and challenge only if approved. | Methods, recovery and administrators in scope. |

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [authBootstrap](../api/ENDPOINTS.md#authbootstrap), [login](../api/ENDPOINTS.md#login), [readSession](../api/ENDPOINTS.md#readsession), [logout](../api/ENDPOINTS.md#logout), [requestPasswordReset](../api/ENDPOINTS.md#requestpasswordreset), [resetPassword](../api/ENDPOINTS.md#resetpassword), [changePassword](../api/ENDPOINTS.md#changepassword), [acceptInvitation](../api/ENDPOINTS.md#acceptinvitation), [verifyEmail](../api/ENDPOINTS.md#verifyemail).
- **Authoritative tables and projections** `accounts`, `memberships`, `password_credentials`, `sessions`, `account_tokens`, `invitations`, `login_rate_buckets`, `security_events`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.

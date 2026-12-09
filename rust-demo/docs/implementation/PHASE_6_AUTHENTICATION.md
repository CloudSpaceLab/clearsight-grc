# Phase 6 authentication and authorization

**Status** Account screen design preview. Runtime identity, authorization and delivery remain gated.

Open the [local account preview](../../reference/auth-preview/index.html) from the workspace as a file. It reuses the ClearSight wordmark, theme palette, typography, panel, control and focus styles. It covers sign-in, recovery request, password reset, password change, session expiry and access denied. Form interactions display sample feedback locally. The preview lives outside the application allowlist, uses unnamed inputs and blocks form navigation and network connections with content security policy.

## Integration boundaries

| Surface | Existing contract and evidence needed |
| --- | --- |
| Sign-in, profile and logout | `authBootstrap`, `login`, `readSession`, `logout`. Verify the account menu and profile use the server actor. Prove secure cookie attributes, issuance and fixation resistance, idle and absolute expiry, rotation, revocation, concurrent logout behavior and durable throttling. |
| Recovery and password change | `requestPasswordReset`, `resetPassword`, `changePassword`. Prove equivalent acknowledgements, atomically single-use tokens, wrong/expired/consumed-token rejection and session invalidation. Exercise delivery only through a local catcher or approved test SMTP with synthetic recipients. |
| Onboarding and verification | `acceptInvitation` and `verifyEmail` are conditional contracts. O01 defines the provisioning route, activation eligibility and identity provider. There is no public registration decision on record. |
| Session and scope protection | Enforce authentication at private routes and resolve protected objects using the session and active membership. Test fallbacks for expired sessions, denied and concealed scopes, return-target validation and redirect loops. Verify direct denies, organization boundaries and independent review using isolated seeded actors. |
| Cross-site request protection | Reject missing or mismatched origin and proof for credential and session writes. Verify pre-auth proof reuse and rotation behavior and session-bound proof invalidation. |

[Design API](../api/openapi.yaml) · [Session and policy architecture](../architecture/AUTHENTICATION_AND_AUTHORIZATION.md) · [MySQL migration plan](../architecture/DATABASE_DESIGN_AND_MIGRATIONS.md)

## Outstanding gates

- O16 and the Phase 3 runtime gate require the isolated Rust/MySQL proof to compile and run successfully. The Docker daemon socket was missing. Host Cargo is unavailable. The live application schema, Phase 6 backend work and end-to-end account tests are pending. [Proof and commands](../../proofs/phase3-mysql/README.md)
- O01 covers provisioning, provider, activation and verification, and operating limits. O02 and O03 cover organization and role boundaries, including initial administration. Recovery delivery also depends on the messaging policy in O13. Test accounts must be generated through a development-only seeder after the schema is available. [Approval register](../architecture/APPROVAL_REGISTER.md)
- In native Chrome, all six states were opened and their headings appeared. The sign-in layout was visually reviewed at desktop width, at 768 × 1024, and at 375 × 667. Dark theme was checked on desktop. The recovery screen displayed its generic acknowledgement after submission of a synthetic .invalid email address. The preview source passes JavaScript syntax checks. The automated preview command below was attempted. Headless Chromium exited with a macOS Mach bootstrap permission error before a page opened. It covers layout and preview-only navigation and does not replace account integration tests.

```sh
node reference/auth-preview/check.cjs
```

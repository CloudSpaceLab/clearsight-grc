# Phase 10 known issues

| Severity | Open item | Owner or prerequisite |
| --- | --- | --- |
| Critical | Authentication, object and tenant authorization and all live business handlers are absent. Current pages still use demo datasets and local business state. | Identity and access owners for O01–O03, then individual vertical slice owners. |
| Critical | Live MySQL proof has not executed and the business schema is unapplied. | Platform with a permitted Docker host or pinned Rust toolchain and dedicated MySQL 8.4. O16. |
| High | No resolved Rust dependency graphs, Cargo audit evidence, immutable production images, or npm advisory audit result. | Build and security owners with a permitted registry connection. |
| High | No approved/tested production ingress, private transport, secret rotation, upload quarantine, audit retention or recovery drill. | Platform, security, privacy and operations. O09/O13/O16. |
| High | Native browser and automated visual comparison remain blocked. No reference screenshot has been captured. | Browser environment that permits Chromium Mach IPC and local TCP. O17. |
| Medium | No production workload, server-side limits, query plans or measured recovery/latency objectives. | O16 and module owners after the query and storage paths exist. |
| Medium | Final settings for session TTL, login and reset rates, email eligibility, file limits, audit retention and RPO/RTO are open. | Named owners in the approval register. |
| Medium | Ingress and source hardening in Phase 10 still need runtime verification, including artifact rejection, headers, logs and signal/drain behavior. | Platform staging verification after the toolchain and daemon are available. |

[Severity findings](SECURITY_REVIEW.md) · [Approval owners](../architecture/APPROVAL_REGISTER.md) · [Existing frontend findings](../FRONTEND_DEFECTS.md)

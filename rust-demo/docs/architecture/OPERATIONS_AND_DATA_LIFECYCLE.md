# Audit, notification, file and deployment requirements

## Audit logging

| Aspect | Design |
| --- | --- |
| Domain audit | Append actor or explicitly attributed system action, org, subject, exact source revision, action/outcome, UTC time, request ID and redacted field delta. Record a reason when source review, access, vendor, financial or lifecycle decisions require one. |
| Security events | Record sign-in and denial outcomes, rate-limit activation, privilege changes, credential/token lifecycle, session revoke and sensitive export access. Use minimized actor/source details and purpose-specific security access. Unknown sign-in attempts must not be assigned to a fictional membership. |
| Atomicity | Domain event and decision receipt commit with the record. A denial leaves domain state untouched and can emit redacted telemetry/security audit through its own boundary. Worker-originated effects retain the triggering actor plus correlation to the retry attempt. |
| Access and integrity | Runtime append privilege, tightly controlled audit reads, no ordinary API deletion. Separate legal hold, export and audit administration. Audit exports apply a distinct capability, purpose, and source visibility. Forward-only log writes and backup publication are operational controls. |
| Data minimization | Exclude raw session/reset tokens, hashes used as credentials, secrets, original bytes, complete sensitive case text and connector outputs. Do not log authorization headers, unrestricted SQL text or raw payloads. Keep trace IDs between logs, receipts and problem responses. |

## Notifications and email

- Domain transactions enqueue an outbox event with source ID, exact revision, event type and stable dedupe key. Worker claims eligible rows by due time with a lease, commits the claim, dispatches outside the transaction and completes only with matching lease token/state. Use retry backoff and terminal state for operational diagnosis. Provider callback/receipt dedupe handles repeats. Delivery semantics are at-least-once; use provider idempotency or reconciliation where available.
- In-app events fan out into per-recipient receipts with independent read, archive, snooze and acknowledgement controls. The source service owns resolution. Resolve audiences and source visibility when creating the receipt and when the user reads it. Counts, search and bulk selections reflect the same visible mailbox. Mandatory in-app categories and attention/fallback rules need O13 confirmation.
- Email is a separate delivery channel where approved. Use restricted recipient resolution, approved templates and safe same-origin links. Include the least useful-to-an-attacker amount of source detail, with sensitive review context read only after authorization. The offline exchange fixture sends no email.
- Password recovery and approved onboarding/activation use dedicated templates. Persist only a token digest in identity tables. If reliable send requires a durable secret-bearing delivery payload, encrypt and narrowly scope it, erase on dispatch/expiry, and keep it out of ordinary events and backups where supported. Log delivery outcomes and correlation rather than recipients' secrets.
- Respect permitted channel preferences, quiet hours and digest timezone. Evaluate escalation against the applicable calendar and versioned stop condition. Scheduler ownership and missed deadlines differ from a simulated trace. Confirm providers, sender domains, retry limits, bounce handling, suppression and mandatory notices before activation.

## File lifecycle

1. Create an authorized stage record for one purpose and source. Bind actor, organization, file size claim, expiry and exact-target context. Stream through a bounded API. Do not trust a caller-supplied MIME type or object key.
2. Quarantine private bytes. Check allowlisted types, magic/content, declared length, file limits, safe archive extraction, malware/quarantine policy and SHA-256. No execution of macros, formulas or active content. The original observes a 20 MiB general upload limit, bounded comparison (300,000 text bytes and 2,500 Word paragraphs) and narrower external package caps. Adopt the final limits only with O09/O06 approval.
3. Publish in a short MySQL transaction after integrity and source permission recheck. Commit immutable file version, head pointer, metadata, source link and audit. Allow metadata edits to log a reason and preserve exact bytes. Reject stale target version. An interrupted write leaves only quarantined/orphaned objects, reconciled before cleanup.
4. Read preview or compare in a restricted processing context. Never serve untrusted HTML as active markup. Return plain text/structured tables, bounded image/PDF preview through approved isolation, and visible truncation. Distinguish view from original download, and reauthorize every version/read, including file pins in assessment or vendor flows. Stream with safe content headers, short-lived access where approved and auditable original export.
5. Archive preserves exact references. Purge only after retention, legal hold, version-link and snapshot checks, with recorded operator and disposition. Reconcile file store and DB references before deleting physical objects and on restore.

Proposed physical store is a private object storage abstraction with immutable keys per object. Provider, encryption key hierarchy, region/residency, signed URL policy, scan engine and backup custody are approval decisions. A development adapter may use a private local volume and the same metadata constraints.

## Data retention considerations

| Class | Retention decision |
| --- | --- |
| Account sessions, resets, invites and rate state | Set bounded expiry, inactivity reclamation, revocation and audit treatment. Rotate credentials and expire stale queue entries. |
| Domain decisions and frozen reports | Retention begins at appropriate event or final disposition under the approved policy. Preserve exact source link, decision and report lineage while references are required. |
| Files, drafts, imports and offline packages | Quarantine and uncommitted drafts need shorter operational lifetimes. Exact approved bytes and provenance follow their associated record policy. Offline exports require handling rules and a retention owner. |
| Privacy case data | Restrict access to need-to-know. Confirm jurisdiction, lawful basis, legal holds, permitted anonymization/purge and cross-region persistence. |
| Logs, audit, notifications and delivery attempts | Separate access profiles and retention clocks. Preserve accountability and safely expire sensitive delivery payloads. |
| Backups and replicas | Carry encryption and retention consistent with primary data. Test recovery to a point when MySQL and exact object versions align. Document eventual purge across replicas and backups. |

No retention duration or cross-border transfer policy is set by this design. File holds/purge controls follow approved retention architecture before rollout.

## Deployment and operations

| Layer | Development | Production direction |
| --- | --- | --- |
| App/ingress | Docker Compose frontend/API, worker and MySQL network. Publish only local app ingress. Use service health/readiness. | HTTPS ingress, same-origin frontend/API, private replicas, trusted proxy configuration, secure headers and request-size limits. Run immutable artifacts by version. |
| MySQL | Dedicated development/test DBs and persistent MySQL volume. Schema users scoped to environment. | Private network endpoint, TLS, backup and tested restore/recovery. Separate account for migration and least-privilege runtime/worker users. MySQL 8.x remains mandatory. |
| Migrations | Explicit command with isolated schemas and repeatable fixtures. | Separate approved release job. Apply forward migrations after backup and compatibility check, drain workers when necessary and use roll-forward/restore planning. |
| Files | Private local or dedicated nonproduction object store and quarantine. | Provider selected for approved region, encryption, integrity, access isolation and coordinated backup. No public buckets. |
| Worker and mail | Source-driven jobs with explicit local sink/fixture adapters. | Independent worker process, leased claims and latency/lag metrics. Managed secrets and approved sender/routes. No connector credentials in browser or DB display fields. |
| Operational gates | Playwright, Cargo tests and MySQL suite. | Health checks for required dependencies, request/worker telemetry, secrets rotation, alerting, restore exercises and incident response. RTO/RPO, traffic volume and HA topology require approval. |

Live/liveness reports process health. Readiness checks the database and required schema and suppresses raw dependency details. Keep provider outages distinguishable from API unavailability so appropriately scoped existing data remains readable. Release phase gates and dependency ownership are in the [implementation plan](../implementation/IMPLEMENTATION_PLAN.md).

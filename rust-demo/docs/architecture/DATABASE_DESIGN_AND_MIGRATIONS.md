# MySQL data design and migration plan

The [schema DDL](schema.mysql.sql) describes 130 tables and 432 foreign keys for MySQL 8.4 InnoDB. [Entity relationships](ENTITY_RELATIONSHIPS.md) contains the ER diagram and all foreign keys, grouped by migration. DDL validation in this phase is static. The SQL remains unapplied pending the Phase 3 MySQL runtime gate and migration smoke test.

## Phase 6 authentication status

M01 supplies organizations, accounts and memberships to the M02 auth migration. M02 adds password credentials, sessions, account tokens, invitations, durable login limits and role data. These tables are still design DDL awaiting the live MySQL proof and O16. A Phase 5 infrastructure probe table is the only executable migration in the application crate. Keep invitation, activation, delivery and production grants behind their identity/access approvals. See the [Phase 6 handoff](../implementation/PHASE_6_AUTHENTICATION.md).

## Storage conventions and integrity

- Use application-generated UUIDs stored as BINARY(16), with a consistent byte order and canonical UUID strings at the API. Tenant-scoped keys reference the organization with each ID. Shared account identity is global. Membership and active session constrain it to one organization. DBA privileges separate creation/migration, runtime DML, workers and operational reads.
- Use utf8mb4 for display text and binary semantics for machine identifiers and digests. Normalize emails per approved identity policy. Store timestamps in UTC and date-only values without conversion. Preserve imported source timezone or reporting precision in immutable provenance where needed.
- Store currency separately from exact integral minor-unit values with DECIMAL(24,0). Transmit money as decimal strings. Keep exchange rates separate if ever approved. Numeric KRI values use explicit decimal scale. Preserve missing, unknown and N/A states.
- Editable roots use subject versions. A root extension shares its subject ID and canonical scope. Mint subject and extension in one transaction. Services enforce subtype, edition compatibility, location coverage, pinned revision ownership and named-role invariants under locks where a foreign key cannot express the rule.
- Use subject revisions for immutable or published context and assign revision sequence under the locked root. Versioned forms, KRI questions, submissions, approval steps, file versions and decision receipts preserve explicit lineage. Loss events keep accepted facts while revisions hold pending corrections. The receipt/reversal ledger uses separate decisions.
- Require an active organization root, acyclic ancestry and one parent per location. Update closure paths atomically. Root, parent and child share an organization. Shared document audience remains subject to an explicit entitlement.
- Unique keys enforce one branch return per cycle/location, one submission per response cycle, unique parent-scoped revisions, one decision per review step and event deduplication. Approval is required for policy-specific uniqueness such as possible vendor duplicates, loss reference sharing and overlapping direct rules.
- Foreign keys use the restrictive default action. Archive and supersede preserve lineage. Authorized purge runs after dependency, legal hold and retention checks. Expired authentication and worker staging state is handled separately.

## Indexing and read strategy

| Query family | Index and access shape |
| --- | --- |
| Scope and policy | Bidirectional hierarchy closure indexes. Resolve authorized subjects by location, organization, kind and state. Read role and direct grants by membership and active dates. |
| Registers and queues | Base subjects cover scoped kind/state/updated candidates. Domain keys cover owner/status/deadline, risk taxonomy, branch cycles and folder/archive/title. Align equality filters with the ordering key and use record ID as tie-breaker. |
| Immutable source navigation | Unique version and sequence keys include the parent. Index reverse links, reviewer queues and exact version history. |
| Loss cohorts | Currency/status precede event occurrence, recognition or reporting-month keys. Cash-date receipt and reversal filters remain separate. Authorize both numerator and denominator populations. |
| Search and reports | Use bounded scoped queries, known-ID and prefix matches, escaped text search, deterministic aggregates and captured report snapshots. Revisit full-text or materialized views after synthetic workload measurement. |
| Jobs and expiry | Global state/due/ID worker keys support ordered short leases. Inbox queries use recipient, read/archive and order keys. Session token digest is unique and expiry cleanup runs separately. |
| Audit | Page by organization and subject or actor plus event time and ID. Treat snapshots and sensitive fields as restricted. Size partitioning/export only after retention and volume are known. |

Use EXPLAIN ANALYZE on representative synthetic volumes before expanding composite indexes. InnoDB creates missing child FK indexes. Confirm explicit coverage and remove redundant indexes only after query and constraint checks. MySQL implicitly commits many DDL operations. Use forward migrations, lock-impact review, and controlled restore/reconciliation. [MySQL foreign keys](https://dev.mysql.com/doc/refman/8.4/en/create-table-foreign-keys.html) · [MySQL implicit commits](https://dev.mysql.com/doc/refman/8.4/en/implicit-commit.html) · [MySQL CHECK constraints](https://dev.mysql.com/doc/refman/8.4/en/create-table-check-constraints.html)

## Ordered migration plan

| Batch | Creates | Verification and rollout |
| --- | --- | --- |
| M01 | Organization, membership, scope closure, subject registry, revisions, typed links, audit, idempotency, outbox, codes and legacy lookup | Cross-organization FK rejection, root/closure checks, atomic state and outbox. |
| M02 | Credentials, sessions, tokens, provisioning and scoped authorization | Expiration, one-use races, role/deny precedence, admin separation and revocation. |
| M03 | Framework editions, mappings, adoption, targets and versioned forms | Immutable publication, applicable requirements and source-pinned rules. |
| M04 | Named cycles, submissions, independent review, external manifests and receipts | Exact cycle/reviewer lineage and duplicate import. |
| M05 | Uploads, catalog, exact versions, evidence, approval steps and external pins | MIME/size gates, staged objects, independent review and protected download. |
| M06 | Vendors, engagements, diligence and lifecycle | Named decisions and incomplete or stale readiness blockers. |
| M07 | Risk, controls, RCSA and tests | Risk context and source links, independent testing and score changes. |
| M08 | KRI revisions, indicators, cycles and returns | Pinned question version, calendar period, assigned branch and unknown state. |
| M09 | Loss revisions, ledgers, import and closure | Date and currency boundaries, duplicates, concurrent receipts and reversals. |
| M10 | Processing versions, DPIAs and privacy cases | Restricted projections, immutable published versions and clock policy. |
| M11 | Work, notifications, discussions and escalation | Dedupe, recipient scope, mandatory channels and simulation behavior. |
| M12 | Monitoring configuration, runs, observations and quality | Distinguish execution, coverage, freshness and result states. |
| M13 | Saved views, snapshots, frozen packs and guided drafts | Required scopes and source stability across publication and export. |

Use versioned SeaORM migrations and test fresh and prior-schema MySQL installs. Apply expand/backfill/validate/contract to populated tables. Keep backfills resumable by stable key. Use approved forward changes with backup and restore evidence. Treat development fixtures, licensed framework content and real imports as separate runs with reconciliation. The design DDL is reviewable empty-schema input.

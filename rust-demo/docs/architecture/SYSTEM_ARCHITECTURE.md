# ClearSight system architecture

**Phase 4 design baseline.** The approved fallback direction is Rust with Axum, SeaORM and MySQL 8. The Phase 3 compile and live database gate remains open. The API contract and schema are design artifacts. [Framework decision and runtime gate](PHASE_3_MYSQL_COMPATIBILITY.md)

## Deployment and trust boundaries

```mermaid
flowchart LR
  U[Bank browser] -->|HTTPS same origin| E[Ingress and TLS]
  E -->|HTML CSS JS| F[Preserved static frontend]
  E -->|/api/v1| A[Axum API]
  A --> P[Session, scope and authorization]
  P --> D[Domain services and projections]
  D -->|SeaORM| M[(Private MySQL 8)]
  D -->|Quarantine and verified objects| O[(Private file storage)]
  M -->|Lease outbox rows| W[Worker]
  W --> O
  W --> N[Approved delivery and connector adapters]
  X[Offline recipient HTML] -->|Response package via agreed channel| U
```

The recipient artifact opens outside the internal app session and has its own static runtime. Its reference files and manifest are limited to explicitly approved content. A hosted recipient exchange stays approval-gated. [Approval register](APPROVAL_REGISTER.md)

## Application boundaries

| Component | Responsibility |
| --- | --- |
| Router and boundary middleware | Serve same-origin versioned JSON and streamed exports. Issue request correlation IDs, enforce endpoint body limits, authenticate and check CSRF, and normalize errors. Public auth bootstrap uses a separate short-lived context. |
| Request/response DTO boundary | Decode closed request shapes, validate identifiers, dates and bounded data, then call a domain use case. Construct explicit role- and field-filtered responses. |
| Authorization policy | Resolve active membership, exact organization and source boundaries, dated access rules, independent role constraints, and resource-specific visibility. Authorize collections before aggregation and apply the same policy on each command at commit. |
| Domain services | Own invariants, data writes and permitted transitions for each aggregate. A typed source registry allows Work, Inbox, approvals and reports to point to a domain record while the source service remains authoritative. |
| Query services | Produce scoped lists, read models and report projections. Fetch verified source context and exact revisions. Distinguish incomplete population, unavailable facts and zero. |
| Persistence | SeaORM maps entities and migration history. MySQL holds authenticated state, drafts, decisions, artifact metadata, delivery receipts and outbox claims. Repositories serve aggregates that need consistent multi-row loading or locking, with simple lists using direct query builders. |
| File adapter | Stage and scan files, enforce integrity, and authorize original content, preview and exact-version use independently. |
| Workers | Process committed work asynchronously with short leases and bounded retries. Keep email, scanning and connector network IO outside the source write transaction. |
| Frontend adapter | Maintain a shared fetch client and existing hash router/renderers. Translate existing form serialization into versioned DTOs. Preserve visual styling, focus, responsive behavior, return context and action affordances. |

## Application transaction pattern

A protected write resolves actor and scope, validates the DTO, verifies source preconditions, locks its aggregate and rechecks the transition. The same MySQL transaction writes state, immutable revision or decision receipt, audit event, idempotency outcome and any outbox event. The API reports success after commit. Asynchronous IO stages records and finalizes after checking storage and source state again.

Use separate services for publication, controlled transitions and cross-module commands. Controllers return service results using the [HTTP conventions](../api/HTTP_CONVENTIONS.md). The [workflow and concurrency specification](WORKFLOWS_AND_CONCURRENCY.md) identifies lock roots and atomic effects.

## Organization boundary

An organization key represents a data isolation boundary even for a single-bank deployment. A member account obtains one active organization context per authenticated session. An explicit root location represents whole-organization accountability. Absent or invalid scope fails closed. Scope filters narrow results, and object sources determine access. Organization selection, permitted cross-organization duties and administrative bootstrap remain O02/O03 decisions.

## Frontend preservation

Retain current HTML entry points, hash names, tabs, forms, dialog close/return behavior, report Apply/Revert and browser-only density/theme. Resolve legacy record IDs from an approved mapping during migration, then expose server-issued IDs for new data. Unknown or unauthorized links show the existing unavailable state. Scope, sort and filters apply to counts, exports and exact-version return links. Client local storage carries no session identity or durable business authority.

Rendering, accessible navigation, ephemeral selections, formula previews, dirty-field feedback and print remain browser concerns. The service handles shared state and approved commands. The adapter maps server errors into existing inline field locations and modal notices. Base integration proceeds after the visual and MySQL gates. [Frontend interaction bindings](../api/INTERACTION_MAP.md) · [Implementation order](../implementation/IMPLEMENTATION_PLAN.md)

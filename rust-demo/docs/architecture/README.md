# Phase 4 architecture and contract handoff

The existing frontend remains the source of observed behavior. This design formalizes its server contracts with Axum, SeaORM and MySQL 8. The Phase 3 runtime gate and Phase 2 native visual baseline remain open. Open policy choices are explicit, and the DDL and API are review artifacts.

| Deliverable | Document |
| --- | --- |
| System boundaries, application layers and frontend preservation | [System architecture](SYSTEM_ARCHITECTURE.md) |
| Aggregate ER diagram and all FK relationships | [Entity relationships](ENTITY_RELATIONSHIPS.md) |
| MySQL table and index declarations | [MySQL schema](schema.mysql.sql) |
| Storage conventions, constraints, indexing and migration sequence | [Database design and migrations](DATABASE_DESIGN_AND_MIGRATIONS.md) |
| Authentication, opaque sessions and role/permission matrix | [Identity and access](AUTHENTICATION_AND_AUTHORIZATION.md) |
| Business workflow, transactions and concurrency | [Workflows and concurrency](WORKFLOWS_AND_CONCURRENCY.md) |
| Audit, files, delivery, retention and deployment | [Operations and lifecycle](OPERATIONS_AND_DATA_LIFECYCLE.md) |
| Endpoint inventory, exact DTO names and schemas | [Endpoint inventory](../api/ENDPOINTS.md) · [DTO index](../api/DTO_INDEX.md) · [OpenAPI](../api/openapi.yaml) |
| Error handling, validation and allowed query parameters | [HTTP conventions](../api/HTTP_CONVENTIONS.md) · [Query contract](../api/QUERY_CONTRACT.md) |
| Route/action mapping, conditional submits and field interaction | [Frontend interaction map](../api/INTERACTION_MAP.md) · [Delegated controls](../api/DELEGATED_CONTROLS.md) · [Traceability](../discovery/REQUIREMENTS_TRACEABILITY.md) |
| Decision owners and rollout gates | [Approval register](APPROVAL_REGISTER.md) · [Ordered implementation plan](../implementation/IMPLEMENTATION_PLAN.md) |

The [framework proof and environment blockers](PHASE_3_MYSQL_COMPATIBILITY.md) remain the evidence for the implementation gate. Existing module specifications link to their authoritative API families and tables. Operational settings such as session duration, onboarding, viewer/browser targets, file policy, mail and retention remain subject to approval.

## Verification

Static validation covered 130 tables and 432 typed, uniquely keyed FK targets, 181 API paths and 235 operations, 255 JSON Schema DTOs and their local references, and representative success and rejection DTO examples. It also checked 26 module links, 83 route/shared feature bindings, 295 registered action keys and 907 deduplicated rendered control mappings. The original passed its 398-file integrity check, and the preserved copy still matches it byte for byte. MySQL execution and native browser integration remain pending.

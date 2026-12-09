# Dependency map

## Runtime and integration boundary

The standalone and linked pages use the same dependency-free script cascade. The first layers create seed/state, shell, core domain functions and route registries. Subsequent modules override view and action functions, so effective behavior follows the asset order. The final role-experience, scoped-analytics, document-management, external-assessments and premium layers add permission, data boundary, file handling or presentation behavior before bootstrap. The [file inventory](FILE_INVENTORY.md#runtime-load-order) records the exact JS and CSS order.

No application HTTP API, authentication provider or remote connector call site was found in the distributed JS. The source inspection searched fetch, XMLHttpRequest, WebSocket, EventSource, Axios and sendBeacon. Static page/asset serving and Blob/document navigations are browser operations, independent of a backend API. The runtime depends on native DOM/history, URL/URLSearchParams, forms/dialog, IndexedDB if available, Blob/object URLs, file inputs, Web Crypto where used, text encoding/decoding, Office decompression capability and native print/viewers. Python 3 builds and verifies the package. Node runs actual-source suites. Historical Python browser scripts use Playwright.

## Source ownership and handoffs

| Producer | Consumers | Contract and server boundary |
| --- | --- | --- |
| Identity, organization and governance | Shell, all domain commands, search, reporting, recipient-specific projections | Server-derived identity, policy, exact object scopes, dated assignments, direct deny, independent duties, complete population checks. Context selections never grant authority. |
| Framework edition and smart questions | Adoption, Programs, Forms, monitoring | Publish a program from a pinned edition, applicable requirements and named roles. Preserve tailoring as an override. |
| Forms and bound revisions | Assessment, vendor due diligence, external exchange, monitoring | Bind exact schema. Preserve conditional logic and technical field ownership. |
| Named assignments and source decisions | Programs, assessment history, Work, Inbox, vendor readiness and response analytics | Preserve immutable submissions and correction cycles. A requirement decision remains distinct from acceptance of an answer set. |
| Vendor dossier and lifecycle | Programs, Forms, Documents, approvals, Work and Inbox | Readiness consumes current responses, approvals, applicable findings and scoped record context. Activate through a current independent source decision. |
| Documents and bytes | Assessment, approvals, vendor onboarding, controls, losses, external, report snapshots | Single catalog, exact version and checksum, source and audience authorized. Imports and uploads recheck after asynchronous IO. |
| KRI, risk, RCSA, control and loss sources | Work, Inbox, Overview, Reports, Copilot | Measure and display source states separately. Accepted KRI exceptions can create tracked actions. KRI missing/stale is distinct from passing. Loss events and recovery cash activity retain independent clocks. |
| Processing activity, DPIA and privacy case decisions | Documents, Work and analytics | Exact versions, scope, review, sensitive access and source-linked obligations. |
| Work and Inbox projections | My workspace, shell counts, source detail | Derived queue opens the source. Acknowledgement/read status never resolves source work. Stable event and task identity prevents duplicate work. |
| Escalation configuration and simulator | Inbox, monitored source workflows | Draft/published policies and simulated schedule trace need separate storage if operationalized. Real scheduling and delivery depend on confirmed policy. |
| Scoped analytics and reports | Dashboard, saved views, board packs, Documents, print/export, Copilot | Authorize complete populations. Capture filter, scope, clocks, exact sources and facts. Current export permission and captured historical facts are distinct. |
| Copilot proposal | Work | Deterministic local read can be backed by scoped read models. Confirmation goes through existing Work validation with context digest and provenance. Live model is optional and unresolved. |
| External recipient runtime | Coordinator import, Documents and named assignment | Minimize manifest, enforce expiry and replay checks, keep source claim, coordinator and reviewer distinct. Provide authenticated server boundary if hosted. |

## Effects and persistence

| Observed simulation | Inferred integration |
| --- | --- |
| Mutation of S followed by save(), optional audit/decision and toast | Authorized REST reads and commands, server persistence, consistent errors, transactional source changes and durable audit. |
| Local URL/DOM sorting, tab state, focus, draft dirty detection and appearance | Keep browser behavior. Apply server query and result boundaries for data that cannot all be safely loaded. |
| Fixture monitoring run and deterministic Copilot | Bind real adapters only after approved outcomes, access, data minimization and provider policy. |
| Browser-generated CSV, JSON, HTML, Blob downloads and print | Use authorized source data. Preserve scope, version and applied filters. Byte delivery and captured snapshots belong to the service. Rendering or print can stay in the browser. |
| Recipient event projection, snooze, digest preferences and policy simulation | Store recipient state and deduplicate events. Scheduled jobs and delivery are pending operational definitions. |
| Legacy reset, local state export and demo actor picker | Project utilities pending production exposure decision. They supply no identity or production data import authority. |

Future application stack and compatibility are governed by AGENTS.md. Phase 1 did not validate framework/database connectivity or choose an infrastructure topology. API families in the traceability matrix are candidates.

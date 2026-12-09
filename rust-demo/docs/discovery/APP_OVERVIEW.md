# ClearSight V2.15 application discovery

ClearSight is a synthetic bank assurance and operational risk workspace. It connects framework adoption and compliance assessments to controls, risk, branch KRIs, operational losses, vendors, privacy, Documents, work, governance and board reporting. The default landing is My workspace. The scoped organization dashboard is a separate view.

The source of truth is the read-only ClearSight V2.15 reference. It uses HTML5, CSS3 and vanilla JavaScript. The packaged app executes entirely in the browser. Layered scripts extend shared renderers, command handlers and a single persisted state model. A standalone HTML bundle embeds the same assets. The isolated external assessment recipient HTML is generated at runtime from a bounded request manifest.

## How to use this discovery

| Document | Answers |
| --- | --- |
| [File inventory](FILE_INVENTORY.md) and [route map](ROUTE_MAP.md) | Where does a view start and which code builds it? |
| [Feature inventory](FEATURE_INVENTORY.md) and [interaction map](INTERACTION_MAP.md) | What does each view expose, and which operations need durable services? |
| [Data inventory](DATA_INVENTORY.md) and [mock data inventory](MOCK_DATA_INVENTORY.md) | Which records, browser stores and fixtures power it? |
| [Design system](DESIGN_SYSTEM.md) | Which existing visual and interaction conventions apply to authentication? |
| [Dependency map](DEPENDENCY_MAP.md) | Which domain owns each mutation, read model and cross-module handoff? |
| [Test inventory](TEST_INVENTORY.md) and [traceability](REQUIREMENTS_TRACEABILITY.md) | What is verified and where do source, candidate APIs, entities and future enforcement meet? |
| [Open questions](OPEN_QUESTIONS.md) and [implementation tracker](../IMPLEMENTATION_TRACKER.md) | Which decisions and later phases remain? |

## Findings

- **Observed** 79 registered internal views, 80 individual HTML entries, one standalone, a fallback view and a separately generated recipient form. A single route can have multiple tabs, query variants and actor-specific states.
- **Observed** 25 functional module groups document the existing UI and shared behavior. The 26th specification covers the project-required authentication gap. The grouping is a discovery choice. The source has layered scripts with shared ownership.
- **Observed** The release uses 43 JavaScript modules and 37 CSS files. Source extraction and 167 substituted renders cover all 79 route entries. The route renders are representative, and separate source indexes capture conditional and generated controls. Native browser behavior and arbitrary combinations of policies/data remain unverified.
- **Observed** Model and route suites passed on a scratch copy with 470 and 126 checks respectively. Original package integrity was verified on 398 files. The [test inventory](TEST_INVENTORY.md) documents the test boundary.
- **Inferred** The backend needs authenticated identity and effective access, durable domain workflows, append-only decision history, versioned documents/bytes, scoped query/export services, notification and monitoring services where confirmed, and a hosted external boundary where approved. Browser-owned behavior includes navigation, focus, display preferences, transient filter editing and print UI.
- **Unresolved** Account provisioning and organization/tenant boundaries affect nearly every module. Vendor activation policy, documents retention and byte custody, privacy deadlines, delivery, connector behavior, and reporting definitions require business decisions.

## Evidence and scope

The discovery cross-checked the generated route manifest, presentation coverage map, JS registrations, actual-source route renders, tested branches and selective source reads. Source syntax extraction records UI helper calls, actionable templates, event handlers, field constraints, validation and effects. It retains file and line references for focused verification. Rendered samples capture actual variants without expanding every possible record, grid row, selected value or condition. This distinction applies throughout the documents.

Project constraints for later phases are Rust, MySQL 8.x with SeaORM, versioned REST and OpenAPI, Docker Compose, Playwright and Cargo tests. Loco.rs remains conditional on verified MySQL compatibility, with Axum and SeaORM as the approved fallback. The original visual frontend remains authoritative. Phase 1 adds documentation only.

# Existing frontend defects and acceptance gaps

The copied V2.15 release preserves the original behavior. Phase 2 found no new frontend defect in the current source suites. The original release audit records the issues corrected in V2.15, including stale document filters, dropped queue context, report filter ambiguity, and lost dialog focus. Those historical items are documented with their fixes in the [original UX audit](../frontend/docs/UX_AUDIT.md).

## Existing product gaps

| Gap | Evidence and impact |
| --- | --- |
| Account pages and authenticated identity | The release uses a demo acting-identity selector and local grants. Login, account lifecycle and durable authorization are project work. [Authentication specification](modules/AUTH.md) |
| Hosted external requests, notification delivery and live integrations | The recipient bundle and exchange use local generated files. Fixture monitoring and notification projections run locally. Production service decisions are tracked in discovery. [Dependency map](discovery/DEPENDENCY_MAP.md) |
| Bounded document viewing | Original bytes can be missing for reference-only samples. Word/text previews and comparison show documented extraction bounds. Native Office fidelity and PDF viewing remain acceptance work. [Original document navigation notes](../frontend/docs/DOCUMENT_NAVIGATION_V215.md) |

## Pending native verification

Responsive layout, mobile menu focus and inert behavior, native Back and focus restoration, actual file operations, keyboard and assistive technology, recipient UI and print remain unverified. The Chromium startup and loopback denials are environment blockers. Existing V2.7 images and earlier browser artifacts are historical evidence. [Frontend baseline](../reference/README.md)

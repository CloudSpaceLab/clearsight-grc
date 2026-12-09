# Design system for authentication

The reference uses the current premium token layer over the existing stylesheet cascade. The system uses navy text, cobalt primary actions, opaque reading surfaces and translucent application chrome. ClearSight's brand is inline markup with its existing icon treatment. Meridian Bank and the M badge identify the synthetic workspace. Copy the brand/wordmark from the existing app shell when the authentication template is implemented.

## Source and tokens

| Design element | Observed pattern | Authentication use, inferred |
| --- | --- | --- |
| Token owners | assets/styles.css, premium-foundation.css and premium-utilities.css define shared visuals and responsive refinements. premium-foundation.js applies theme/density. | Load current styles for both themes and reuse tokens, classes and shared validation patterns. |
| Typography | Local Inter/system stack with no font download. H1 clamps 28–35 px. Default body is 14 px, supporting text 12–13 px and section headings 15–17 px. | Use one task heading, a concise supporting message where needed, visible form labels and the existing hierarchy. |
| Light palette | Canvas #f3f5f9, surface #ffffff, ink #17263d, soft #f6f8fb, line #dce3ed. Solid cobalt accent #245dd8 and hover #1b4db7. | Use a solid panel on the canvas with the existing primary button and visible focus. |
| Dark palette | Canvas #0f1724, surface #172234, ink #ecf1fa, soft #1c2a3e, line #334359, focus #a4c2ff. | Support the same palette through the existing root theme attribute. |
| Semantics | Teal/green, amber, red and violet have theme-aware foreground/soft pairs. Text and icon accompany colored state. | Reuse the notice, field-error, footer and action styling for validation and success. |
| Geometry | 4/8/12/16/20/24/32/40 px spacing, 8 px small and 12 px grouped radius, 16 px panels, separate dialog geometry. Shared control height 42 px. | Use existing panel, field grouping, primary/secondary/quiet button hierarchy and control height. |
| Layout | Opaque panels and records, subtle card elevation, 80 px desktop header, tablet icon rail, mobile drawer, phone selectors with 44 px targets. | Use a single readable card on an unauthenticated shell. Keep signed-in settings/change-password within the existing workspace pattern. Preserve touch sizing and natural scroll. |
| Icons and assets | Inline SVG library via icon(), inline brand and data-URI favicon. No current illustration or downloaded font in the runtime inventory. | Use existing mark and icons where they convey an action or state. |
| Interactions | Native labels/radios/dialog and links, visible 3 px focus, error summary and per-field correction links, live status, escape and focus restoration, reduced-motion/forced-colors support. | Reuse the native controls and feedback language. Support appropriate browser autocomplete and retain nonsecret fields on correction. |

Source token checks in the existing design notes report 17 selected color pairs above 4.5:1. Broader contrast, browser layout, keyboard and assistive technology remain baseline work. [Original design notes](../../../clearsight-v2.15/docs/PREMIUM_DESIGN_V213.md)

## Account surface design scope

- **Project requirement** Use these conventions for login, forgot/reset password, session expiry, access denied, change password and logout. Account provisioning determines which registration or invitation, activation and email verification screens are needed. MFA depends on approval. See the [authentication specification](../modules/AUTH.md).
- **Observed analogue** The external recipient form uses an isolated brand and task flow, with reusable presentation lessons for an unauthenticated shell. The internal account scope and third-party recipient trust boundary are separate.
- **Inferred** Common page states include ready, submitting, validation error, generic reset acknowledgement, expired or used link, and access denied. Use the existing text hierarchy and action patterns for these states. Fields and session-related behaviors remain subject to [O01](OPEN_QUESTIONS.md#o01).
- **Baseline** Review 320, 390, 768, 1024 and 1440 px, both themes, short viewports, keyboard, zoom, status announcements and native form behavior. The source harness establishes template/state contracts only. [Test inventory](TEST_INVENTORY.md)

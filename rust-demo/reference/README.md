# ClearSight V2.15 frontend baseline

The full frontend release is preserved under [frontend](../frontend/README.md), including its assets, entry points, build script, tests and release history. All 398 original manifest members in the copy match their release hashes. The folder also contains the Phase 7 browser API modules.

## Serve locally

Run either command from the workspace root on a machine that allows local loopback sockets.

```sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory ../clearsight-v2.15
python3 -m http.server 8081 --bind 127.0.0.1 --directory frontend
```

Open http://127.0.0.1:8080/clearsight-v2-demo.html for the original and http://127.0.0.1:8081/clearsight-v2-demo.html for the copy. The standalone and index default to My workspace. Individual HTML entries load the shared assets, and dashboard.html opens the organization overview. Local HTTP gives the application a consistent browser storage origin. The automated runner starts and disposes of its own loopback server.

## Capture and compare

```sh
cd reference
npm ci
npx playwright install chromium
npm run verify
npm run preflight
npm run capture
npm run compare
npm run behavior
npm run source-tests
```

Capture opens the original, writes PNGs into screenshots/pages and screenshots/states, and updates the [manifest](screenshots/manifest.json) after all cases succeed. Capture refuses to replace a recorded baseline. Compare opens the copy and requires the same browser revision and OS fingerprint. It validates reference hashes and compares exact pixels. Differences and errors are written under artifacts. Use npm run plan for the route and screenshot matrix. The source test runner rebuilds and writes results in a temporary directory and records totals in [source-baseline.json](source-baseline.json).

The plan has **766 screenshots**. It assigns six captures to each of the 79 registered pages (desktop 1440×1000, tablet 768×1024, and mobile 390×844, in light and dark). Additional cases cover the standalone and HTML aliases, unknown route, role restrictions, report perspectives, expanded disclosures, tab variants, native filter selections, mobile navigation, search, dialogs, list selections, exact document preview/compare, filled assessment review, board pack and generated external recipient HTML. Native platform select popups are exercised as selected/focused controls in page content. OS popup chrome is outside the PNG comparison.

Each case gets a fresh context, synthetic source data, fixed browser time at 13 November 2026 12:00 UTC, en-GB locale, Africa/Lagos time zone, device scale factor 1, reduced motion, and deterministic IDs where synthetic fixture setup creates records. Selected fixtures invoke existing domain commands to reach populated states and grant temporary fixture-only demo permissions when the seed roster lacks a suitable actor. Screenshots suppress carets and disable animations. The application files remain byte-for-byte copies. The runner rejects unexpected network requests and page errors.

## Results and acceptance boundary

| Check | Result |
| --- | --- |
| Release preservation | The original release and all 398 corresponding files in the working copy passed hash verification. |
| Current source regression | 470 model/workflow and 126 route/action checks passed on a disposable copy. Compilation and asset-link checks passed. |
| Fixture and comparator preflight | 22 distinct fixture setups exercised with the original source harness. Three pixel-comparison checks passed on generated test images. |
| Reference PNGs and pixel comparison | Blocked before the first browser page. Manifest records zero captured. |
| Native behavioral suite | 11 scenarios configured. Browser launch failed before execution. |
| Historical browser evidence | Preserved under frontend/tests and frontend/screenshots. V2.15 authoritative checks use a substituted DOM and do not certify native screenshot parity. |

Both Playwright capture and behavior reached Chromium startup, which failed at the macOS MachPortRendezvous bootstrap check with permission denied (1100). A separate local socket probe was denied binding to 127.0.0.1 (EPERM). The exact pixel and native behavior gates require a run in an environment that allows Playwright Chromium and loopback HTTP. See the [frontend defect log](../docs/FRONTEND_DEFECTS.md) for product findings and known boundaries.

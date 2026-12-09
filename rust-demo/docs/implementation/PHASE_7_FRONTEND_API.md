# Phase 7 frontend API integration foundation

Use the Vanilla JavaScript modules in `frontend/assets/api-*.mjs` from the existing HTML application. All inherited release scripts, styles and HTML still match the reference. The new services are loaded by future module integrations as their server endpoints become available. The Rust asset allowlist and the production proxy template include the new browser modules.

## API client and services

Create one client per application shell. Calls return `{data, status, etag, disposition}`. Errors are `ApiError` objects with a stable code, status, validated field issues, an optional trace ID and an optional Retry-After value. Each operation wrapper supplies its own method, path, media type and authentication context. Options include query, body, path parameters, timeout, cancellation signal, submission key, If-Match and Idempotency-Key. Client errors expose generic messages for display. API payloads and field issues are untrusted text.

```js
import { createApiClient } from './assets/api-client.mjs';
import { listDocuments } from './assets/api-documents.mjs';
import { pageQuery } from './assets/api-pagination.mjs';

const api = createApiClient();
const { data } = await listDocuments(api, {
  query: pageQuery({ limit: 25 }),
});
titleElement.textContent = data.items[0]?.title ?? '';
const nextQuery = pageQuery({ limit: 25 }, data.page.nextCursor);
```

Use the operation-specific filter and sort keys in the query contract. Pass the original opaque page cursor back unchanged with the same applied scope, page size, filters and sort. Reset the cursor when that context changes. Abort superseded reads via AbortController and discard stale UI results. Writes are never retried automatically. For retries with an uncertain result, keep the operation's existing idempotency key when the contract supports it and check authoritative state before issuing a new write. [HTTP conventions](../api/HTTP_CONVENTIONS.md) · [Query contract](../api/QUERY_CONTRACT.md)

The 26 generated service files cover all 235 design operations. The separate foundation service describes the Rust endpoints that exist today. Regenerate the services and Rust asset allowlist after editing the design contract.

```sh
ruby scripts/generate_frontend_api.rb
ruby scripts/generate_frontend_api.rb --check
```

## Authentication and UI integration

- Requests are restricted to same-origin `/api/v1` paths, with cookie credentials managed by the browser and redirect following disabled. The client keeps pre-auth and session CSRF proofs in memory. `authBootstrap` sets the former. `login`, `acceptInvitation` and `readSession` supply the session proof. After a successful password change, obtain the new proof with `readSession` before another protected write. Logout and reset clear cached proofs.
- Subscribe via `bindApiFeedback` to update an existing loading region and status node. Its expiry callback fires once per session failure. A public sign-in 401 remains an error on the sign-in form. A protected 401 can switch the signed-in shell to its expiry experience once that flow is live. The transport emits a separate forbidden event for 403. Scoped denials stay within the current surface and CSRF rejections require refreshing the affected proof. Keep any return target within the recognized UI routes.
- Use `saveApiForm(form, fields, submit)` inside the existing `openDialog` save callback and `runApiAction(button, submit)` for existing controls outside a dialog. The bridge uses the current modal validation, toast and loading components. Supply an explicit JSON Pointer-to-field map. Its selectors derive from local fields and existing validation renders messages with escaping. Use textContent for ordinary API values. Use separately validated URLs for link destinations. Keep HTML export or preview content out of the application DOM.
- Use a stable submission key for other concurrent duplicate saves. The shell and transport guards prevent in-flight duplicates. Retry and replay guarantees depend on the server's idempotency contract.
- For multipart-capable endpoints, pass FormData with `requestType: 'multipart'` so the browser sets the boundary. The current contract's staged Documents content operation uses `application/octet-stream` and accepts a Blob. The file service saves downloads using attachment metadata, sanitized filenames and a short-lived object URL.

The current demo routes keep their existing data sources. Phase 6 routes and private server operations remain gated. Connect each module's live reads and writes only after its operations and authorization tests are implemented. [Authentication status](PHASE_6_AUTHENTICATION.md) · [API contract](../api/openapi.yaml)

## Verification

```sh
ruby scripts/generate_frontend_api.rb --check
node --test reference/api/client.test.mjs
node reference/playwright/run.cjs verify
docker compose up -d --wait --wait-timeout 600 mysql backend
node reference/api/live.mjs
```

Client tests exercise serialization, cookies and CSRF request options, session event ordering, permissions, validation feedback, timeouts, duplicate guards, pagination and download handling against deterministic Fetch responses. The live check uses the same client against Rust metadata, OpenAPI and structured errors. It also checks that Rust serves the API modules as JavaScript. It was attempted in this workspace and could not reach Rust. Docker Desktop did not start and its daemon socket was absent. Actual browser cookie, protected API and upload/download acceptance require running services.

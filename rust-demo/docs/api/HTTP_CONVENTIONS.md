# HTTP, queries, validation and errors

The design uses versioned same-origin REST under /api/v1. The [OpenAPI contract](openapi.yaml) specifies request and response DTOs. Authority and whether a behavior has been approved are distinct properties. An approval-gated route is disabled until the relevant policy and tests are accepted.

## Request and response rules

| Topic | Contract |
| --- | --- |
| Identity and scope | Resolve one active organization and membership from server session. scopeId narrows to an authorized location. Resolve IDs and types server-side. Availability of a button or route is not authorization. |
| Representation | JSON UTF-8 with camelCase DTOs. IDs use canonical UUID strings. Date-only uses YYYY-MM-DD, reporting period uses YYYY-MM, and UTC date-time uses RFC 3339. Monetary/decimal values are strings. Null means explicitly cleared or unavailable if the schema allows it. Omitted PATCH fields preserve the existing value. |
| Results | Successful reads and state changes return typed payloads where the UI needs a new representation. 201 on creation and 202 on accepted background processing. 204 where there is no body. ETag is a strong opaque token representing the version of the authoritative aggregate. |
| Lost update protection | Versioned mutations require If-Match. Return 428 when missing and 412 when stale. Each explicit batch item carries its own version. Require idempotency keys for retry-sensitive workflows and bind the key to actor, operation, target and canonical request digest. Repeat requests return a currently authorized replay of the first result. |
| Files and export | Upload media is a staged binary request after intent creation. Check size, checksum, content allowlist, scan, access and context before publishing. Return safely serialized CSV, typed JSON snapshots, isolated HTML or exact-version original bytes. Escape formula-like spreadsheet cells and bound export size. |
| Privacy and caching | Protected responses have private/no-store policy with no token in URLs. Redirects/return targets stay same-origin and within recognized frontend routes. Independent export policy and current source release checks apply. |
| Admin/bootstrap gates | API security policies resolve object entitlements even when permission comes from an approved named assignment. Endpoints annotated public still need pre-auth origin/CSRF/rate checks for writes. |

## Pagination, filtering and sorting

- List endpoints use an opaque signed cursor bound to organization, actor policy version or equivalent current boundary, normalized filters, sort, direction and tie-break key. Default page size is 25 and maximum is 100 as initial technical limits. Use stable keyset order with ID tie-break. Changed filters or scope reset the cursor. Treat stale/incompatible cursors as invalid and require a restart from the first page. Count and empty state use the same authorized predicate as visible rows. Optional matching totals may be omitted where expensive. Inbox includes matching and mailbox counts.
- Use the [per-endpoint allowlists](QUERY_CONTRACT.md) for queries and orders. Map enum/key values to bound queries or known query builders. Search is bounded to 120 characters, escapes wildcard input and evaluates known ID, exact/prefix title and approved text fields in actor scope. Relevance ties use stable IDs. Case-sensitive code/digest behavior remains distinct from user-facing label search.
- Locked-in report filters remain applied until the frontend confirms Apply. Keep edited toolbar inputs local. Server echoes normalized applied settings and population bounds. Export and report preparation derive from applied parameters. Separate event occurrence, recognition, reporting month and cash date. An approved-only/named-assignment filter affects numerator and denominator consistently.
- Explicit selection uses resource IDs and optionally versions under a bounded batch, never a browser row index. Batch mutations return per-item committed outcome or problem, and one denied item does not authorize another. Atomic publication, receipt import and loss worksheet row semantics are governed by their workflows.

## Server validation

| Boundary | Validation |
| --- | --- |
| Syntax and shape | Reject malformed JSON, unknown keys, unrecognized filter/sort parameters and incompatible media. Enforce closed DTOs, array/item bounds, trimmed visible text lengths and safe encoding. Apply environment-specific HTTP limits to uploads and large collections. |
| References and ownership | Verify each ID and exact revision, correct parent lineage and allowed org/location relationship. Validate the actor, due dates, named respondents/reviewers, source visibility and original evidence state, including at commit. |
| Form and assessment content | Server evaluates pinned edition, field kind, rows/columns, options, conditional applicability and human/technical/calculated ownership. Validate visible required answers, uniqueness, ranges and document qualification. Preserve technical data through human receipt imports. |
| Decisions and approvals | Resolve each action against the owning state machine, current maker and independent reviewer. Validate comments/reasons and exact evidence/approver routing. Deny stale, withdrawn, duplicate or unrelated revisions. |
| Dates and KRI/loss numbers | Check chronology, calendar/month membership, freshness, numerator/denominator and positive approved money amounts where relevant. Missing/unknown/unavailable values remain explicit. Review caps, duplicates, reversal balance and closure under lock. |
| Reports and exports | Validate source access including captured populations, applied filter digest, allowed report sections, currency and time basis. Partial scope is explicit and cannot masquerade as the entire population. |
| Sensitive data and links | Field-level minimization for case, vendor, identity, notification and file data. Require approved delivery channels and media rules. Prevent data leakage within errors, search, logs, snapshots and export. |

Conditional required fields or business limits are checked by the owner, with field pointers conforming to the existing forms. The [workflow and concurrency matrix](../architecture/WORKFLOWS_AND_CONCURRENCY.md) and [original validation evidence](../discovery/evidence/SOURCE_VALIDATION.jsonl) describe planner inputs. Approval-dependent values, including MFA and real clock thresholds, remain pending.

## Stable error responses

Use application/problem+json with type, title, status, code and traceId. Include detail only when safe, errors with JSON Pointer/code/message for issues, and currentVersion only when authorized. Localize UI copy by stable error code. Keep raw DB/system errors, traces and sensitive resource identifiers internal. [RFC 9457](https://www.rfc-editor.org/info/rfc9457/)

| Status | Meaning and frontend recovery |
| --- | --- |
| 400 | Invalid request syntax or cursor. Preserve editable form values and clear incompatible cursor. |
| 401 | Absent, expired or invalid session. Route to the existing-style sign-in/session expiry surface using a safe destination. |
| 403 | Known action denied or CSRF protection rejected. Keep the user on a safe authorized view and display a scoped error. |
| 404 | Missing or concealed record/revision. Use unavailable-source state. |
| 409 | Illegal workflow state, duplicate command or conflicting idempotency digest. Reload eligible data and preserve the user's draft where possible. |
| 412 / 428 | Stale or absent edit precondition. Retrieve latest authorized version and resolve deliberately. |
| 413 / 415 | Oversized body or unsupported media. Show actionable file/field feedback. |
| 422 | Valid shape with field/semantic issues. Map JSON Pointer to existing inline errors and focus the first relevant field. |
| 429 | Rate limit. Honor Retry-After without indicating credential existence. |
| 500 / 503 | Generic server failure or temporary dependency outage. Retain local edit input and report a trace ID. Retry only where safe. |

Exact errors for authentication and source concealment require security approval. The published document follows OpenAPI 3.1.1. [OpenAPI specification](https://spec.openapis.org/oas/v3.1.1.html)

### Error code vocabulary

Use lower snake case, with stable field issues distinct from the operation-wide error.

| Code | Status | Typical boundary |
| --- | --- | --- |
| invalid_request, invalid_query, cursor_mismatch | 400 | Malformed payload, unknown select key, incompatible cursor |
| session_required, session_expired | 401 | No valid session |
| access_denied, csrf_rejected, feature_disabled | 403 | Policy, unsafe origin or pending approval gate |
| source_unavailable | 404 | Absent or concealed record/version |
| state_conflict, duplicate_receipt, idempotency_conflict | 409 | Transition eligibility, receipt replay or reused key with different request |
| stale_version, precondition_required | 412, 428 respectively | Compare against authoritative resource version |
| request_too_large, media_type_unsupported | 413, 415 respectively | Staging/body enforcement |
| validation_failed | 422 | Array of field pointers, including invalid reference, chronology, range, currency or conditional fields |
| rate_limited, dependency_unavailable, internal_error | 429, 503, 500 respectively | External callers see generic diagnostics and a trace ID |

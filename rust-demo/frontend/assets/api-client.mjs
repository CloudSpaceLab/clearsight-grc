// The browser owns the session cookie. Only CSRF proofs live in this module.
const SAFE_METHODS = new Set(['GET', 'HEAD']);
const PATH = /^\/(?:[a-zA-Z0-9_-]+(?:\.[a-zA-Z0-9_-]+)*(?:\/[a-zA-Z0-9_-]+(?:\.[a-zA-Z0-9_-]+)*)*)?$/;
const CODE = /^[a-z0-9_.:-]{1,96}$/i;
const MESSAGES = {
  session_required: 'Sign in to continue.',
  session_expired: 'Your session has expired. Sign in again to continue.',
  access_denied: 'You do not have access to perform this action.',
  csrf_rejected: 'Refresh your session before trying again.',
  feature_disabled: 'This action is currently unavailable.',
  source_unavailable: 'This item is unavailable.',
  invalid_request: 'Check your entries and try again.',
  invalid_query: 'Check your search or filters and try again.',
  cursor_mismatch: 'Return to the first page and try again.',
  validation_failed: 'Check the highlighted fields.',
  state_conflict: 'This item has changed. Refresh it before trying again.',
  stale_version: 'This item has changed. Refresh it before trying again.',
  precondition_required: 'Reload this item before continuing.',
  request_too_large: 'The request is too large.',
  media_type_unsupported: 'This file format is unsupported.',
  rate_limited: 'Too many requests. Wait before trying again.',
  dependency_unavailable: 'ClearSight is temporarily unavailable.',
  network_error: 'ClearSight could not be reached. Check your connection.',
  timeout: 'The request took too long. Check its status before trying again.',
  cancelled: 'The request was cancelled.',
  invalid_response: 'ClearSight returned an unexpected response.',
  duplicate_submission: 'This action is already in progress.',
};

export class ApiError extends Error {
  constructor(code, { status = 0, fields = [], traceId, retryAfter } = {}) {
    super(Object.hasOwn(MESSAGES, code) ? MESSAGES[code] : 'This action could not be completed.');
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
    this.fields = fields;
    this.traceId = traceId;
    this.retryAfter = retryAfter;
  }
}

function requestUrl(origin, path, query) {
  if (typeof path !== 'string' || path.trim() !== path || !PATH.test(path)) throw new TypeError('Invalid API path');
  const url = new URL('/api/v1' + (path === '/' ? '' : path), origin);
  for (const [key, candidate] of Object.entries(query ?? {})) {
    const values = Array.isArray(candidate) ? candidate : [candidate];
    for (const value of values) {
      if (value == null) continue;
      if (!['string', 'number', 'boolean'].includes(typeof value)
          || (typeof value === 'number' && !Number.isFinite(value))) {
        throw new TypeError('Query values must be scalars');
      }
      url.searchParams.append(key, String(value));
    }
  }
  return url;
}

function mediaType(response) {
  return response.headers.get('content-type')?.split(';', 1)[0].trim().toLowerCase() ?? '';
}

async function httpError(response) {
  let problem;
  if (mediaType(response) === 'application/problem+json') {
    try {
      problem = await response.json();
    } catch (error) {
      if (!(error instanceof SyntaxError)) throw error;
    }
  }
  const defaults = {
    400: 'invalid_request', 401: 'session_required', 403: 'access_denied',
    404: 'source_unavailable', 409: 'state_conflict', 412: 'stale_version',
    413: 'request_too_large', 415: 'media_type_unsupported', 422: 'validation_failed',
    428: 'precondition_required', 429: 'rate_limited', 503: 'dependency_unavailable',
  };
  const fields = Array.isArray(problem?.errors) ? problem.errors.slice(0, 1000)
    .filter(field => typeof field?.pointer === 'string' && field.pointer.startsWith('/')
      && field.pointer.length <= 4000 && typeof field.code === 'string' && CODE.test(field.code)
      && typeof field.message === 'string')
    .map(({ pointer, code, message }) => ({ pointer, code, message: message.slice(0, 1000) })) : [];
  const trace = problem?.traceId ?? response.headers.get('x-request-id');
  const code = typeof problem?.code === 'string' && CODE.test(problem.code)
    ? problem.code : defaults[response.status] ?? 'request_failed';
  return new ApiError(code, {
    status: response.status,
    fields,
    traceId: typeof trace === 'string' && CODE.test(trace) ? trace : undefined,
    retryAfter: response.headers.get('retry-after') ?? undefined,
  });
}

function payload(body, format, headers) {
  if (body === undefined) return undefined;
  if (format === 'multipart' && body instanceof FormData) return body;
  if (format === 'bytes' && body instanceof Blob) {
    headers.set('Content-Type', 'application/octet-stream');
    return body;
  }
  if (format === 'json') {
    const serialized = JSON.stringify(body);
    if (serialized === undefined) throw new TypeError('Body must be JSON serializable');
    headers.set('Content-Type', 'application/json');
    return serialized;
  }
  throw new TypeError('Body does not match the API request media type');
}

async function responseBody(response, format, method, accept) {
  if (method === 'HEAD' || response.status === 204 || response.status === 205) return null;
  if (format === 'none') return null; // Includes accepted operations with an empty 202.
  if (format === 'file') {
    const actual = mediaType(response);
    const expected = accept?.split(',')[0].trim();
    if (!actual || actual === 'application/problem+json' || (expected && actual !== expected)) {
      throw new ApiError('invalid_response');
    }
    return response.blob();
  }
  if (format === 'text') return response.text();
  const type = mediaType(response);
  if (type === 'application/problem+json' || (type !== 'application/json' && !type.endsWith('+json'))) {
    throw new ApiError('invalid_response');
  }
  try {
    return await response.json();
  } catch (error) {
    if (error instanceof SyntaxError) throw new ApiError('invalid_response');
    throw error;
  }
}

export function createApiClient({
  origin = globalThis.location?.origin,
  fetchRequest = globalThis.fetch.bind(globalThis),
  timeoutMs = 15_000,
} = {}) {
  const base = new URL(origin);
  if (!['http:', 'https:'].includes(base.protocol) || base.username || base.password) {
    throw new TypeError('ClearSight requires an HTTP(S) origin');
  }
  const events = new EventTarget();
  const inFlight = new Set();
  let requestsPending = 0;
  let sessionToken;
  let preAuthToken;
  let epoch = 0;
  let sessionNoticeSent = false;

  function updatePending(delta) {
    requestsPending += delta;
    events.dispatchEvent(new CustomEvent('pendingchange', { detail: requestsPending }));
  }

  function applyIdentity(change, data, startedAt) {
    if (!change) return;
    // A completed cookie-changing identity operation wins over an older read's
    // rejection, even when that rejection arrived first.
    if ((change === 'refresh' || change === 'bootstrap') && startedAt !== epoch) return;
    if (change !== 'clear' && (typeof data?.csrfToken !== 'string'
        || !/^[\x21-\x7e]{1,1024}$/.test(data.csrfToken))) throw new ApiError('invalid_response');
    if (change === 'bootstrap') {
      const expiresAt = Date.parse(data.expiresAt);
      if (!Number.isFinite(expiresAt)) throw new ApiError('invalid_response');
      preAuthToken = { token: data.csrfToken, expiresAt };
    } else if (change === 'refresh') {
      sessionToken = data.csrfToken;
      sessionNoticeSent = false;
    } else {
      epoch++;
      sessionToken = change === 'session' ? data.csrfToken : undefined;
      preAuthToken = undefined;
      sessionNoticeSent = false;
    }
  }

  function rejectIdentity(error, access, startedAt, attemptedProof) {
    if (startedAt !== epoch) return;
    if (error.status === 401 && access === 'session') {
      sessionToken = undefined;
      if (sessionNoticeSent) return;
      sessionNoticeSent = true;
      epoch++; // Discard readSession results from before the rejection.
      events.dispatchEvent(new CustomEvent('sessionexpired', { detail: error }));
    }
    if (error.status === 403) {
      if (error.code === 'csrf_rejected' && attemptedProof !== null) {
        // Pre-auth proof failures are independent of the authenticated session.
        // A response using an older proof cannot invalidate a replacement proof.
        if (access === 'public' && preAuthToken?.token === attemptedProof) preAuthToken = undefined;
        if (access === 'session' && sessionToken === attemptedProof) sessionToken = undefined;
      }
      events.dispatchEvent(new CustomEvent('forbidden', { detail: error }));
    }
  }

  async function request(path, {
    method = 'GET', query, body, requestType = 'json', responseType = 'json',
    access = 'session', identity, timeout = timeoutMs, signal, submissionKey,
    ifMatch, idempotencyKey, accept,
  } = {}) {
    if (!['GET', 'HEAD', 'POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
      throw new TypeError('Unsupported API method');
    }
    if (!Number.isFinite(timeout) || timeout <= 0) throw new TypeError('Invalid request timeout');
    const url = requestUrl(base.origin, path, query);
    const headers = new Headers({ Accept: accept ?? 'application/json, application/problem+json' });
    if (ifMatch !== undefined) headers.set('If-Match', ifMatch);
    if (idempotencyKey !== undefined) headers.set('Idempotency-Key', idempotencyKey);
    if (!SAFE_METHODS.has(method)) {
      const token = access === 'public'
        ? (preAuthToken?.expiresAt > Date.now() ? preAuthToken.token : undefined)
        : sessionToken;
      if (!token) throw new ApiError(access === 'public' ? 'csrf_rejected' : 'session_required');
      headers.set('X-CSRF-Token', token);
    }
    const bytes = payload(body, requestType, headers);
    if (SAFE_METHODS.has(method) && bytes !== undefined) throw new TypeError('Read requests cannot carry a body');
    if (signal?.aborted) throw new ApiError('cancelled');
    if (submissionKey !== undefined && inFlight.has(submissionKey)) {
      throw new ApiError('duplicate_submission');
    }
    if (submissionKey !== undefined) inFlight.add(submissionKey);
    const controller = new AbortController();
    const cancel = () => controller.abort();
    signal?.addEventListener('abort', cancel, { once: true });
    let expired = false;
    const timer = setTimeout(() => {
      if (controller.signal.aborted) return;
      expired = true;
      controller.abort();
    }, timeout);
    const startedAt = epoch;
    updatePending(1);
    try {
      const response = await fetchRequest(url, {
        method, headers, body: bytes, signal: controller.signal,
        mode: 'same-origin', credentials: 'same-origin', redirect: 'error', cache: 'no-store',
      });
      if (!response.ok) {
        const error = await httpError(response);
        rejectIdentity(error, access, startedAt, headers.get('x-csrf-token'));
        throw error;
      }
      const data = await responseBody(response, responseType, method, accept);
      applyIdentity(identity, data, startedAt);
      return {
        data,
        status: response.status,
        etag: response.headers.get('etag'),
        disposition: response.headers.get('content-disposition'),
      };
    } catch (error) {
      if (controller.signal.aborted) throw new ApiError(expired ? 'timeout' : 'cancelled');
      if (error instanceof ApiError) throw error;
      throw new ApiError('network_error');
    } finally {
      clearTimeout(timer);
      signal?.removeEventListener('abort', cancel);
      if (submissionKey !== undefined) inFlight.delete(submissionKey);
      updatePending(-1);
    }
  }
  return { request, events, get pending() { return requestsPending; } };
}

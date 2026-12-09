import assert from 'node:assert/strict';
import { test } from 'node:test';
import { ApiError, createApiClient } from '../../frontend/assets/api-client.mjs';
import { getApiInfo } from '../../frontend/assets/api-foundation.mjs';
import { authBootstrap, login, logout, readSession, requestPasswordReset } from '../../frontend/assets/api-auth.mjs';
import { downloadDocumentVersion, uploadBytes } from '../../frontend/assets/api-documents.mjs';
import { pageQuery } from '../../frontend/assets/api-pagination.mjs';
import { saveDownload } from '../../frontend/assets/api-files.mjs';
import { bindApiFeedback, saveApiForm } from '../../frontend/assets/api-ui.mjs';

const origin = 'https://clearsight.example.invalid';
const json = (value, init = {}) => Response.json(value, init);
const issue = (status, code, extra = {}) => new Response(JSON.stringify({
  status, code, traceId: 'test-trace', ...extra,
}), { status, headers: { 'content-type': 'application/problem+json' } });
const noBody = status => new Response(null, { status });
const bootstrap = () => json({ csrfToken: 'pre-auth-proof', expiresAt: new Date(Date.now() + 60_000).toISOString() });

test('same-origin fetch, query encoding, and redirects', async () => {
  const client = createApiClient({ origin, fetchRequest: async (url, options) => {
    assert.equal(url.origin, origin);
    assert.equal(url.pathname, '/api/v1');
    assert.equal(options.credentials, 'same-origin');
    assert.equal(options.mode, 'same-origin');
    assert.equal(options.redirect, 'error');
    assert.equal(options.cache, 'no-store');
    assert.equal(options.headers.get('cookie'), null);
    assert.equal(url.searchParams.get('q'), '<literal>&#');
    assert.deepEqual(url.searchParams.getAll('tag'), ['a', 'b']);
    return json({ apiVersion: 'v1' }, { headers: { etag: '"version"' } });
  } });
  const response = await getApiInfo(client, { query: { q: '<literal>&#', tag: ['a', 'b'] } });
  assert.equal(response.data.apiVersion, 'v1');
  assert.equal(response.etag, '"version"');
  for (const path of ['//bad.invalid', '/../admin', '/%2e%2e/private', '/bad\\path', '/path\n']) {
    await assert.rejects(client.request(path), TypeError);
  }
  assert.throws(() => uploadBytes(client, {
    params: { uploadId: '../elsewhere' }, body: new Blob(),
  }), TypeError);
});

test('CSRF bootstrap, session rotation, logout, and distinct public rejection', async () => {
  let count = 0;
  const queue = [
    bootstrap(),
    issue(401, 'invalid_credentials'),
    json({ actor: {}, csrfToken: 'session-proof' }),
    bootstrap(),
    noBody(202),
    noBody(204),
  ];
  const client = createApiClient({ origin, fetchRequest: async (url, request) => {
    const token = request.headers.get('x-csrf-token');
    if ([1, 2, 4].includes(count)) assert.equal(token, 'pre-auth-proof');
    if (count === 5) assert.equal(token, 'session-proof');
    if (count === 2) assert.equal(JSON.parse(request.body).email, 'person@example.invalid');
    if (count === 4) assert.equal(url.pathname, '/api/v1/auth/password-reset-requests');
    return queue[count++];
  } });
  let notices = 0;
  client.events.addEventListener('sessionexpired', () => notices++);
  await assert.rejects(login(client, { body: {} }), { code: 'csrf_rejected' });
  await authBootstrap(client);
  await assert.rejects(login(client, { body: {} }), { status: 401 });
  assert.equal(notices, 0);
  await login(client, { body: { email: 'person@example.invalid' } });
  await assert.rejects(requestPasswordReset(client, { body: {} }), { code: 'csrf_rejected' });
  await authBootstrap(client);
  assert.equal((await requestPasswordReset(client, { body: {} })).data, null);
  await logout(client);
  await assert.rejects(logout(client), { code: 'session_required' });
  assert.equal(count, queue.length);
});

test('protected 401 deduplication, forbidden and server field issues', async () => {
  const replies = [
    json({ csrfToken: 'session' }), issue(401, 'session_expired'), issue(401, 'session_expired'),
    issue(403, 'access_denied'), issue(422, 'validation_failed', {
      detail: 'not presented', errors: [{ pointer: '/title', code: 'required', message: '<b>Value</b>' }],
    }),
  ];
  const client = createApiClient({ origin, fetchRequest: async () => replies.shift() });
  const notices = [];
  for (const event of ['sessionexpired', 'forbidden']) {
    client.events.addEventListener(event, () => notices.push(event));
  }
  await readSession(client);
  await assert.rejects(client.request('/workspace'), { code: 'session_expired' });
  await assert.rejects(client.request('/workspace'), { code: 'session_expired' });
  await assert.rejects(client.request('/workspace'), { status: 403 });
  await assert.rejects(client.request('/workspace'), error => {
    assert.equal(error.traceId, 'test-trace');
    assert.equal(error.fields[0].message, '<b>Value</b>');
    assert.notEqual(error.message, 'not presented');
    return error.code === 'validation_failed';
  });
  assert.deepEqual(notices, ['sessionexpired', 'forbidden']);
});

test('a late 401 cannot clear a freshly rotated session', async () => {
  let finish;
  const client = createApiClient({ origin, fetchRequest: async (url, options) => {
    if (url.pathname.endsWith('/auth/bootstrap')) return bootstrap();
    if (options.method === 'POST' && url.pathname.endsWith('/auth/session')) {
      return json({ csrfToken: 'new-session' });
    }
    if (options.method === 'DELETE') {
      assert.equal(options.headers.get('x-csrf-token'), 'new-session');
      return noBody(204);
    }
    return new Promise(resolve => { finish = resolve; });
  } });
  let notices = 0;
  client.events.addEventListener('sessionexpired', () => notices++);
  const old = assert.rejects(client.request('/workspace'), { code: 'session_expired' });
  await authBootstrap(client);
  await login(client, { body: {} });
  finish(issue(401, 'session_expired'));
  await old;
  await logout(client);
  assert.equal(notices, 0);
});

test('duplicate guard, pending counts, abort and network failures', async () => {
  let finish;
  const client = createApiClient({ origin, fetchRequest: async () => new Promise(resolve => { finish = resolve; }) });
  const pending = [];
  client.events.addEventListener('pendingchange', ({ detail }) => pending.push(detail));
  const first = client.request('/workspace', { submissionKey: 'load' });
  await assert.rejects(client.request('/workspace', { submissionKey: 'load' }), { code: 'duplicate_submission' });
  finish(json({ workspace: true }));
  await first;
  assert.deepEqual(pending, [1, 0]);
  const wait = createApiClient({
    origin,
    fetchRequest: async (_url, { signal }) => new Promise((_, reject) => {
      signal.addEventListener('abort', () => reject(signal.reason), { once: true });
    }),
  });
  await assert.rejects(wait.request('/workspace', { timeout: 10 }), { code: 'timeout' });
  const controller = new AbortController();
  const cancelled = wait.request('/workspace', { signal: controller.signal });
  controller.abort();
  await assert.rejects(cancelled, { code: 'cancelled' });
  assert.equal(wait.pending, 0);
  const offline = createApiClient({ origin, fetchRequest: async () => { throw new TypeError('offline'); } });
  await assert.rejects(offline.request('/workspace'), { code: 'network_error' });
});

test('multipart boundaries and the separate staged upload contract', async () => {
  const form = new FormData();
  form.append('file', new Blob(['one']), 'test.txt');
  let called = 0;
  const client = createApiClient({ origin, fetchRequest: async (url, request) => {
    called++;
    if (called === 1) return json({ csrfToken: 'session' });
    if (called === 2) {
      assert.equal(request.body, form);
      const wire = new Request(url, request);
      assert.match(wire.headers.get('content-type'), /^multipart\/form-data; boundary=/);
      return json({ ok: true });
    }
    assert.equal(request.headers.get('content-type'), 'application/octet-stream');
    assert.equal(request.headers.get('if-match'), '"record"');
    assert.equal(request.headers.get('idempotency-key'), 'operation-key');
    assert.equal(request.headers.get('x-csrf-token'), 'session');
    assert.equal(await request.body.text(), 'two');
    return json({ accepted: true });
  } });
  await readSession(client);
  await client.request('/future-multipart', { method: 'POST', requestType: 'multipart', body: form });
  await uploadBytes(client, {
    params: { uploadId: 'upload-1' }, body: new Blob(['two'], { type: 'text/plain' }),
    ifMatch: '"record"', idempotencyKey: 'operation-key',
  });
  assert.equal(called, 3);
});

test('opaque cursors and downloads retain safe attachment metadata', async t => {
  const cursor = '0/+= opaque';
  assert.deepEqual(pageQuery({ status: 'open', cursor: 'old' }), { status: 'open' });
  assert.deepEqual(pageQuery({ status: 'open' }, cursor), { status: 'open', cursor });
  assert.throws(() => pageQuery({}, ''), TypeError);

  const client = createApiClient({ origin, fetchRequest: async () => new Response('file', {
    headers: {
      'content-type': 'application/octet-stream',
      'content-disposition': "attachment; filename*=UTF-8''..%2Freport.csv",
    },
  }) });
  const downloaded = await downloadDocumentVersion(client, { params: { versionId: 'v-1' } });
  assert.equal(await downloaded.data.text(), 'file');
  const anchor = { click() {}, remove() {} };
  t.mock.method(URL, 'createObjectURL', () => 'blob:test');
  t.mock.method(URL, 'revokeObjectURL', () => {});
  t.mock.timers.enable({ apis: ['setTimeout'] });
  globalThis.document = { createElement: () => anchor, body: { append() {} } };
  try {
    saveDownload(downloaded);
    assert.equal(anchor.download, '_report.csv');
    assert.equal(anchor.href, 'blob:test');
    t.mock.timers.tick(1000);
    assert.equal(URL.revokeObjectURL.mock.callCount(), 1);
  } finally {
    delete globalThis.document;
  }
});

test('the UI bridge uses existing feedback and keeps a rejected modal open', async () => {
  let visible;
  globalThis.ui211FormError = (form, message, issues) => { visible = { form, message, issues }; };
  globalThis.CSS = { escape: value => value };
  const form = {};
  const field = {
    form, id: '', attributes: new Map(), focused: false,
    getAttribute(name) { return this.attributes.get(name) ?? null; },
    setAttribute(name, value) { this.attributes.set(name, value); },
    removeAttribute(name) { this.attributes.delete(name); },
    focus() { this.focused = true; },
  };
  try {
    const fields = new Map([['/title', field]]);
    const saved = await saveApiForm(form, fields, async () => {
      throw new ApiError('validation_failed', {
        fields: [{ pointer: '/title', code: 'required', message: 'Enter a title' }],
      });
    });
    assert.equal(saved, false);
    assert.equal(visible.issues[0].selector, '#api-field-1');
    assert.equal(field.getAttribute('aria-invalid'), 'true');
    assert.equal(field.focused, true);
    assert.equal(await saveApiForm(form, fields, async () => {}), true);
    assert.equal(field.getAttribute('aria-invalid'), null);

    const status = { textContent: 'Ready' };
    const client = createApiClient({ origin, fetchRequest: async () => {
      assert.equal(status.textContent, 'Loading…');
      return json({ ready: true });
    } });
    const release = bindApiFeedback(client, { status });
    await client.request('/');
    assert.equal(status.textContent, 'Ready');
    release();
  } finally {
    delete globalThis.ui211FormError;
    delete globalThis.CSS;
  }
});

test('successful login wins when an earlier private request fails during sign-in', async () => {
  let finishLogin;
  let finishRead;
  const client = createApiClient({ origin, fetchRequest: async (url, options) => {
    if (url.pathname.endsWith('/auth/bootstrap')) return bootstrap();
    if (options.method === 'POST') return new Promise(resolve => { finishLogin = resolve; });
    if (options.method === 'DELETE') {
      assert.equal(options.headers.get('x-csrf-token'), 'fresh');
      return noBody(204);
    }
    return new Promise(resolve => { finishRead = resolve; });
  } });
  const previous = assert.rejects(client.request('/workspace'), { code: 'session_expired' });
  await authBootstrap(client);
  const signingIn = login(client, { body: {} });
  finishRead(issue(401, 'session_expired'));
  await previous;
  finishLogin(json({ csrfToken: 'fresh' }));
  await signingIn;
  await logout(client);
});

test('a pre-auth CSRF rejection does not suppress an authenticated session expiry', async () => {
  let finishRead;
  const client = createApiClient({ origin, fetchRequest: async (url, options) => {
    if (url.pathname.endsWith('/auth/bootstrap')) return bootstrap();
    if (options.method === 'POST') return issue(403, 'csrf_rejected');
    if (url.pathname.endsWith('/auth/session')) return json({ csrfToken: 'signed-in-proof' });
    return new Promise(resolve => { finishRead = resolve; });
  } });
  let notices = 0;
  client.events.addEventListener('sessionexpired', () => notices++);
  await readSession(client);
  await authBootstrap(client);
  const pendingRead = assert.rejects(client.request('/workspace'), { status: 401 });
  await assert.rejects(requestPasswordReset(client, { body: {} }), { code: 'csrf_rejected' });
  finishRead(issue(401, 'session_expired'));
  await pendingRead;
  assert.equal(notices, 1);
  await assert.rejects(logout(client), { code: 'session_required' });
});

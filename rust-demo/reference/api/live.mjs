import assert from 'node:assert/strict';
import { createApiClient } from '../../frontend/assets/api-client.mjs';
import { getApiInfo, getFoundationOpenApi } from '../../frontend/assets/api-foundation.mjs';

const origin = process.env.CLEARSIGHT_API_ORIGIN ?? 'http://127.0.0.1:8080';
const client = createApiClient({ origin, timeoutMs: 3000 });
const info = await getApiInfo(client);
assert.equal(info.status, 200);
assert.equal(info.data.apiVersion, 'v1');
assert.equal(info.data.openApiUrl, '/api/v1/openapi.yaml');
assert.match((await getFoundationOpenApi(client)).data, /^openapi: 3\.1\.1/m);
await assert.rejects(client.request('/phase7-smoke-missing', { access: 'public' }),
  error => error.status === 404 && error.code === 'source_unavailable' && Boolean(error.traceId));
for (const asset of ['api-client.mjs', 'api-operation.mjs', 'api-foundation.mjs']) {
  const response = await fetch(new URL('/assets/' + asset, origin), { redirect: 'error' });
  assert.equal(response.status, 200);
  assert.match(response.headers.get('content-type'), /^text\/javascript/);
  await response.text();
}
console.log('Rust API metadata, OpenAPI, problem responses, and JavaScript module MIME checks passed.');

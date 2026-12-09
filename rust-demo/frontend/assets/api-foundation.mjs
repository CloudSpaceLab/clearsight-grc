// Endpoints exposed by the running Rust foundation contract.
import { operation } from './api-operation.mjs';

export const getApiInfo = operation('GET', '/', { access: 'public' });
export const getFoundationOpenApi = operation('GET', '/openapi.yaml', {
  access: 'public', responseType: 'text', accept: 'application/yaml',
});

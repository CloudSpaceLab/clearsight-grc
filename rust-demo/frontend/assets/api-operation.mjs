const PATH_VALUE = /^[a-zA-Z0-9_-]+$/;

// The descriptor is generated from OpenAPI. Callers supply only operation inputs.
export function operation(method, template, spec = {}) {
  return (client, {
    params = {}, query, body, timeout, signal, submissionKey, ifMatch, idempotencyKey,
  } = {}) => {
    const path = template.replace(/\{([^}]+)\}/g, (_, name) => {
      const value = params[name];
      if (typeof value !== 'string' || value.trim() !== value || !PATH_VALUE.test(value)) {
        throw new TypeError('Invalid path parameter: ' + name);
      }
      return value;
    });
    if (spec.requestType && body === undefined) throw new TypeError('An API request body is required');
    if (!spec.requestType && body !== undefined) throw new TypeError('This operation has no request body');
    return client.request(path, {
      ...spec, method, query, body, timeout, signal, ifMatch, idempotencyKey,
      // A second cookie-changing identity operation cannot race the first.
      submissionKey: spec.identity ? 'identity' : submissionKey,
    });
  };
}

import { ApiError } from './api-client.mjs';

const lastIssues = new WeakMap();
let fieldId = 0;

function notice(message) {
  if (typeof globalThis.toast === 'function') globalThis.toast(message);
}

export function bindApiFeedback(client, { region, status, onSessionExpired } = {}) {
  const busyBefore = region?.getAttribute('aria-busy');
  const textBefore = status?.textContent;
  function busy() {
    if (region) region.setAttribute('aria-busy', String(client.pending > 0));
    if (status) status.textContent = client.pending ? 'Loading…' : textBefore;
  }
  const expiry = ({ detail }) => {
    if (onSessionExpired) onSessionExpired(detail);
    else notice(detail.message);
  };
  client.events.addEventListener('pendingchange', busy);
  client.events.addEventListener('sessionexpired', expiry);
  busy();
  return () => {
    client.events.removeEventListener('pendingchange', busy);
    client.events.removeEventListener('sessionexpired', expiry);
    if (region && busyBefore === null) region.removeAttribute('aria-busy');
    else if (region) region.setAttribute('aria-busy', busyBefore);
    if (status) status.textContent = textBefore;
  };
}

export function clearApiValidation(form) {
  for (const [field, previous] of lastIssues.get(form) ?? []) {
    if (previous === null) field.removeAttribute('aria-invalid');
    else field.setAttribute('aria-invalid', previous);
  }
  lastIssues.delete(form);
}

// Pass the existing modal's form and explicit JSON Pointer -> field bindings.
// The existing renderer escapes issue text. Server-provided selectors are never used.
export function showApiError(error, { form, fields = new Map() } = {}) {
  if (error instanceof ApiError && error.code === 'cancelled') return;
  const message = error instanceof ApiError ? error.message : 'This action could not be completed.';
  if (!form || typeof globalThis.ui211FormError !== 'function') {
    notice(message);
    return;
  }
  clearApiValidation(form);
  const invalid = new Map();
  const issues = (error instanceof ApiError ? error.fields : []).map(issue => {
    const field = fields.get(issue.pointer);
    if (!field || field.form !== form) return { message: issue.message };
    if (!invalid.has(field)) invalid.set(field, field.getAttribute('aria-invalid'));
    field.setAttribute('aria-invalid', 'true');
    if (!field.id) field.id = 'api-field-' + ++fieldId;
    const selector = '#' + CSS.escape(field.id);
    return { message: issue.message, selector };
  });
  lastIssues.set(form, invalid);
  globalThis.ui211FormError(form, message, issues);
  invalid.keys().next().value?.focus();
}

// Call from the existing openDialog save callback. Its async guard owns loading,
// duplicate clicks, and keeping a rejected form open with its entries intact.
export async function saveApiForm(form, fields, submit) {
  clearApiValidation(form);
  try {
    await submit();
    return true;
  } catch (error) {
    showApiError(error, { form, fields });
    return false;
  }
}

// Reuse the shell action guard for buttons outside an async modal.
export function runApiAction(button, submit) {
  return globalThis.ui211RunAction(async () => {
    try {
      return await submit();
    } catch (error) {
      showApiError(error);
      return false;
    }
  }, button);
}

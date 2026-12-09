import { createApiClient } from './api-client.mjs';
import { authBootstrap, login, logout, readSession } from './api-auth.mjs';

const client = createApiClient();

/* A visitor sent here from a protected page carries the route they asked for in
 * the fragment, e.g. /login#/inbox. Returning them to it after sign-in keeps
 * deep links and bookmarks working. Only a plain in-app route is honoured, so a
 * crafted link cannot turn this into an open redirect. */
const APP_ROUTE = /^#\/[A-Za-z0-9][A-Za-z0-9_-]{0,63}(\?[A-Za-z0-9_\-=&%.,:+]{0,512})?$/;

function intendedRoute() {
  const hash = window.location.hash;
  return APP_ROUTE.test(hash) ? '/' + hash : '/';
}
const status = document.querySelector('#status');
const form = document.querySelector('#login-form');

function show(message) {
  status.textContent = message;
  status.hidden = false;
}

if (form) {
  const button = form.querySelector('button');
  form.addEventListener('submit', async event => {
    event.preventDefault();
    if (button.disabled) return;
    button.disabled = true;
    status.hidden = true;
    try {
      await authBootstrap(client);
      await login(client, {
        body: { email: form.elements.email.value.trim(), password: form.elements.password.value },
      });
      window.location.replace(intendedRoute());
    } catch (error) {
      form.elements.password.value = '';
      show(error.status === 401 ? 'Check your email and password and try again.' : error.message);
    } finally {
      button.disabled = false;
    }
  });
} else {
  const logoutButton = document.querySelector('#logout');
  client.events.addEventListener('sessionexpired', () => window.location.replace('/login'));
  logoutButton.addEventListener('click', async () => {
    logoutButton.disabled = true;
    try {
      await logout(client);
      window.location.replace('/login');
    } catch (error) {
      show(error.message);
      logoutButton.disabled = false;
    }
  });

  async function load() {
    const loading = document.querySelector('#loading');
    try {
      await readSession(client);
      const { data } = await client.request('/me/live-workspace');
      document.querySelector('#actor').textContent = data.actor.name;
      document.querySelector('#organization').textContent = data.organization.name;
      const list = document.querySelector('#locations');
      list.replaceChildren(...data.locations.map(location => {
        const entry = document.createElement('li');
        entry.textContent = location.name;
        return entry;
      }));
      document.querySelector('#empty-locations').hidden = data.locations.length !== 0;
      document.querySelector('#workspace-data').hidden = false;
      logoutButton.hidden = false;
    } catch (error) {
      if (error.status !== 401) show(error.message);
    } finally {
      loading.hidden = true;
    }
  }

  window.addEventListener('pageshow', event => {
    if (event.persisted) window.location.reload();
  });
  load();
}

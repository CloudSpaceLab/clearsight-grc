/* Server-backed boot for the preserved ClearSight application.
 *
 * This replaces assets/bootstrap.js. The original file seeded every screen from
 * assets/seed.json and persisted edits to localStorage. Here the workspace
 * document is read from and written to MySQL over the authenticated API, so the
 * reference catalogue, the records and every edit live on the server.
 *
 * Nothing about rendering changes: the same global state object and the same
 * module init order drive the same markup. Only where that state comes from and
 * where it goes have moved.
 */
'use strict';
(() => {
  const HERE = document.currentScript?.src || '/assets/live-bootstrap.js';
  const loadModule = name => import(new URL(name, HERE).href);
  const SIGN_IN = '/login';
  /* Writes are coalesced so a burst of edits becomes one request. */
  const WRITE_DELAY_MS = 350;
  /* Demo keys from the original browser-storage build. Clearing them stops
   * stale local records from shadowing the server's document. */
  const LEGACY_KEYS = [
    'clearsight-v2.15-demo-20261121', 'clearsight-v2.14-demo-20261121',
    'clearsight-v2.13-demo-20261121', 'clearsight-v2.12-demo-20261121',
    'clearsight-v2.11-demo-20261121', 'clearsight-v2.10-demo-20261120',
    'clearsight-v2.9-demo-20261120', 'clearsight-v2.8-demo-20261120',
    'clearsight-v2.7-demo-20261113', 'clearsight-v2.6-demo-20261113',
    'clearsight-v2.5-demo-20261113',
  ];

  const app = document.querySelector('#app');

  /* Boot-time states reuse the application's own panel and notice styles, so no
   * new visual language is introduced. */
  function stage(title, message, retry) {
    if (!app) return;
    app.innerHTML = `<section class="panel"><div class="empty">
      <h3>${escape(title)}</h3><p>${escape(message)}</p>
      ${retry ? '<button type="button" class="btn primary" id="live-retry">Try again</button>' : ''}
    </div></section>`;
    if (retry) document.querySelector('#live-retry')?.addEventListener('click', () => location.reload());
  }

  function escape(value) {
    return String(value ?? '').replace(/[&<>"']/g, c =>
      ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
  }

  function toSignIn() {
    /* Carry the current route across, so signing in again returns the person to
     * the page they were on rather than to the workspace home. */
    location.replace(SIGN_IN + location.hash);
  }

  /* Replaces the contents of `target` with `source` while keeping every array
   * identity. Modules capture `CS_SEED.requirements`, `CS_SEED.questions`,
   * `CS_SEED.frameworks` and `CS_SEED.people` by reference at load time, so the
   * arrays must be refilled rather than reassigned. */
  function adopt(target, source) {
    for (const key of Object.keys(target)) {
      if (!Object.hasOwn(source, key)) delete target[key];
    }
    for (const [key, value] of Object.entries(source)) {
      const existing = target[key];
      if (Array.isArray(existing) && Array.isArray(value)) existing.splice(0, existing.length, ...value);
      else target[key] = value;
    }
  }

  async function boot() {
    stage('Loading your workspace', 'Reading your organization’s records.');

    for (const key of LEGACY_KEYS) {
      try { localStorage.removeItem(key); } catch { /* Private mode: nothing cached to clear. */ }
    }

    let client;
    let api;
    let auth;
    try {
      const [clientModule, authModule] = await Promise.all([
        loadModule('api-client.mjs'), loadModule('api-auth.mjs'),
      ]);
      api = clientModule;
      auth = authModule;
      client = clientModule.createApiClient();
    } catch {
      stage('ClearSight could not start', 'The application files could not be loaded.', true);
      return;
    }

    client.events.addEventListener('sessionexpired', toSignIn);

    let session;
    try {
      ({ data: session } = await auth.readSession(client));
    } catch (error) {
      if (error.status === 401) return toSignIn();
      stage('ClearSight is unavailable', error.message, true);
      return;
    }

    /* The organization, the acting person and the branch/department/unit tree
     * come from the identity tables, not from the document. */
    let workspace;
    try {
      ({ data: workspace } = await client.request('/me/live-workspace'));
    } catch (error) {
      if (error.status === 401) return toSignIn();
      stage('Your workspace could not be loaded', error.message, true);
      return;
    }

    let version = 0;
    let stored = null;
    try {
      const { data } = await client.request('/workspace/state');
      if (!Number.isSafeInteger(data?.version) || data.version < 0) throw new api.ApiError('invalid_response');
      version = data.version;
      stored = data.state;
    } catch (error) {
      if (error.status === 401) return toSignIn();
      stage('Your workspace could not be loaded', error.message, true);
      return;
    }

    /* A newly provisioned organization has no document yet. Establish the first
     * one from the bundled starting records, then keep reading from the server. */
    let seeding = false;
    if (stored === null) {
      stored = clone(CS_SEED);
      seeding = true;
    }
    if (typeof stored !== 'object' || Array.isArray(stored)) {
      stage('Your workspace could not be loaded', 'The stored workspace record is not usable.', true);
      return;
    }

    /* Point the reference catalogue and the live state at the server document. */
    adopt(CS_SEED, stored);

    /* `experience.js` declares the branch/department/unit tree as a literal.
     * Refill it from the `locations` table so the scope selectors, every
     * location label and every scope check read the database. The array is
     * refilled rather than reassigned because the module captured it. */
    if (Array.isArray(workspace.locations) && workspace.locations.length) {
      ORG.splice(0, ORG.length, ...workspace.locations.map(location => ({
        id: location.id, kind: location.kind, name: location.name,
        parent: location.parentId ?? null,
      })));
    }
    /* The organization name is stored in the identity tables; keep the
     * document's copy in step so both agree wherever either is read. */
    if (workspace.organization?.name) CS_SEED.organization = workspace.organization.name;
    REC_PEOPLE.splice(0, REC_PEOPLE.length,
      ...CS_SEED.people.map((name, index) => ({ id: 'USR-' + String(index + 1).padStart(2, '0'), name })));
    S = clone(stored);

    /* --- Persistence ------------------------------------------------------ */
    let dirty = seeding;
    let writing = false;
    let timer = null;
    let conflicted = false;
    /* While the init chain runs, writes are coalesced rather than sent per
     * change. After the first render every change is written straight away. */
    let booting = true;
    let saveState = 'idle';

    function setSaveState(next) {
      if (saveState === next) return;
      saveState = next;
      applyFooter();
    }

    async function flush() {
      if (writing || !dirty || conflicted) return;
      writing = true;
      dirty = false;
      setSaveState('saving');
      const sent = JSON.parse(JSON.stringify(S));
      try {
        const { data } = await client.request('/workspace/state', {
          method: 'PUT', body: { version, state: sent },
        });
        if (!Number.isSafeInteger(data?.version)) throw new api.ApiError('invalid_response');
        version = data.version;
        setSaveState('saved');
      } catch (error) {
        if (error.status === 401) return toSignIn();
        if (error.status === 409) {
          /* Another session saved first. Merging two divergent documents is not
           * safe, so the newer server copy wins and this tab reloads onto it. */
          conflicted = true;
          toast('Someone else updated this workspace. Reloading the latest records…');
          setTimeout(() => location.reload(), 1500);
          return;
        }
        dirty = true;
        setSaveState('error');
        toast(error.message);
      } finally {
        writing = false;
        if (dirty && !conflicted) schedule();
      }
    }

    function schedule() {
      clearTimeout(timer);
      timer = setTimeout(flush, WRITE_DELAY_MS);
    }

    /* The application calls save() synchronously from dozens of places and never
     * awaits it, so the replacement keeps that contract and persists in the
     * background. */
    window.save = function save() {
      dirty = true;
      setSaveState('saving');
      /* Write on the leading edge. Waiting out a debounce before the first
       * request loses the change when the page is left straight after a click,
       * which no unload hook can reliably rescue for a document this size.
       * Further changes while that request is in flight coalesce into the
       * trailing write started in flush()'s `finally`. */
      if (!writing && !conflicted && !booting) void flush();
      else schedule();
    };

    /* Backstop for a change that is still in flight when the page is left.
     * With leading-edge writes this is rarely the only chance to persist. */
    function flushOnUnload() {
      if (!dirty || conflicted) return;
      clearTimeout(timer);
      const body = JSON.stringify({ version, state: S });
      /* The Fetch standard caps a keepalive request at 64 KiB, and this
       * document is far larger, so keepalive is only usable for a small one.
       * A larger body goes as an ordinary request, which the browser may still
       * cancel; the leading-edge write is what actually makes this rare. */
      try {
        fetch('/api/v1/workspace/state', {
          method: 'PUT', keepalive: body.length <= 60_000,
          credentials: 'same-origin', cache: 'no-store',
          headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrfToken },
          body,
        }).catch(() => { /* The next load reads whatever the server committed. */ });
      } catch { /* Nothing further can be done while unloading. */ }
    }

    addEventListener('pagehide', flushOnUnload);
    addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'hidden') flushOnUnload();
    });

    /* --- Sign out --------------------------------------------------------- */
    /* The preserved application has no sign-out control because it had no
     * session. It is added to the sidebar footer beside "My access" and
     * "Settings", which is where this interface keeps account actions, using
     * the same `nav-link` class as those entries. That gives it the icon,
     * label, hover state and the responsive rules the other entries already
     * have: label-only collapse on tablet, and inclusion in the slide-out menu
     * on mobile, where the top bar hides the profile entirely.
     *
     * It is mounted after each render rather than edited into the shared
     * header markup, so no preserved file changes. */
    function mountSignOut() {
      const foot = document.querySelector('#app aside .side-foot');
      if (!foot || foot.querySelector('.live-sign-out')) return;

      const button = document.createElement('button');
      button.type = 'button';
      button.className = 'nav-link live-sign-out';
      button.title = 'Sign out';
      button.setAttribute('aria-label', 'Sign out');
      button.innerHTML = icon('lock');
      const label = document.createElement('span');
      label.textContent = 'Sign out';
      button.append(label);
      /* Neutralise the button defaults the `nav-link` class does not set, so it
       * sits flush with the anchors beside it. Set through the CSSOM, so no
       * stylesheet and no inline style attribute is involved. */
      Object.assign(button.style, {
        fontFamily: 'inherit', background: 'none', border: '1px solid transparent',
        width: '100%', textAlign: 'left', cursor: 'pointer',
      });

      button.addEventListener('click', async () => {
        if (button.disabled) return;
        button.disabled = true;
        label.textContent = 'Signing out…';
        try {
          /* Persist anything still pending before the session goes away. */
          clearTimeout(timer);
          if (dirty && !conflicted) await flush();
          await auth.logout(client);
        } catch (error) {
          if (error.status !== 401) {
            button.disabled = false;
            label.textContent = 'Sign out';
            toast(error.message);
            return;
          }
        }
        location.replace(SIGN_IN);
      });

      /* Above the build stamp, directly below Settings. */
      const stamp = foot.querySelector('.re212-build, .small');
      if (stamp) foot.insertBefore(button, stamp);
      else foot.append(button);
    }

    /* The page footer still carried the original build's claims: "no live
     * connections" and "Changes saved in this browser". Both became untrue when
     * the records moved to MySQL, and they are the main reason a person would
     * doubt that their work is being kept. The text is corrected after each
     * render and updated as writes happen, so saving is visible rather than
     * something to take on trust. Only text nodes are replaced. */
    function applyFooter() {
      const footer = document.querySelector('#app .page-footer');
      if (!footer) return;
      const parts = footer.querySelectorAll('span');
      const source = parts[0];
      if (source && source.textContent.includes('no live connections')) {
        source.textContent = source.textContent.replace('no live connections', 'records served from MySQL');
      }
      const status = parts[1];
      if (!status || status.firstChild?.nodeType !== Node.TEXT_NODE) return;
      const text = saveState === 'saving' ? 'Saving to the server…'
        : saveState === 'error' ? 'Not saved yet — retrying'
        : saveState === 'saved' ? `All changes saved to the server · revision ${version}`
        : `Loaded from the server · revision ${version}`;
      status.firstChild.nodeValue = text + ' · ';
    }

    /* The application shell writes the organization name and its initial into
     * its markup as literals (`app.js` and `role-experience.js`). They are
     * corrected from the database after each render, so the sidebar shows the
     * organization MySQL holds rather than the name the demo was written with.
     * Only text is replaced; no markup or styling changes. */
    function applyOrganization() {
      const name = workspace.organization?.name;
      if (!name) return;
      const chip = document.querySelector('#app aside .ix-sidebar-bank');
      if (chip) {
        const label = chip.querySelector('strong');
        if (label && label.textContent !== name) label.textContent = name;
        const mark = chip.querySelector('.bank-logo');
        if (mark) mark.textContent = name.trim().charAt(0).toUpperCase();
      }
      for (const node of document.querySelectorAll('#app .bank strong, #app .bank > span:last-child')) {
        if (node.textContent.trim() === 'Meridian Bank') node.textContent = name;
      }
    }

    /* `render()` rebuilds #app on every route change, so the control is
     * remounted alongside it. */
    const paint = window.render;
    window.render = function render(...args) {
      const result = paint.apply(this, args);
      applyOrganization();
      applyFooter();
      mountSignOut();
      return result;
    };

    /* --- Render ----------------------------------------------------------- */
    /* Same module init order as the original assets/bootstrap.js. */
    try {
      recordsInit(); docSeed(); ixInit(); gvInit(); inboxInit(); lossInit(); render();
    } catch (error) {
      stage('ClearSight could not start', 'The workspace loaded but a screen failed to render.', true);
      throw error;
    }

    /* The init chain is done, so later changes are written straight away. */
    booting = false;
    /* The init chain migrates older documents; persist any change it made. */
    if (dirty) void flush();
    applyFooter();
  }

  boot();
})();

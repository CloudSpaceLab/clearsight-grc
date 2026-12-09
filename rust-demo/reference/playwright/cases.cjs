'use strict';

const assert = require('node:assert/strict');
const entries = require('../../frontend/docs/route-manifest.json');
const upstreamCases = require('../../frontend/tests/routes-v215-results.json').results;

const profiles = {
  desktop: { viewport: { width: 1440, height: 1000 }, hasTouch: false, isMobile: false },
  tablet: { viewport: { width: 768, height: 1024 }, hasTouch: true, isMobile: true },
  mobile: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true },
};
const themes = ['light', 'dark'];
const routeOf = route => route.split('?')[0];
const entryFile = Object.fromEntries(Object.entries(entries).map(([file, route]) => [route, file + '.html']));
const action = name => '[data-action="' + name + '"]';
const click = name => ({ kind: 'click', selector: action(name) });
const fill = (selector, value) => ({ kind: 'fill', selector, value });
const visible = selector => ({ kind: 'visible', selector });
const selectIndex = (selector, index) => ({ kind: 'select', selector, index });

const routeFixtures = {
  assessment: 'named-response',
  'form-response': 'form-response',
  'vendor-onboarding': 'vendor-dossier',
  'role-change-review': 'role-change',
  'approval-request': 'approval-request',
  approval: 'approval-review',
  'assessment-review': 'submitted-response',
  'assessment-history': 'response-history',
  'activity-version': 'processing-version',
  'activity-wizard': 'activity-draft',
  'case-intake': 'case-draft',
  'dpia-wizard': 'dpia-draft',
  'kri-cycle': 'kri-draft',
  'loss-intake': 'loss-draft',
  'report-builder': 'report-draft',
  'report-pack': 'report-pack',
  setup: 'setup-draft',
  'vendor-intake': 'vendor-draft',
  'external-assessment-request': 'external-request',
  'work-item': 'work-item',
};
const routeActors = {
  assessment: 'USR-05',
  'form-response': 'USR-05',
  'assessment-history': 'USR-05',
  'activity-wizard': 'USR-02',
  'case-intake': 'USR-02',
  'dpia-wizard': 'USR-02',
  'kri-cycle': 'USR-02',
  'loss-intake': 'USR-02',
  'report-builder': 'USR-02',
  'report-pack': 'USR-02',
  setup: 'USR-02',
  'vendor-intake': 'USR-02',
  'external-assessment-request': 'USR-05',
};
const routeCases = upstreamCases.filter(c => c.kind === 'entry').map(c => {
  const route = routeOf(c.route);
  return {
    id: route, category: 'pages', entry: entryFile[route], route: c.route,
    actor: routeActors[route] || c.actor, fixture: routeFixtures[route],
    profiles: Object.keys(profiles), themes,
  };
});
assert.deepEqual(new Set(routeCases.map(c => c.id)), new Set(Object.values(entries)));

function state(id, route, options = {}) {
  return {
    id, route, category: 'states', entry: options.entry || entryFile[routeOf(route)] || 'index.html',
    actor: 'USR-02', profiles: Object.keys(profiles), themes: ['light'], ...options,
  };
}

const releaseVariants = upstreamCases.filter(c => c.kind !== 'entry').map((c, i) =>
  state('release-' + String(i + 1).padStart(2, '0') + '-' + routeOf(c.route), c.route, {
    actor: c.actor, blocked: c.kind === 'blocked role boundary',
  }));

const states = [
  state('standalone-default', 'my-workspace', { entry: 'clearsight-v2-demo.html', defaultEntry: true }),
  state('index-default', 'my-workspace', { entry: 'index.html', defaultEntry: true }),
  state('dashboard-default', 'home', { defaultEntry: true }),
  state('unknown-route', 'missing-baseline-route', { expectedRoute: 'not-found' }),
  state('mobile-navigation-open', 'my-workspace', {
    profiles: ['mobile'], themes, steps: [click('menu'), visible('.sidebar[role=dialog]')], viewportOnly: true,
  }),
  state('workspace-display-modal', 'my-workspace', {
    themes, steps: [click('pd213-display'), visible('#dialog[open]')], viewportOnly: true,
  }),
  state('global-search-starting-points', 'my-workspace', {
    steps: [click('search'), visible('#global-results [data-ui211-search]')], viewportOnly: true,
  }),
  state('global-search-results', 'my-workspace', {
    themes, steps: [click('search'), fill('#global-query', 'risk'), visible('#global-results [data-ui211-search]')],
    viewportOnly: true,
  }),
  state('global-search-empty', 'my-workspace', {
    steps: [click('search'), fill('#global-query', 'no-record-for-baseline-2026')], viewportOnly: true,
  }),
  state('scope-options', 'home', {
    steps: [selectIndex('#scope-branch', 1), visible('#scope-department')], viewportOnly: true,
  }),
  state('work-action-modal', 'work', {
    themes, steps: [click('new-action'), visible('#dialog[open]')], viewportOnly: true,
  }),
  state('work-action-dirty-discard', 'work', {
    themes, steps: [click('new-action'), fill('#dialog [name=title]', 'Baseline draft'), { kind: 'press', key: 'Escape' }, visible('#ui211-discard')],
    viewportOnly: true,
  }),
  state('report-methodology-expanded', 'reports?view=quality', {
    steps: [{ kind: 'click', selector: 'details.br-method summary' }, visible('details.br-method[open]')],
  }),
  state('report-save-view-modal', 'reports?view=executive', {
    steps: [click('ix-save-view'), visible('#dialog[open]')], viewportOnly: true,
  }),
  state('loss-report-pending-edits', 'loss-insights', {
    themes, steps: [selectIndex('#loss-report-filters [name=basis]', 1),
      visible('[data-sa215-filter-status]')], viewportOnly: true,
  }),
  state('document-folder-with-selection', 'documents', {
    steps: [{ kind: 'click', selector: '[data-action=doc-folder][data-id=F-COMPLIANCE]' },
      { kind: 'check', selector: '[data-doc-select]:enabled' }], viewportOnly: true,
  }),
  state('document-policy-preview', 'document?id=DOC-SAMPLE-POLICY', { themes }),
  state('document-upload-form', 'document-upload', { actor: 'USR-02', themes }),
  state('document-comparison', 'document?id=DOC-SAMPLE-KRI&tab=compare', { fixture: 'document-comparison', themes }),
  state('assessment-form-editable', 'assessment', { actor: 'USR-05', fixture: 'named-response', themes }),
  state('assessment-review-submitted', 'assessment-review', { actor: 'USR-03', fixture: 'submitted-response' }),
  state('external-request-prepared', 'external-assessment-request', { actor: 'USR-05', fixture: 'external-request', themes }),
  state('external-recipient', 'external-assessment-request', {
    actor: 'USR-05', fixture: 'external-recipient', themes, expectedRoute: 'external-recipient',
  }),
  state('inbox-selection', 'inbox', {
    steps: [{ kind: 'check', selector: 'input[data-n-select]' }], viewportOnly: true,
  }),
  state('inbox-unread', 'inbox?tab=unread'),
  state('inbox-mentions', 'inbox?tab=mentions'),
  state('inbox-snoozed', 'inbox?tab=snoozed'),
  state('inbox-archived', 'inbox?tab=archive'),
  state('program-requirements', 'program?id=PRG-104&tab=requirements'),
  state('program-documents-tab', 'program?id=PRG-104&tab=evidence'),
  state('program-monitoring', 'program?id=PRG-104&tab=monitoring'),
  state('program-activity', 'program?id=PRG-104&tab=activity'),
  state('forms-question-library', 'forms?tab=questions'),
  state('privacy-register', 'privacy?tab=register'),
  state('privacy-assessments', 'privacy?tab=dpia'),
  state('privacy-case-decision', 'privacy-case?id=PRIV-REQ-01&tab=decision'),
  state('privacy-processing-revision', 'activity-version?id=ROPA-02&revision=1'),
  state('work-overdue-filter', 'work?owner=me&lane=overdue'),
  state('work-task-return-context', 'work-item?id=ACT-01&owner=all&lane=overdue'),
  state('report-compact-desktop', 'reports?view=executive', { density: 'compact', profiles: ['desktop'], themes }),
];

module.exports = { entries, profiles, themes, scenarios: [...routeCases, ...releaseVariants, ...states], action };

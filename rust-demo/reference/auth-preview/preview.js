'use strict';

const panels = new Map(
  [...document.querySelectorAll('[data-view]')].map(panel => [panel.dataset.view, panel]),
);
const links = document.querySelectorAll('.preview-nav a');
const themeButton = document.querySelector('#theme-toggle');

function showPanel(moveFocus) {
  const requestedView = window.location.hash.slice(1);
  const active = panels.has(requestedView) ? requestedView : 'login';

  for (const [view, panel] of panels) {
    panel.hidden = view !== active;
    if (panel.hidden) {
      panel.querySelector('form')?.reset();
      const feedback = panel.querySelector('[data-feedback]');
      if (feedback) feedback.hidden = true;
    }
  }
  for (const link of links) {
    if (link.hash === '#' + active) {
      link.setAttribute('aria-current', 'page');
    } else {
      link.removeAttribute('aria-current');
    }
  }
  if (moveFocus) panels.get(active).querySelector('h1').focus();
}

for (const form of document.querySelectorAll('[data-result]')) {
  form.addEventListener('submit', event => {
    event.preventDefault();
    for (const password of form.querySelectorAll('input[type=password]')) {
      password.value = '';
    }
    document.querySelector(`[data-feedback="${form.dataset.result}"]`).hidden = false;
  });
}

themeButton.addEventListener('click', () => {
  const dark = document.documentElement.dataset.theme !== 'dark';
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  themeButton.setAttribute('aria-pressed', String(dark));
});

showPanel(false);
window.addEventListener('hashchange', () => showPanel(true));

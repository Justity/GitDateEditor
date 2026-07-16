'use strict';

export const $ = (id) => document.getElementById(id);

export function escapeHtml(s) {
  const div = document.createElement('div');
  div.textContent = s || '';
  return div.innerHTML;
}

let toastTimer = null;

export function toast(msg) {
  const el = $('toast');
  el.textContent = msg;
  el.classList.remove('hidden');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.add('hidden'), 3500);
}

export function showStatus(msg, ok) {
  const bar = $('statusBar');
  bar.textContent = msg;
  bar.classList.remove('hidden', 'ok');
  if (ok) bar.classList.add('ok');
}

export function hideStatus() {
  $('statusBar').classList.add('hidden');
}

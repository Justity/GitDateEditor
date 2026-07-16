'use strict';

import { $, escapeHtml } from './dom.js';
import { formatDisplay } from './dates.js';
import { state, effectiveDate, isCommitEdited } from './state.js';

export function renderCommits() {
  const body = $('commitsBody');
  body.innerHTML = '';
  for (const c of state.commits) {
    const tr = document.createElement('tr');
    tr.dataset.hash = c.hash;
    if (state.selected.has(c.hash)) tr.classList.add('selected');

    const edited = isCommitEdited(c.hash);
    const authorDate = effectiveDate(c, 'authorDate');
    const committerDate = effectiveDate(c, 'committerDate');

    tr.innerHTML = `
      <td class="col-check"><input type="checkbox" class="row-check" ${state.selected.has(c.hash) ? 'checked' : ''}></td>
      <td class="col-hash"><span class="commit-hash">${c.shortHash}</span>${c.isMerge ? '<span class="merge-badge">merge</span>' : ''}</td>
      <td class="col-msg"><div class="commit-subject" title="${escapeHtml(c.subject)}">${escapeHtml(c.subject)}</div></td>
      <td class="col-author">${escapeHtml(c.authorName)}</td>
      <td class="col-date date-cell ${edited ? 'edited' : ''}">${formatDisplay(authorDate)}</td>
      <td class="col-date date-cell ${edited ? 'edited' : ''}">${formatDisplay(committerDate)}</td>
    `;

    tr.querySelector('.row-check').addEventListener('change', (e) => {
      toggleSelect(c.hash, e.target.checked);
    });
    tr.addEventListener('click', (e) => {
      if (e.target.tagName === 'INPUT') return;
      const cb = tr.querySelector('.row-check');
      cb.checked = !cb.checked;
      toggleSelect(c.hash, cb.checked);
    });

    body.appendChild(tr);
  }
}

export function toggleSelect(hash, on) {
  if (on) state.selected.add(hash);
  else state.selected.delete(hash);
  const tr = document.querySelector(`tr[data-hash="${hash}"]`);
  if (tr) tr.classList.toggle('selected', on);
  updateToolbarState();
}

export function updateToolbarState() {
  const n = state.selected.size;
  $('shiftBtn').disabled = n === 0;
  $('editBtn').disabled = n === 0;
  $('distributeBtn').disabled = n < 2;
  $('previewBtn').disabled = state.pendingEdits.size === 0;
  $('selectAll').checked = n > 0 && n === state.commits.length;
}

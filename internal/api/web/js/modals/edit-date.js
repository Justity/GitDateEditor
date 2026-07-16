'use strict';

import { $, toast } from '../dom.js';
import { parseOffset, isoToLocalInputValue, combineLocalValueAndOffset } from '../dates.js';
import { state, effectiveDate } from '../state.js';
import { renderCommits, updateToolbarState } from '../commits-table.js';

export function openEditModal() {
  const n = state.selected.size;
  $('editModalSubtitle').textContent = `Выбрано коммитов: ${n}`;
  const firstHash = state.selected.values().next().value;
  const firstCommit = state.commits.find((c) => c.hash === firstHash);
  const seed = firstCommit ? effectiveDate(firstCommit, 'authorDate') : new Date().toISOString();
  $('editAuthorDate').value = isoToLocalInputValue(seed);
  $('editCommitterDate').value = isoToLocalInputValue(seed);
  $('editSameForCommitter').checked = true;
  $('committerDateField').classList.add('hidden');
  $('editModal').classList.remove('hidden');
}

export function closeEditModal() {
  $('editModal').classList.add('hidden');
}

export function applyEditModal() {
  const authorLocal = $('editAuthorDate').value;
  if (!authorLocal) { toast('Укажите дату и время'); return; }
  const sameForCommitter = $('editSameForCommitter').checked;
  const committerLocal = sameForCommitter ? authorLocal : $('editCommitterDate').value;

  for (const hash of state.selected) {
    const commit = state.commits.find((c) => c.hash === hash);
    if (!commit) continue;
    const authorOffset = parseOffset(effectiveDate(commit, 'authorDate'));
    const committerOffset = parseOffset(effectiveDate(commit, 'committerDate'));
    const newAuthorDate = combineLocalValueAndOffset(authorLocal, authorOffset);
    const newCommitterDate = combineLocalValueAndOffset(committerLocal, committerOffset);
    state.pendingEdits.set(hash, { authorDate: newAuthorDate, committerDate: newCommitterDate });
  }
  closeEditModal();
  renderCommits();
  updateToolbarState();
  toast(`Дата задана для ${state.selected.size} коммит(ов). Не забудьте открыть предпросмотр.`);
}

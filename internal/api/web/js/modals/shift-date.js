'use strict';

import { $, toast } from '../dom.js';
import { shiftIso } from '../dates.js';
import { state, effectiveDate } from '../state.js';
import { renderCommits, updateToolbarState } from '../commits-table.js';

export function openShiftModal() {
  $('shiftModalSubtitle').textContent = `Выбрано коммитов: ${state.selected.size}`;
  $('shiftDays').value = 0;
  $('shiftHours').value = 0;
  $('shiftMinutes').value = 0;
  $('shiftDirectionBack').checked = true;
  $('shiftSameForCommitter').checked = true;
  $('shiftModal').classList.remove('hidden');
}

export function closeShiftModal() {
  $('shiftModal').classList.add('hidden');
}

export function applyShiftModal() {
  const days = Number($('shiftDays').value) || 0;
  const hours = Number($('shiftHours').value) || 0;
  const minutes = Number($('shiftMinutes').value) || 0;
  const back = $('shiftDirectionBack').checked;
  const sign = back ? -1 : 1;
  const deltaMs = sign * (((days * 24 + hours) * 60 + minutes) * 60000);
  if (deltaMs === 0) { toast('Укажите ненулевой сдвиг'); return; }
  const applyToCommitter = $('shiftSameForCommitter').checked;

  for (const hash of state.selected) {
    const commit = state.commits.find((c) => c.hash === hash);
    if (!commit) continue;
    const curAuthor = effectiveDate(commit, 'authorDate');
    const curCommitter = effectiveDate(commit, 'committerDate');
    const newAuthorDate = shiftIso(curAuthor, deltaMs);
    const newCommitterDate = applyToCommitter ? shiftIso(curCommitter, deltaMs) : curCommitter;
    state.pendingEdits.set(hash, { authorDate: newAuthorDate, committerDate: newCommitterDate });
  }
  closeShiftModal();
  renderCommits();
  updateToolbarState();
  toast(`Сдвиг применён к ${state.selected.size} коммит(ам). Не забудьте открыть предпросмотр.`);
}

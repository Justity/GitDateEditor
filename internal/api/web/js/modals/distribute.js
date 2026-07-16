'use strict';

import { api } from '../api.js';
import { $, toast } from '../dom.js';
import {
  timeStringToMinutes,
  buildAvailableIntervals,
  mapOffsetToDate,
  dateToIsoWithOffset,
  localOffsetString
} from '../dates.js';
import { state, orderedSelectedHashes } from '../state.js';
import { renderCommits, updateToolbarState } from '../commits-table.js';

export function openDistributeModal() {
  $('distributeModalSubtitle').textContent = `Выбрано коммитов: ${state.selected.size}`;
  $('distStart').value = '';
  $('distEnd').value = '';
  $('distWeightEqual').checked = true;
  $('distUseLunch').checked = false;
  $('distLunchFields').hidden = true;
  $('distributeModal').classList.remove('hidden');
}

export function closeDistributeModal() {
  $('distributeModal').classList.add('hidden');
}

export async function applyDistributeModal() {
  const startVal = $('distStart').value;
  const endVal = $('distEnd').value;
  if (!startVal || !endVal) { toast('Укажите начало и конец периода'); return; }

  const start = new Date(startVal);
  const end = new Date(endVal);
  if (!(end.getTime() > start.getTime())) { toast('Конец периода должен быть позже начала'); return; }

  const useLunch = $('distUseLunch').checked;
  let lunchStartMin = null;
  let lunchEndMin = null;
  if (useLunch) {
    lunchStartMin = timeStringToMinutes($('distLunchStart').value);
    lunchEndMin = timeStringToMinutes($('distLunchEnd').value);
    if (lunchStartMin == null || lunchEndMin == null || lunchEndMin <= lunchStartMin) {
      toast('Некорректно указано время обеда');
      return;
    }
  }

  const hashes = orderedSelectedHashes();
  if (hashes.length < 2) { toast('Выберите минимум 2 коммита'); return; }

  const weightMode = document.querySelector('input[name="distWeightMode"]:checked').value;
  let weights;
  if (weightMode === 'lines') {
    try {
      const stats = await api('/api/linestats', { path: state.repoPath, hashes });
      const byHash = new Map(stats.map((s) => [s.hash, s.total]));
      // Every commit gets at least a small weight so a zero-diff commit
      // (e.g. an empty commit) still gets its own slot instead of collapsing.
      weights = hashes.map((h) => Math.max(byHash.get(h) || 0, 1));
    } catch (e) {
      toast('Не удалось получить статистику изменений: ' + e.message);
      return;
    }
  } else {
    weights = hashes.map(() => 1);
  }

  const intervals = buildAvailableIntervals(start, end, lunchStartMin, lunchEndMin);
  const totalAvailableMs = intervals.reduce((sum, iv) => sum + (iv.end - iv.start), 0);
  if (totalAvailableMs <= 0) {
    toast('В указанном периоде не осталось свободного времени (перерыв занимает весь диапазон)');
    return;
  }

  const totalWeight = weights.reduce((a, b) => a + b, 0);
  const offset = localOffsetString();

  let cumulative = 0;
  for (let i = 0; i < hashes.length; i++) {
    const slotMid = cumulative + weights[i] / 2;
    cumulative += weights[i];
    const fraction = slotMid / totalWeight;
    const targetOffsetMs = fraction * totalAvailableMs;
    const date = mapOffsetToDate(targetOffsetMs, intervals);
    const iso = dateToIsoWithOffset(date, offset);
    state.pendingEdits.set(hashes[i], { authorDate: iso, committerDate: iso });
  }

  closeDistributeModal();
  renderCommits();
  updateToolbarState();
  toast(`Даты распределены для ${hashes.length} коммит(ов). Не забудьте открыть предпросмотр.`);
}

'use strict';

const $ = (id) => document.getElementById(id);

const state = {
  repoPath: '',
  branch: '',
  commits: [],            // newest first, as returned by the API
  selected: new Set(),    // hashes
  pendingEdits: new Map() // hash -> { authorDate?, committerDate? }  (RFC3339 strings)
};

// ---------- tiny fetch helper ----------

async function api(path, body) {
  const res = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body || {})
  });
  const data = await res.json();
  if (!res.ok || data.error) {
    throw new Error(data.error || ('HTTP ' + res.status));
  }
  return data;
}

// ---------- date helpers ----------

function parseOffset(iso) {
  const m = iso.match(/([+-]\d{2}:\d{2})$/);
  return m ? m[1] : '+00:00';
}

function offsetToMinutes(offset) {
  const sign = offset[0] === '-' ? -1 : 1;
  const [oh, om] = offset.slice(1).split(':').map(Number);
  return sign * (oh * 60 + om);
}

// Format an ISO string for compact table display: "YYYY-MM-DD HH:mm:ss ±HH:MM"
function formatDisplay(iso) {
  if (!iso) return '';
  const datePart = iso.slice(0, 19).replace('T', ' ');
  return datePart + ' ' + parseOffset(iso);
}

// Convert an RFC3339 string into the value expected by <input type="datetime-local">
function isoToLocalInputValue(iso) {
  return iso.slice(0, 19);
}

// Combine a datetime-local value ("YYYY-MM-DDTHH:mm[:ss]") with an explicit
// UTC offset ("+02:00") into a full RFC3339 string.
function combineLocalValueAndOffset(localValue, offset) {
  let v = localValue;
  if (v.length === 16) v += ':00'; // no seconds picked
  return v + offset;
}

// Shift an RFC3339 timestamp by deltaMs while preserving its original offset label.
function shiftIso(iso, deltaMs) {
  const offset = parseOffset(iso);
  const offsetMinutes = offsetToMinutes(offset);
  const instant = new Date(iso).getTime() + deltaMs;
  const shifted = new Date(instant + offsetMinutes * 60000);
  const pad = (n) => String(n).padStart(2, '0');
  const y = shifted.getUTCFullYear();
  const mo = pad(shifted.getUTCMonth() + 1);
  const da = pad(shifted.getUTCDate());
  const h = pad(shifted.getUTCHours());
  const mi = pad(shifted.getUTCMinutes());
  const se = pad(shifted.getUTCSeconds());
  return `${y}-${mo}-${da}T${h}:${mi}:${se}${offset}`;
}

// ---------- UI helpers ----------

function toast(msg) {
  const el = $('toast');
  el.textContent = msg;
  el.classList.remove('hidden');
  clearTimeout(toast._t);
  toast._t = setTimeout(() => el.classList.add('hidden'), 3500);
}

function showStatus(msg, ok) {
  const bar = $('statusBar');
  bar.textContent = msg;
  bar.classList.remove('hidden', 'ok');
  if (ok) bar.classList.add('ok');
}

function hideStatus() {
  $('statusBar').classList.add('hidden');
}

function effectiveDate(commit, field) {
  const edit = state.pendingEdits.get(commit.hash);
  if (edit && edit[field]) return edit[field];
  return commit[field];
}

function isCommitEdited(hash) {
  return state.pendingEdits.has(hash);
}

// ---------- repo loading ----------

async function browseFolder() {
  try {
    const { path } = await api('/api/browse', { title: 'Выберите папку git-репозитория' });
    if (path) {
      $('repoPath').value = path;
      await openRepo();
    }
  } catch (e) {
    toast('Не удалось открыть диалог: ' + e.message);
  }
}

async function openRepo() {
  const path = $('repoPath').value.trim();
  if (!path) return;
  state.repoPath = path;
  hideStatus();

  let status;
  try {
    status = await api('/api/status', { path });
  } catch (e) {
    showStatus('Ошибка: ' + e.message, false);
    $('mainView').classList.add('hidden');
    $('welcome').classList.remove('hidden');
    return;
  }

  if (!status.valid) {
    showStatus(status.error || 'Не удалось открыть репозиторий', false);
    $('mainView').classList.add('hidden');
    $('welcome').classList.remove('hidden');
    return;
  }

  state.branch = status.branch;
  let msg = `Репозиторий открыт. Ветка: ${status.branch}, коммитов: ${status.commitCount}.`;
  if (status.dirty) msg += ' Внимание: есть незафиксированные изменения в рабочей директории.';
  showStatus(msg, true);

  $('welcome').classList.add('hidden');
  $('mainView').classList.remove('hidden');
  $('branchLabel').textContent = status.branch;

  await loadCommits();
}

async function loadCommits() {
  state.selected.clear();
  state.pendingEdits.clear();
  try {
    const commits = await api('/api/commits', { path: state.repoPath, branch: state.branch, limit: 1000 });
    state.commits = commits;
    $('commitCountLabel').textContent = `${commits.length} коммит(ов) загружено`;
    renderCommits();
    updateToolbarState();
  } catch (e) {
    toast('Ошибка загрузки коммитов: ' + e.message);
  }
}

// ---------- table rendering ----------

function renderCommits() {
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

function escapeHtml(s) {
  const div = document.createElement('div');
  div.textContent = s || '';
  return div.innerHTML;
}

function toggleSelect(hash, on) {
  if (on) state.selected.add(hash);
  else state.selected.delete(hash);
  const tr = document.querySelector(`tr[data-hash="${hash}"]`);
  if (tr) tr.classList.toggle('selected', on);
  updateToolbarState();
}

function updateToolbarState() {
  const n = state.selected.size;
  $('shiftBtn').disabled = n === 0;
  $('editBtn').disabled = n === 0;
  $('distributeBtn').disabled = n < 2;
  $('previewBtn').disabled = state.pendingEdits.size === 0;
  $('selectAll').checked = n > 0 && n === state.commits.length;
}

// ---------- edit (set exact date) modal ----------

function openEditModal() {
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

function closeEditModal() {
  $('editModal').classList.add('hidden');
}

function applyEditModal() {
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

// ---------- shift date modal ----------

function openShiftModal() {
  $('shiftModalSubtitle').textContent = `Выбрано коммитов: ${state.selected.size}`;
  $('shiftDays').value = 0;
  $('shiftHours').value = 0;
  $('shiftMinutes').value = 0;
  $('shiftDirectionBack').checked = true;
  $('shiftSameForCommitter').checked = true;
  $('shiftModal').classList.remove('hidden');
}

function closeShiftModal() {
  $('shiftModal').classList.add('hidden');
}

function applyShiftModal() {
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

// ---------- distribute evenly modal ----------

function orderedSelectedHashes() {
  // state.commits is newest-first; return oldest-first so relative order is preserved.
  return state.commits
    .filter((c) => state.selected.has(c.hash))
    .slice()
    .reverse()
    .map((c) => c.hash);
}

function timeStringToMinutes(hhmm) {
  if (!hhmm) return null;
  const parts = hhmm.split(':').map(Number);
  if (parts.length < 2 || parts.some(Number.isNaN)) return null;
  return parts[0] * 60 + parts[1];
}

// Splits [start, end) into a list of {start,end} millisecond intervals, one
// per day, with the given lunch break (minutes since local midnight) cut out
// of each day if provided.
function buildAvailableIntervals(start, end, lunchStartMin, lunchEndMin) {
  const intervals = [];
  let dayStart = new Date(start.getFullYear(), start.getMonth(), start.getDate(), 0, 0, 0, 0);
  const hasLunch = lunchStartMin != null && lunchEndMin != null;

  while (dayStart.getTime() < end.getTime()) {
    const dayEnd = new Date(dayStart.getTime() + 24 * 3600000);
    const rangeStart = new Date(Math.max(dayStart.getTime(), start.getTime()));
    const rangeEnd = new Date(Math.min(dayEnd.getTime(), end.getTime()));

    if (rangeEnd.getTime() > rangeStart.getTime()) {
      if (hasLunch) {
        const lunchStart = new Date(dayStart.getTime() + lunchStartMin * 60000);
        const lunchEnd = new Date(dayStart.getTime() + lunchEndMin * 60000);

        const beforeEnd = new Date(Math.min(rangeEnd.getTime(), lunchStart.getTime()));
        if (beforeEnd.getTime() > rangeStart.getTime()) {
          intervals.push({ start: rangeStart.getTime(), end: beforeEnd.getTime() });
        }
        const afterStart = new Date(Math.max(rangeStart.getTime(), lunchEnd.getTime()));
        if (rangeEnd.getTime() > afterStart.getTime()) {
          intervals.push({ start: afterStart.getTime(), end: rangeEnd.getTime() });
        }
      } else {
        intervals.push({ start: rangeStart.getTime(), end: rangeEnd.getTime() });
      }
    }
    dayStart = dayEnd;
  }
  return intervals;
}

// Maps a virtual "available time elapsed" offset (which skips lunch breaks)
// back onto a real wall-clock Date, by walking through the available intervals.
function mapOffsetToDate(offsetMs, intervals) {
  let remaining = offsetMs;
  for (const iv of intervals) {
    const dur = iv.end - iv.start;
    if (remaining <= dur) return new Date(iv.start + remaining);
    remaining -= dur;
  }
  const last = intervals[intervals.length - 1];
  return new Date(last.end);
}

// Returns this machine's current UTC offset as "+02:00" / "-05:00", used to
// tag the freshly-generated dates (the distribute period is entered in the
// user's local wall-clock time).
function localOffsetString() {
  const totalMin = -new Date().getTimezoneOffset();
  const sign = totalMin >= 0 ? '+' : '-';
  const abs = Math.abs(totalMin);
  const hh = String(Math.floor(abs / 60)).padStart(2, '0');
  const mm = String(abs % 60).padStart(2, '0');
  return `${sign}${hh}:${mm}`;
}

function dateToIsoWithOffset(date, offset) {
  const pad = (n) => String(n).padStart(2, '0');
  const y = date.getFullYear();
  const mo = pad(date.getMonth() + 1);
  const da = pad(date.getDate());
  const h = pad(date.getHours());
  const mi = pad(date.getMinutes());
  const se = pad(date.getSeconds());
  return `${y}-${mo}-${da}T${h}:${mi}:${se}${offset}`;
}

function openDistributeModal() {
  $('distributeModalSubtitle').textContent = `Выбрано коммитов: ${state.selected.size}`;
  $('distStart').value = '';
  $('distEnd').value = '';
  $('distWeightEqual').checked = true;
  $('distUseLunch').checked = false;
  $('distLunchFields').hidden = true;
  $('distributeModal').classList.remove('hidden');
}

function closeDistributeModal() {
  $('distributeModal').classList.add('hidden');
}

async function applyDistributeModal() {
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

// ---------- preview / apply ----------

function buildEditsPayload() {
  const edits = [];
  for (const [hash, e] of state.pendingEdits) {
    edits.push({ hash, authorDate: e.authorDate || '', committerDate: e.committerDate || '' });
  }
  return edits;
}

async function openPreview() {
  const edits = buildEditsPayload();
  if (edits.length === 0) { toast('Нет изменений для предпросмотра'); return; }
  try {
    const result = await api('/api/preview', { path: state.repoPath, branch: state.branch, edits });
    renderPreview(result);
    $('previewModal').classList.remove('hidden');
  } catch (e) {
    toast('Ошибка предпросмотра: ' + e.message);
  }
}

function renderPreview(result) {
  $('previewSummary').textContent =
    `Изменено напрямую: ${result.directEdits}. Будет переписано из-за смены родителя: ${result.downstreamOnly}. ` +
    `Всего коммитов на ветке: ${result.totalOnBranch}.`;

  const body = $('previewBody');
  body.innerHTML = '';
  for (const item of result.items) {
    const tr = document.createElement('tr');
    const authorChanged = item.oldAuthorDate !== item.newAuthorDate;
    const committerChanged = item.oldCommitterDate !== item.newCommitterDate;
    tr.innerHTML = `
      <td><span class="commit-hash">${item.shortHash}</span></td>
      <td><div class="commit-subject" title="${escapeHtml(item.subject)}">${escapeHtml(item.subject)}</div></td>
      <td class="date-cell">${formatDisplay(item.oldAuthorDate)}</td>
      <td class="date-cell ${authorChanged ? 'edited' : ''}">${formatDisplay(item.newAuthorDate)}</td>
      <td class="date-cell">${formatDisplay(item.oldCommitterDate)}</td>
      <td class="date-cell ${committerChanged ? 'edited' : ''}">${formatDisplay(item.newCommitterDate)}</td>
    `;
    body.appendChild(tr);
  }
}

function closePreview() {
  $('previewModal').classList.add('hidden');
}

async function applyRewrite() {
  const edits = buildEditsPayload();
  $('previewApplyBtn').disabled = true;
  $('previewApplyBtn').textContent = 'Применяется…';
  try {
    const result = await api('/api/apply', { path: state.repoPath, branch: state.branch, edits });
    closePreview();
    showResult(result);
    await loadCommits();
  } catch (e) {
    toast('Ошибка применения: ' + e.message);
  } finally {
    $('previewApplyBtn').disabled = false;
    $('previewApplyBtn').textContent = 'Переписать историю';
  }
}

function showResult(result) {
  $('resultTitle').textContent = 'История успешно переписана';
  $('resultBody').innerHTML = `
    <p>Ветка <b>${escapeHtml(result.branch)}</b> обновлена: переписано ${result.rewrittenCount} из ${result.totalCount} коммитов.</p>
    <p>Старый HEAD: <span class="mono">${result.oldHead}</span></p>
    <p>Новый HEAD: <span class="mono">${result.newHead}</span></p>
    <p>Резервная ветка создана: <span class="mono">${escapeHtml(result.backupBranch)}</span></p>
    ${result.backupBundle ? `<p>Резервный bundle: <span class="mono">${escapeHtml(result.backupBundle)}</span></p>` : ''}
    <p class="muted small">Если ветка уже отправлена на удалённый репозиторий, потребуется <code>git push --force</code>.</p>
  `;
  $('resultModal').classList.remove('hidden');
}

function closeResult() {
  $('resultModal').classList.add('hidden');
}

// ---------- wiring ----------

window.addEventListener('DOMContentLoaded', () => {
  $('browseBtn').addEventListener('click', browseFolder);
  $('openBtn').addEventListener('click', openRepo);
  $('repoPath').addEventListener('keydown', (e) => { if (e.key === 'Enter') openRepo(); });
  $('refreshBtn').addEventListener('click', loadCommits);

  $('selectAll').addEventListener('change', (e) => {
    if (e.target.checked) {
      state.commits.forEach((c) => state.selected.add(c.hash));
    } else {
      state.selected.clear();
    }
    renderCommits();
    updateToolbarState();
  });

  $('editBtn').addEventListener('click', openEditModal);
  $('editCancelBtn').addEventListener('click', closeEditModal);
  $('editApplyBtn').addEventListener('click', applyEditModal);
  $('editSameForCommitter').addEventListener('change', (e) => {
    $('committerDateField').classList.toggle('hidden', e.target.checked);
  });

  $('shiftBtn').addEventListener('click', openShiftModal);
  $('shiftCancelBtn').addEventListener('click', closeShiftModal);
  $('shiftApplyBtn').addEventListener('click', applyShiftModal);

  $('distributeBtn').addEventListener('click', openDistributeModal);
  $('distributeCancelBtn').addEventListener('click', closeDistributeModal);
  $('distributeApplyBtn').addEventListener('click', applyDistributeModal);
  $('distUseLunch').addEventListener('change', (e) => {
    $('distLunchFields').hidden = !e.target.checked;
  });

  $('previewBtn').addEventListener('click', openPreview);
  $('previewCancelBtn').addEventListener('click', closePreview);
  $('previewApplyBtn').addEventListener('click', applyRewrite);

  $('resultOkBtn').addEventListener('click', closeResult);
});

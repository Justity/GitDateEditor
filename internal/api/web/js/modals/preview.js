'use strict';

import { api } from '../api.js';
import { $, escapeHtml, toast } from '../dom.js';
import { formatDisplay } from '../dates.js';
import { state, buildEditsPayload } from '../state.js';
import { loadCommits } from '../repo.js';

export async function openPreview() {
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

export function closePreview() {
  $('previewModal').classList.add('hidden');
}

export async function applyRewrite() {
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

export function closeResult() {
  $('resultModal').classList.add('hidden');
}

'use strict';

import { api } from './api.js';
import { $, toast, showStatus, hideStatus } from './dom.js';
import { state, resetForNewRepo } from './state.js';
import { renderCommits, updateToolbarState } from './commits-table.js';

export async function browseFolder() {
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

export async function openRepo() {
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

export async function loadCommits() {
  resetForNewRepo();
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

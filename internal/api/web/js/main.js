'use strict';

import { $ } from './dom.js';
import { state } from './state.js';
import { browseFolder, openRepo, loadCommits } from './repo.js';
import { renderCommits, updateToolbarState } from './commits-table.js';
import { openEditModal, closeEditModal, applyEditModal } from './modals/edit-date.js';
import { openShiftModal, closeShiftModal, applyShiftModal } from './modals/shift-date.js';
import { openDistributeModal, closeDistributeModal, applyDistributeModal } from './modals/distribute.js';
import { openPreview, closePreview, applyRewrite, closeResult } from './modals/preview.js';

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

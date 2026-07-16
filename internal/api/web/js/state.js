'use strict';

// The single source of truth for the app. Every module reads/writes this
// object rather than keeping its own copy, so there is exactly one place
// that answers "what is currently selected / edited".
export const state = {
  repoPath: '',
  branch: '',
  commits: [],             // newest first, as returned by the API
  selected: new Set(),     // hashes
  pendingEdits: new Map()  // hash -> { authorDate?, committerDate? }  (RFC3339 strings)
};

// effectiveDate returns a commit's date, taking any not-yet-applied pending
// edit into account - this is what the table and the modals should always
// display and seed themselves from.
export function effectiveDate(commit, field) {
  const edit = state.pendingEdits.get(commit.hash);
  if (edit && edit[field]) return edit[field];
  return commit[field];
}

export function isCommitEdited(hash) {
  return state.pendingEdits.has(hash);
}

// orderedSelectedHashes returns the selected commits oldest-first (state.commits
// is newest-first), which is the order every date-editing operation needs so
// that relative commit order is preserved.
export function orderedSelectedHashes() {
  return state.commits
    .filter((c) => state.selected.has(c.hash))
    .slice()
    .reverse()
    .map((c) => c.hash);
}

export function buildEditsPayload() {
  const edits = [];
  for (const [hash, e] of state.pendingEdits) {
    edits.push({ hash, authorDate: e.authorDate || '', committerDate: e.committerDate || '' });
  }
  return edits;
}

export function resetForNewRepo() {
  state.selected.clear();
  state.pendingEdits.clear();
}

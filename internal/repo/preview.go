package repo

// Preview computes which commits would change under the given edits, and
// their old vs new dates, without touching the repository. A commit shows
// up either because it was edited directly, or because one of its ancestors
// was, which forces its parent hash (and therefore its own hash) to change.
func (r *Repo) Preview(branch string, edits []DateEdit) (*PreviewResult, error) {
	edited := editMap(edits)

	hashes, byHash, err := r.loadHistory(branch)
	if err != nil {
		return nil, err
	}

	changed := make(map[string]bool, len(hashes))
	items := make([]PreviewItem, 0, len(edits))
	directCount, downstreamCount := 0, 0

	for _, h := range hashes {
		c := byHash[h].commit

		parentChanged := false
		for _, p := range c.ParentHashes {
			if changed[p] {
				parentChanged = true
				break
			}
		}

		edit, isDirect := edited[h]
		if !isDirect && !parentChanged {
			continue
		}
		changed[h] = true

		item := PreviewItem{
			Hash:             c.Hash,
			ShortHash:        c.ShortHash,
			Subject:          c.Subject,
			OldAuthorDate:    c.AuthorDate,
			NewAuthorDate:    c.AuthorDate,
			OldCommitterDate: c.CommitterDate,
			NewCommitterDate: c.CommitterDate,
			DirectlyEdited:   isDirect,
		}
		if isDirect {
			directCount++
			if edit.AuthorDate != "" {
				item.NewAuthorDate = edit.AuthorDate
			}
			if edit.CommitterDate != "" {
				item.NewCommitterDate = edit.CommitterDate
			}
		} else {
			downstreamCount++
		}
		items = append(items, item)
	}

	return &PreviewResult{
		Items:          items,
		DirectEdits:    directCount,
		DownstreamOnly: downstreamCount,
		TotalOnBranch:  len(hashes),
	}, nil
}

package world

func (w *World) MergeExternal(before *Snapshot, after *Snapshot) ([]Pair, error) {
	diff := Compare(before, after)
	pairs := make([]Pair, 0, len(diff.Added)+len(diff.Changed)+len(diff.Removed))
	renamed, usedAdded := mergeRenames(before, after, diff, &pairs)
	if err := mergeChanged(w, before, diff.Changed, &pairs); err != nil {
		return pairs, err
	}
	if err := mergeAdded(w, diff.Added, usedAdded, &pairs); err != nil {
		return pairs, err
	}
	if err := mergeRemoved(w, before, diff.Removed, renamed, &pairs); err != nil {
		return pairs, err
	}
	return pairs, nil
}

func mergeRenames(before, after *Snapshot, diff Diff, pairs *[]Pair) (map[string]bool, map[string]bool) {
	renamed := make(map[string]bool, len(diff.Removed))
	usedAdded := make(map[string]bool, len(diff.Added))
	for _, removed := range diff.Removed {
		for _, added := range diff.Added {
			if usedAdded[added] || before.Files[removed] != after.Files[added] {
				continue
			}
			usedAdded[added] = true
			renamed[removed] = true
			*pairs = append(*pairs, Pair{
				Forward: Op{Kind: KindMv, Src: removed, Dst: added},
				Inverse: Op{Kind: KindMv, Src: added, Dst: removed},
			})
			break
		}
	}
	return renamed, usedAdded
}

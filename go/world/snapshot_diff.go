package world

import "sort"

type Diff struct {
	Added   []string
	Changed []string
	Removed []string
}

func Compare(before, after *Snapshot) Diff {
	var diff Diff
	for path, digest := range after.Files {
		old, ok := before.Files[path]
		switch {
		case !ok:
			diff.Added = append(diff.Added, path)
		case old != digest:
			diff.Changed = append(diff.Changed, path)
		}
	}
	for path := range before.Files {
		if _, ok := after.Files[path]; !ok {
			diff.Removed = append(diff.Removed, path)
		}
	}
	sort.Strings(diff.Added)
	sort.Strings(diff.Changed)
	sort.Strings(diff.Removed)
	return diff
}

func (w *World) PriorBytes(snapshot *Snapshot, path string) ([]byte, bool, error) {
	digest, ok := snapshot.Files[path]
	if !ok {
		return nil, false, nil
	}
	bytes, found, err := w.objects.get(digest)
	if err != nil {
		return nil, false, err
	}
	if !found {
		return nil, false, ErrNoBlob{Digest: digest}
	}
	return bytes, true, nil
}

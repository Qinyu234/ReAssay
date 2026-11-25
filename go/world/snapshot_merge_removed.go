package world

import (
	"fmt"
	"sort"
	"strings"
)

func mergeRemoved(w *World, before *Snapshot, removed []string, renamed map[string]bool, pairs *[]Pair) error {
	paths := make([]string, 0, len(removed))
	for _, path := range removed {
		if !renamed[path] {
			paths = append(paths, path)
		}
	}
	sort.Slice(paths, func(i, j int) bool {
		di, dj := strings.Count(paths[i], "/"), strings.Count(paths[j], "/")
		if di != dj {
			return di > dj
		}
		return paths[i] < paths[j]
	})
	for _, path := range paths {
		prior, ok, err := w.PriorBytes(before, path)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("deleted item %s has no bytes in the pre-run snapshot; refusing to record", path)
		}
		if err := w.WriteBytes(path, prior); err != nil {
			return err
		}
		pair, err := applyOpPair(w, Op{Kind: KindRm, Path: path})
		if err != nil {
			return err
		}
		*pairs = append(*pairs, pair)
	}
	return nil
}

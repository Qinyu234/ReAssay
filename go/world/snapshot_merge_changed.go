package world

import "fmt"

func mergeChanged(w *World, before *Snapshot, changed []string, pairs *[]Pair) error {
	for _, path := range changed {
		prior, ok, err := w.PriorBytes(before, path)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("external program changed %s but the pre-run snapshot has no bytes for it; refusing to record", path)
		}
		content, err := w.ReadBytes(path)
		if err != nil {
			return fmt.Errorf("external program changed %s but it cannot be read; refusing to record: %w", path, err)
		}
		off, drop, insert, ok := minimalSplice(prior, content)
		if !ok {
			*pairs = append(*pairs, Pair{
				Forward: Op{Kind: KindRedirect, Path: path, Content: content},
				Inverse: Op{Kind: KindRedirect, Path: path, Content: prior},
			})
			continue
		}
		forward := Op{Kind: KindSplice, Path: path, Off: off, Drop: drop, Content: insert}
		inverse, err := forward.inverseSplice(prior)
		if err != nil {
			return fmt.Errorf("external program changed %s but no locatable inverse can be computed; refusing to record: %w", path, err)
		}
		*pairs = append(*pairs, Pair{Forward: forward, Inverse: inverse})
	}
	return nil
}

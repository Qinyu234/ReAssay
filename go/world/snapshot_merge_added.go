package world

import "fmt"

func mergeAdded(w *World, added []string, usedAdded map[string]bool, pairs *[]Pair) error {
	for _, path := range added {
		if usedAdded[path] {
			continue
		}
		content, err := w.ReadBytes(path)
		if err != nil {
			return fmt.Errorf("external program created %s but it cannot be read; refusing to record: %w", path, err)
		}
		*pairs = append(*pairs, Pair{
			Forward: Op{Kind: KindRedirect, Path: path, Content: content},
			Inverse: Op{Kind: KindUnlink, Path: path},
		})
	}
	return nil
}

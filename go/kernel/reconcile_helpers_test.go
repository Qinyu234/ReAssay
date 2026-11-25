package kernel

import "path/filepath"

func hostPath(k *K, inner string) string {
	return filepath.Join(k.World().Root(), filepath.FromSlash(inner))
}

package world

import (
	"fmt"
	"io/fs"
	"os"
)

func (w *World) resolveMissing(current, next, part string, last, createParents bool, missing error) (string, bool, error) {
	names, err := w.directoryNames(current)
	if err != nil {
		return "", false, err
	}
	exact, folded := names.lookup(part)
	if exact {
		return "", false, fmt.Errorf("%w: %s appeared while resolving", fs.ErrNotExist, part)
	}
	if folded != "" {
		return "", false, caseCollision(part, folded)
	}
	if last {
		return next, true, nil
	}
	if !createParents {
		return "", false, missing
	}
	if err := os.Mkdir(next, 0o755); err != nil {
		return "", false, err
	}
	w.invalidateNames()
	return next, false, nil
}

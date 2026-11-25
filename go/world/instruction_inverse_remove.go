package world

import "crypto/sha256"

func (o Op) inverseRemove(w *World) (Op, error) {
	if o.Kind == KindRmUndo {
		return Op{Kind: KindRm, Path: o.Path}, nil
	}
	content, err := w.ReadBytes(o.Path)
	if err != nil {
		return Op{}, err
	}
	sum := sha256.Sum256(content)
	return Op{Kind: KindRmUndo, Path: o.Path, Pre: sum[:]}, nil
}

func priorOrDelete(w *World, path string) (Op, error) {
	exists, err := w.ExistsFile(path)
	if err != nil {
		return Op{}, err
	}
	if !exists {
		return Op{Kind: KindUnlink, Path: path}, nil
	}
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	return Op{Kind: KindRedirect, Path: path, Content: prior}, nil
}

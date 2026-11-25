package world

func (o Op) applyRmUndo(w *World) error {
	if len(o.Pre) == 0 {
		return ErrUnverifiedRmUndo
	}
	if w.IsHidden(o.Path) {
		hidden, err := readHiddenBytes(w, o.Path)
		if err != nil {
			return err
		}
		if err := verifyPreImage(hidden, o); err != nil {
			return err
		}
		return w.Unhide(o.Path)
	}
	bytes, ok, err := w.Blob(o.Pre)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNoHidden
	}
	if err := verifyPreImage(bytes, o); err != nil {
		return err
	}
	return w.WriteBytes(o.Path, bytes)
}

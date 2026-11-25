package world

func (d Doc) Splice(from, to uint64, replacement []string) (Doc, error) {
	if err := d.check(from, to); err != nil {
		return Doc{}, err
	}
	lines := make([]string, 0, len(d.Lines))
	lines = append(lines, d.Lines[:from-1]...)
	lines = append(lines, replacement...)
	lines = append(lines, d.Lines[to:]...)
	return Doc{Lines: lines, TrailingNewline: d.TrailingNewline}, nil
}

func (d Doc) Insert(after uint64, insertion []string) (Doc, error) {
	if after > d.Count() {
		return Doc{}, errInsertAnchor
	}
	lines := make([]string, 0, len(d.Lines)+len(insertion))
	lines = append(lines, d.Lines[:after]...)
	lines = append(lines, insertion...)
	lines = append(lines, d.Lines[after:]...)
	return Doc{Lines: lines, TrailingNewline: d.TrailingNewline}, nil
}

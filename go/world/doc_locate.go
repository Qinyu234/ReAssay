package world

func locateBlock(doc Doc, post, anchor []byte, hint uint64) (int, error) {
	postLines, err := DecodeBlock(post)
	if err != nil {
		return 0, err
	}
	if len(postLines) > 0 {
		var starts []int
		if len(doc.Lines) >= len(postLines) {
			for start := 0; start <= len(doc.Lines)-len(postLines); start++ {
				if equalLines(doc.Lines[start:start+len(postLines)], postLines) {
					starts = append(starts, start)
				}
			}
		}
		return pickUnique(starts, hint, errGoneReplaced)
	}
	line, present, err := DecodeAnchor(anchor)
	if err != nil {
		return 0, err
	}
	if !present {
		return 0, nil
	}
	var starts []int
	for index, text := range doc.Lines {
		if text == line {
			starts = append(starts, index+1)
		}
	}
	kept := starts[:0]
	for _, start := range starts {
		if start <= len(doc.Lines) {
			kept = append(kept, start)
		}
	}
	return pickUnique(kept, hint, errGoneAnchor)
}

func pickUnique(starts []int, hint uint64, missing error) (int, error) {
	switch len(starts) {
	case 0:
		return 0, missing
	case 1:
		return starts[0], nil
	default:
		if hint >= 1 && containsInt(starts, int(hint-1)) {
			return int(hint - 1), nil
		}
		return 0, errAmbiguous
	}
}

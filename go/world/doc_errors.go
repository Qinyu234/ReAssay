package world

import "errors"

var (
	errNotUTF8       = errors.New("edit needs utf-8 content")
	errRangeBounds   = errors.New("line range out of bounds (lines are 1-based)")
	errInsertAnchor  = errors.New("insert anchor out of bounds")
	errBlockNewline  = errors.New("line block must end with a newline")
	errAnchorMarker  = errors.New("bad anchor marker")
	errAnchorOneLine = errors.New("an anchor is one line")
	errAmbiguous     = errors.New("ambiguous anchor: the same lines occur more than once")
	errGoneReplaced  = errors.New("the lines this instruction replaced are gone from the file")
	errGoneAnchor    = errors.New("the line this instruction hung on is gone from the file")
)

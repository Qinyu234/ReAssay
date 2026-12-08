package gateway

import "errors"

var (
	errArgs = errors.New("fake engine: wrong argument count")

	errNoRows = errors.New("fake engine: no rows in result set")

	errColumnCount = errors.New("fake row: scan arity mismatch")
)

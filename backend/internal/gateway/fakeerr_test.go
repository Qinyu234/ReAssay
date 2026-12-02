package gateway

import "errors"

// Harness-level sentinel errors. They exist so the fake engine and fake row report
// failures the way database/sql does, without importing it.

var (
	// errArgs reports the wrong argument count for a faked statement.
	errArgs = errors.New("fake engine: wrong argument count")
	// errNoRows reports an empty result, as sql.ErrNoRows does.
	errNoRows = errors.New("fake engine: no rows in result set")
	// errColumnCount reports a Scan arity mismatch, as database/sql does.
	errColumnCount = errors.New("fake row: scan arity mismatch")
)

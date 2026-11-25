package hlc

import (
	"testing"
	"time"
)

func TestObserveRemoteAheadBound(t *testing.T) {
	const wall = int64(1_700_000_000_000)
	limit := int64(DefaultMaxRemoteAhead / time.Millisecond)

	t.Run("accepted exactly at the bound",
		func(t *testing.T) { (&reassayLit588ef888Capture{v0: wall, v1: limit}).reassayLit588ef888(t) })

	t.Run("clearly ahead is rejected without polluting state",
		func(t *testing.T) { (&reassayLitdb709690Capture{v0: wall, v1: limit}).reassayLitdb709690(t) })
}

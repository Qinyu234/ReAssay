package hlc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Limits of the wire/schema representation. Named locally rather than pulled from
// math so the saturation behaviour is visible in one place.
const (
	// MaxCounter is the largest logical counter that fits hlc_counter.
	MaxCounter uint32 = 0xFFFFFFFF
	// MaxWallMs is the largest wall clock value that fits hlc_wall_ms.
	MaxWallMs int64 = math.MaxInt64
	// counterRolloverMs is the wall increment applied when the counter is
	// exhausted: one millisecond, the smallest representable step.
	counterRolloverMs int64 = 1
)

// textSeparator separates the wall and counter fields in the text form.
const textSeparator = '.'

// zeroTimestampWall is the wall component of the zero Timestamp, which doubles as
// "never persisted" for the store layer.
const zeroTimestampWall int64 = 0

// Timestamp is a hybrid logical clock reading.
//
// Ordering is lexicographic on (WallMs, Counter). The zero Timestamp is the
// smallest non-negative value and doubles as "never persisted" for the store
// layer.
type Timestamp struct {
	WallMs  int64
	Counter uint32
}

// IsZero reports whether t is the zero Timestamp.
func (t Timestamp) IsZero() bool {
	return t.WallMs == zeroTimestampWall && t.Counter == 0
}

// Compare returns -1, 0 or +1 as t is less than, equal to, or greater than o.
func (t Timestamp) Compare(o Timestamp) int {
	switch {
	case t.WallMs < o.WallMs:
		return -1
	case t.WallMs > o.WallMs:
		return 1
	case t.Counter < o.Counter:
		return -1
	case t.Counter > o.Counter:
		return 1
	}
	return 0
}

// Before reports whether t orders strictly before o.
func (t Timestamp) Before(o Timestamp) bool { return t.Compare(o) < 0 }

// After reports whether t orders strictly after o.
func (t Timestamp) After(o Timestamp) bool { return t.Compare(o) > 0 }

// String renders the timestamp as "<wall_ms>.<counter>", e.g. "1700000000000.3".
// This is also the on-disk form used by FileStore.
func (t Timestamp) String() string {
	return strconv.FormatInt(t.WallMs, 10) + string(textSeparator) +
		strconv.FormatUint(uint64(t.Counter), 10)
}

// AppendText appends the String() form to b.
func (t Timestamp) AppendText(b []byte) ([]byte, error) {
	b = strconv.AppendInt(b, t.WallMs, 10)
	b = append(b, byte(textSeparator))
	b = strconv.AppendUint(b, uint64(t.Counter), 10)
	return b, nil
}

// MarshalText implements encoding.TextMarshaler.
func (t Timestamp) MarshalText() ([]byte, error) { return t.AppendText(nil) }

// UnmarshalText parses the String() form.
func (t *Timestamp) UnmarshalText(text []byte) error {
	parsed, err := ParseTimestamp(string(text))
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

// ParseTimestamp parses "<wall_ms>.<counter>".
//
// The wall component may be negative: Timestamp's wall is an int64, so every such
// value exists, and the text codec round-trips all of them (FuzzTimestampText
// asserts exactly that). Rejecting a negative *persisted bound* is Open's job, not
// the parser's, because it is a property of the restore path rather than of the
// encoding.
func ParseTimestamp(s string) (Timestamp, error) {
	s = strings.TrimSpace(s)
	wallPart, ctrPart, ok := splitTimestamp(s)
	if !ok {
		return Timestamp{}, fmt.Errorf("hlc: malformed timestamp %q: missing %q", s, string(textSeparator))
	}
	wall, err := strconv.ParseInt(wallPart, 10, 64)
	if err != nil {
		return Timestamp{}, fmt.Errorf("hlc: malformed wall clock in %q: %w", s, err)
	}
	ctr, err := strconv.ParseUint(ctrPart, 10, 32)
	if err != nil {
		return Timestamp{}, fmt.Errorf("hlc: malformed counter in %q: %w", s, err)
	}
	return Timestamp{WallMs: wall, Counter: uint32(ctr)}, nil
}

// splitTimestamp cuts s at its single separator, rejecting a missing one and any
// extra one (so "1.2.3" fails rather than silently parsing as 1.2).
func splitTimestamp(s string) (wall, counter string, ok bool) {
	dot := strings.IndexByte(s, textSeparator)
	if !foundTextSeparator(dot) {
		return "", "", false
	}
	wall, counter = s[:dot], s[dot+1:]
	if wall == "" || counter == "" || counterHasSeparator(counter) {
		return "", "", false
	}
	return wall, counter, true
}

// advance returns the immediate successor of t.
//
// When the counter is exhausted the wall component is bumped by one millisecond
// and the counter restarts at 0; (w, MaxCounter) < (w+1, 0), so ordering is
// preserved.
//
// SAFETY: this saturation is what keeps the monotonicity invariant total. At the
// absolute ceiling advance(t) == t, so the clock is non-decreasing rather than
// wrapping to a value that would sort before every timestamp already issued.
// Reaching MaxWallMs requires wall time in the year 292 million, so this is a
// total-function guard, not a real operating mode.
func advance(t Timestamp) Timestamp {
	if t.Counter < MaxCounter {
		return Timestamp{WallMs: t.WallMs, Counter: t.Counter + 1}
	}
	if t.WallMs < MaxWallMs {
		return Timestamp{WallMs: t.WallMs + counterRolloverMs, Counter: 0}
	}
	return t
}

// laterWall returns the greater of a and b.
func laterWall(a, b int64) int64 {
	if laterWallPreferB(a, b) {
		return b
	}
	return a
}

// foundTextSeparator reports whether s contains the wall/counter separator.
func foundTextSeparator(dot int) bool { return dot >= 0 }

// counterHasSeparator reports any second '.' inside the counter field.
func counterHasSeparator(counter string) bool {
	return strings.IndexByte(counter, textSeparator) >= 0
}

// laterWallPreferB reports whether b is strictly greater than a.
func laterWallPreferB(a, b int64) bool { return b > a }

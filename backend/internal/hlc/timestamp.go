package hlc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	MaxCounter uint32 = 0xFFFFFFFF

	MaxWallMs int64 = math.MaxInt64

	counterRolloverMs int64 = 1
)

const textSeparator = '.'

const zeroTimestampWall int64 = 0

type Timestamp struct {
	WallMs  int64
	Counter uint32
}

func (t Timestamp) IsZero() bool {
	return t.WallMs == zeroTimestampWall && t.Counter == 0
}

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

func (t Timestamp) Before(o Timestamp) bool { return t.Compare(o) < 0 }

func (t Timestamp) After(o Timestamp) bool { return t.Compare(o) > 0 }

func (t Timestamp) String() string {
	return strconv.FormatInt(t.WallMs, 10) + string(textSeparator) +
		strconv.FormatUint(uint64(t.Counter), 10)
}

func (t Timestamp) AppendText(b []byte) ([]byte, error) {
	b = strconv.AppendInt(b, t.WallMs, 10)
	b = append(b, byte(textSeparator))
	b = strconv.AppendUint(b, uint64(t.Counter), 10)
	return b, nil
}

func (t Timestamp) MarshalText() ([]byte, error) { return t.AppendText(nil) }

func (t *Timestamp) UnmarshalText(text []byte) error {
	parsed, err := ParseTimestamp(string(text))
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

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

// SAFETY: this saturation is what keeps the monotonicity invariant total. At the

func advance(t Timestamp) Timestamp {
	if t.Counter < MaxCounter {
		return Timestamp{WallMs: t.WallMs, Counter: t.Counter + 1}
	}
	if t.WallMs < MaxWallMs {
		return Timestamp{WallMs: t.WallMs + counterRolloverMs, Counter: 0}
	}
	return t
}

func laterWall(a, b int64) int64 {
	if laterWallPreferB(a, b) {
		return b
	}
	return a
}

func foundTextSeparator(dot int) bool { return dot >= 0 }

func counterHasSeparator(counter string) bool {
	return strings.IndexByte(counter, textSeparator) >= 0
}

func laterWallPreferB(a, b int64) bool { return b > a }

package hlc

import (
	"fmt"
	"strconv"
)

func ParseStamp(s string) (Stamp, error) {
	const prefixLen = wallDigits + 1 + counterDigits + 1
	if len(s) < prefixLen {
		return Stamp{}, fmt.Errorf("hlc: stamp %q is too short; at least %d bytes required", s, prefixLen)
	}
	counterStart := wallDigits + 1
	counterEnd := counterStart + counterDigits
	if s[wallDigits] != '-' || s[counterEnd] != '-' {
		return Stamp{}, fmt.Errorf("hlc: stamp %q is not in %%013d-%%010d-node format", s)
	}

	wall, err := strconv.ParseInt(s[:wallDigits], 10, 64)
	if err != nil {
		return Stamp{}, fmt.Errorf("hlc: stamp %q has invalid Wall: %w", s, err)
	}
	if wall < 0 {
		return Stamp{}, fmt.Errorf("hlc: stamp %q has a negative Wall; fixed-width encoding does not support it", s)
	}
	counter, err := strconv.ParseUint(s[counterStart:counterEnd], 10, 32)
	if err != nil {
		return Stamp{}, fmt.Errorf("hlc: stamp %q has invalid Counter: %w", s, err)
	}
	return Stamp{Wall: wall, Counter: uint32(counter), Node: s[counterEnd+1:]}, nil
}

package hlc

import (
	"fmt"
	"sort"
	"testing"
)

func TestStringOrderMatchesCompare(t *testing.T) {
	const n = 1000
	stamps := make([]Stamp, 0, n)
	for i := 0; i < n; i++ {
		stamps = append(stamps, Stamp{
			Wall:    int64(1_700_000_000_000 + (i*37)%97),
			Counter: uint32((i * 131) % 10_000),
			Node:    fmt.Sprintf("node-%02d", i%13),
		})
	}

	byCompare := append([]Stamp(nil), stamps...)
	sort.Slice(byCompare, func(i, j int) bool { return Compare(byCompare[i], byCompare[j]) < 0 })

	byString := append([]Stamp(nil), stamps...)
	sort.Slice(byString, func(i, j int) bool { return byString[i].String() < byString[j].String() })

	for i := range byCompare {
		if byCompare[i] != byString[i] {
			t.Fatalf("item %d sorted differently: Compare order=%v, string order=%v", i, byCompare[i], byString[i])
		}
	}

	encoded := make([]string, 0, n)
	for _, s := range stamps {
		encoded = append(encoded, s.String())
	}
	sort.Strings(encoded)

	var prev Stamp
	for i, s := range encoded {
		got, err := ParseStamp(s)
		if err != nil {
			t.Fatalf("cannot parse sorted string %d %q: %v", i, s, err)
		}
		if i > 0 && Compare(prev, got) > 0 {
			t.Fatalf("string order conflicts with logical order: %v > %v (source %q)", prev, got, s)
		}
		prev = got
	}
}

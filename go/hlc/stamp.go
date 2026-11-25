package hlc

import (
	"fmt"
	"strconv"
)

type Stamp struct {
	Wall    int64
	Counter uint32
	Node    string
}

func Compare(a, b Stamp) int {
	switch {
	case a.Wall < b.Wall:
		return -1
	case a.Wall > b.Wall:
		return 1
	case a.Counter < b.Counter:
		return -1
	case a.Counter > b.Counter:
		return 1
	case a.Node < b.Node:
		return -1
	case a.Node > b.Node:
		return 1
	default:
		return 0
	}
}

func (s Stamp) String() string {
	return fmt.Sprintf("%013d-%010d-%s", s.Wall, s.Counter, s.Node)
}

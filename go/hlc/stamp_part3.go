package hlc

import "fmt"

func _ra6da6e77aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6da6e77aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s Stamp) String() string {
	return fmt.Sprintf("%013d-%010d-%s", s.Wall, s.Counter, s.Node)
}

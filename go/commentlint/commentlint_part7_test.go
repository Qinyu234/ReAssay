package commentlint

import (
	"path/filepath"
	"testing"
)

func _ra57379071All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra57379071Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestScanMissingRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "absent")
	if _, err := Scan(root); err == nil {
		t.Fatal("missing root directory should return an error")
	}
}

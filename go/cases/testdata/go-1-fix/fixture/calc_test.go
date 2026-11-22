package calc

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Fatalf("Add(2, 3) = %d，想要 5", got)
	}
}

func TestAddNegative(t *testing.T) {
	if got := Add(-1, 1); got != 0 {
		t.Fatalf("Add(-1, 1) = %d，想要 0", got)
	}
}

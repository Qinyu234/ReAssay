package world

import (
	"errors"
	"testing"
)

func TestReservedDeviceNameBoundaries(t *testing.T) {
	for _, tc := range reservedNameCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := reservedName(tc.name); got != tc.reserved {
				t.Fatalf("reservedName(%q) = %v, want %v", tc.name, got, tc.reserved)
			}
			if got := validSegment(tc.name); got == tc.reserved {
				t.Fatalf("validSegment(%q) = %v, conflicts with reservedName=%v", tc.name, got, tc.reserved)
			}
		})
	}

	w := tempWorld(t)
	for _, name := range []string{"COM1", "lpt9.txt", "CON.txt"} {
		if err := w.WriteBytes(name, []byte("pwn")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("WriteBytes(%q) = %v, want ErrInvalidPath", name, err)
		}
	}
	for _, name := range []string{"COM10", "LPT10"} {
		if err := w.WriteBytes(name, []byte("ok")); err != nil {
			t.Errorf("WriteBytes(%q) = %v, want success", name, err)
		}
	}
}

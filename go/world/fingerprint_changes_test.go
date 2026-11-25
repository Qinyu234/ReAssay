package world

import "testing"

func TestFingerprintChanges(t *testing.T) {
	for _, test := range fingerprintMutations {
		t.Run(test.name, func(t *testing.T) {
			w := tempWorld(t)
			baselineState(t, w)
			before := fingerprintNow(t, w)
			test.mutate(t, w)
			if after := fingerprintNow(t, w); after == before {
				t.Fatalf("fingerprint unchanged after %s", test.name)
			}
		})
	}
}

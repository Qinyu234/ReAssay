package bash

import (
	"errors"
	"testing"

	"reassay/world"
)

func TestTamperedErrorsCarrySentinel(t *testing.T) {
	before := world.StateFingerprint{Digest: "a"}
	after := world.StateFingerprint{Digest: "b"}

	if err := stateTamperedError(before, after); !errors.Is(err, ErrWorldMayBeDirty) {
		t.Errorf("the fingerprint mismatch error does not carry ErrWorldMayBeDirty: %v", err)
	}
	if err := linkTamperedError([]string{"a/b"}); !errors.Is(err, ErrWorldMayBeDirty) {
		t.Errorf("the new-link error does not carry ErrWorldMayBeDirty: %v", err)
	}
}

func TestPreRunErrorsDoNotCarrySentinel(t *testing.T) {
	if errors.Is(errors.New("x"), ErrWorldMayBeDirty) {
		t.Fatal("an ordinary error must not match")
	}
}

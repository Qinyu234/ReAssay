package world

import (
	"errors"
	"strings"
	"testing"
)

func requireIrreversibleEffect(t *testing.T, err error, wants ...string) {
	t.Helper()
	var irreversible ErrIrreversible
	if !errors.As(err, &irreversible) {
		t.Fatalf("error type = %T, want ErrIrreversible: %v", err, err)
	}
	for _, want := range wants {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("rejection message is missing %q:\n%s", want, err)
		}
	}
}

func TestEffectUndoRefuses(t *testing.T) {
	w := tempWorld(t)
	pair, err := EffectPair(Effect{
		Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old",
	})
	if err != nil {
		t.Fatal(err)
	}
	err = pair.Inverse.Apply(w)
	if err == nil {
		t.Fatal("ext.effect_undo unexpectedly succeeded: it must not perform any action")
	}
	requireIrreversibleEffect(t, err, "head-old", "git -C . reset --hard head-old", "no byte-level inverse")
}

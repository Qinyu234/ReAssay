package world

import "testing"

func TestEffectTier2NeverPretends(t *testing.T) {
	if _, err := EffectPair(Effect{
		Tier: 2, Resource: "net", Identity: "curl https://example.test",
		Why: "we can neither see nor compensate for changes made in the remote system",
	}); err != nil {
		t.Fatalf("tier 2 should only pass when Why is provided: %v", err)
	}
	if _, err := EffectPair(Effect{
		Tier: 2, Resource: "net", Identity: "curl x", Compensation: "run curl again",
		Why: "the remote is not observable",
	}); err == nil {
		t.Fatal("tier 2 passed with a compensation action: that pretends compensation is possible")
	}
	if _, err := EffectPair(Effect{
		Tier: 2, Resource: "net", Identity: "curl x",
	}); err == nil {
		t.Fatal("tier 2 passed without Why: if it cannot be compensated, say why")
	}
	if _, err := EffectPair(Effect{Tier: 1, Resource: "git", Identity: "x"}); err == nil {
		t.Fatal("tier 1 passed without a compensation action: an unexplained compensation is no compensation")
	}
	if _, err := EffectPair(Effect{Tier: 3, Resource: "x", Compensation: "y"}); err == nil {
		t.Fatal("tier 3 was accepted: only tiers 1 and 2 are supported")
	}
}

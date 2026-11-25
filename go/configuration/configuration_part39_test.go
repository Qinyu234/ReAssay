package configuration_test

import (
	"reassay/configuration"
	"testing"
)

func _rae4869d87All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae4869d87Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestConfigurationDigestIgnoresMetadata(t *testing.T) {
	first := fullRevision()
	first.Revision = 1
	first.CreatedAt = 100
	second := fullRevision()
	second.Revision = 99
	second.CreatedAt = 200
	if digestOfRevision(t, first) != digestOfRevision(t, second) {
		t.Fatal("Revision/CreatedAt should not affect the digest")
	}
}
func TestConfigurationDigestNormalizesNilSlices(t *testing.T) {
	withNil := fullRevision()
	withNil.Instructions = nil
	withNil.Components = nil
	withEmpty := fullRevision()
	withEmpty.Instructions = []string{}
	withEmpty.Components = []configuration.Component{}
	if digestOfRevision(t, withNil) != digestOfRevision(t, withEmpty) {
		t.Fatal("nil and empty slices should produce the same digest")
	}
}
func TestConfigurationDigestSensitiveToSemanticFields(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*configuration.Revision)
	}{{"provider", func(r *configuration.Revision) {
		r.Provider = "anthropic"
	}}, {"model", func(r *configuration.Revision) {
		r.Model = "gpt-y"
	}}, {"persona", func(r *configuration.Revision) {
		r.Persona = "reviewer"
	}}, {"instruction", func(r *configuration.Revision) {
		r.Instructions[0] = "instruction_changed"
	}}, {"extra instruction", func(r *configuration.Revision) {
		r.Instructions = append(r.Instructions, "instruction_c")
	}}, {"component kind", func(r *configuration.Revision) {
		r.Components[0].Kind = "tool"
	}}, {"component id", func(r *configuration.Revision) {
		r.Components[0].ID = "mcp_b"
	}}, {"component version", func(r *configuration.Revision) {
		r.Components[0].Version = "9.9.9"
	}}, {"extra component", func(r *configuration.Revision) {
		r.Components = append(r.Components, configuration.Component{Kind: "mcp", ID: "mcp_b"})
	}}, {"context tokens", func(r *configuration.Revision) {
		r.Budget.ContextTokens++
	}}, {"max steps", func(r *configuration.Revision) {
		r.Budget.MaxSteps++
	}}, {"concurrency", func(r *configuration.Revision) {
		r.Budget.Concurrency++
	}}, {"temperature", func(r *configuration.Revision) {
		r.Params.Temperature += 0.1
	}}, {"max output", func(r *configuration.Revision) {
		r.Params.MaxOutput++
	}}, {"thinking", func(r *configuration.Revision) {
		r.Params.Thinking = "high"
	}}}
	base := digestOfRevision(t, fullRevision())
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := fullRevision()
			tc.mutate(&changed)
			if got := digestOfRevision(t, changed); got == base {
				t.Fatalf("digest did not change after %s changed: %s", tc.name, got)
			}
		})
	}
}
func TestConfigurationDigestInstructionOrder(t *testing.T) {
	forward := fullRevision()
	reversed := fullRevision()
	reversed.Instructions = []string{"instruction_b", "instruction_a"}
	if digestOfRevision(t, forward) == digestOfRevision(t, reversed) {
		t.Fatal("instruction order should affect the digest")
	}
}
func TestConfigurationDigestComponentOrder(t *testing.T) {
	forward := fullRevision()
	reversed := fullRevision()
	reversed.Components = []configuration.Component{forward.Components[2], forward.Components[1], forward.Components[0]}
	if digestOfRevision(t, forward) == digestOfRevision(t, reversed) {
		t.Fatal("component order should affect the digest")
	}
}

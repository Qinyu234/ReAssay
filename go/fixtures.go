// Synthetic *planning* data for the skeleton UI.
//
// Scope is deliberately narrow: these fill "what are we going to study"
// panels (task set, dimensions, policy, eval, approvals) so the information
// architecture can be judged before the kernel has those concepts.
//
// Hard boundary: nothing here is ever appended to the journal, stored as a
// blob, or read by the kernel. Evidence — snapshots, runs, diffs, conclusions,
// grants, reproducibility — is never fabricated. A product whose evidence can
// be invented has no reason to exist.
//
// Every panel carrying these values is labelled FIXTURE, and the whole set can
// be turned off with REASSAY_FIXTURES=off.

package main

type FixtureTask struct {
	ID     string
	Label  string
	Group  string
	Status string
}

type FixtureDimension struct {
	Name   string
	Values string
	Mode   string
}

type FixturePolicy struct {
	Key   string
	Value string
}

type FixtureMetric struct {
	Name  string
	Value string
	Note  string
}

type FixtureApproval struct {
	ID    string
	Kind  string
	State string
	Age   string
}

type FixtureSet struct {
	Tasks      []FixtureTask
	Dimensions []FixtureDimension
	Policy     []FixturePolicy
	Metrics    []FixtureMetric
	Approvals  []FixtureApproval
}

var FixtureData = FixtureSet{
	Tasks: []FixtureTask{
		{"T-104", "read clause 7", "contracts", "ready"},
		{"T-105", "summarize indemnity", "contracts", "ready"},
		{"T-106", "compare two readers", "readers", "ready"},
		{"T-107", "audit grant window", "policy", "blocked"},
	},
	Dimensions: []FixtureDimension{
		{"tool version", "read@1 / read@2 / read@3", "variable"},
		{"input origin", "pin / acquire", "controlled"},
		{"capability", "read (fixed)", "fixed"},
	},
	Policy: []FixturePolicy{
		{"objective", "understand, not select"},
		{"budget", "not configured"},
		{"selection", "disabled · see 09"},
	},
	Metrics: []FixtureMetric{
		{"paired runs", "12", "synthetic"},
		{"reproducible", "9 / 12", "synthetic"},
		{"mean diff keys", "2.4", "synthetic"},
		{"verdicts emitted", "0", "by design"},
	},
	Approvals: []FixtureApproval{
		{"A-21", "human call", "pending", "2m ago"},
		{"A-22", "write grant", "pending", "8m ago"},
	},
}

// FixtureNotice is the one sentence every fabricated panel must carry.
const FixtureNotice = "Synthetic values for layout only — not recorded by the kernel."

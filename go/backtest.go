package main

import (
	"fmt"
	"sort"
	"strings"
)

const (
	ArmBaseline = "baseline"
	ArmVariant  = "variant"
)

const ClaimAttribution = "attribution"

type Divergence struct {
	Key          string `json:"key"`
	Kind         string `json:"kind"`
	Expected     string `json:"expected,omitempty"`
	Got          string `json:"got,omitempty"`
	ExpectedText string `json:"expected_text,omitempty"`
	GotText      string `json:"got_text,omitempty"`
	Detail       string `json:"detail,omitempty"`
}

const (
	DivergenceWorldDrift = "world_drift"

	DivergenceOutputMismatch = "output_mismatch"

	DivergenceMissingInput = "missing_input"

	DivergenceMissingOutput = "missing_recorded_output"
)

type ArmResult struct {
	Arm      string        `json:"arm"`
	Tool     string        `json:"tool"`
	Executed bool          `json:"executed"`
	Obs      []Observation `json:"obs"`
	Events   []Event       `json:"events,omitempty"`
}

type DiffRow struct {
	Key          string `json:"key"`
	Baseline     string `json:"baseline"`
	Variant      string `json:"variant"`
	BaselineText string `json:"baseline_text,omitempty"`
	VariantText  string `json:"variant_text,omitempty"`
}

type Conclusion struct {
	Claim       string    `json:"claim"`
	Diverged    bool      `json:"diverged"`
	Diff        []DiffRow `json:"diff"`
	Attribution []string  `json:"attribution"`
	Schedule    []Event   `json:"schedule"`
}

func (c Conclusion) Validate() error {
	if c.Claim != ClaimAttribution {
		return fmt.Errorf("%w: %q — fork output may only attribute", ErrClaim, c.Claim)
	}
	return nil
}

const (
	ReproducibilityVerified   = "verified"
	ReproducibilityDiverged   = "diverged"
	ReproducibilityNotClaimed = "not_claimed"
)

type Report struct {
	RunID           string       `json:"run_id"`
	Checkpoint      string       `json:"checkpoint"`
	Mode            Mode         `json:"mode"`
	InputOrigin     string       `json:"input_origin"`
	BaselineTool    string       `json:"baseline_tool"`
	VariantTool     string       `json:"variant_tool"`
	Reproducibility string       `json:"reproducibility"`
	Divergences     []Divergence `json:"divergences,omitempty"`
	Arms            []ArmResult  `json:"arms"`
	Diff            []DiffRow    `json:"diff,omitempty"`
	Conclusion      *Conclusion  `json:"conclusion,omitempty"`
	Warning         string       `json:"warning,omitempty"`
}

type Backtest struct {
	RunID        string
	Checkpoint   string
	CheckpointAt int64
	Mode         Mode
	Inputs       InputSet
	Baseline     Tool
	Variant      Tool
	Store        *Store
	CurrentWorld map[string]string
	Now          int64
}

func (b Backtest) validate() error {
	if b.Store == nil {
		return fmt.Errorf("backtest needs a store")
	}
	if b.Checkpoint == "" {
		return fmt.Errorf("backtest needs a checkpoint; picking one silently would hide which state was compared")
	}
	if len(b.Inputs.Obs) == 0 {
		return fmt.Errorf("backtest needs at least one observation")
	}

	if want := b.Mode.Origin(); b.Inputs.Origin != want {
		return fmt.Errorf("%w: mode %s needs origin %q, got %q",
			ErrMixedInput, b.Mode, want, b.Inputs.Origin)
	}

	if b.Baseline.Capability() != b.Variant.Capability() {
		return fmt.Errorf("%w: baseline is %s, variant is %s — different capabilities are not one variable",
			ErrSameTool, b.Baseline.Capability(), b.Variant.Capability())
	}

	if b.Baseline.Name() == b.Variant.Name() {
		return fmt.Errorf("%w: both arms are %s — nothing was swapped",
			ErrSameTool, b.Baseline.Name())
	}
	return nil
}

func (b Backtest) Run() (Report, error) {
	if err := b.validate(); err != nil {
		return Report{}, err
	}

	report := Report{
		RunID:           b.RunID,
		Checkpoint:      b.Checkpoint,
		Mode:            b.Mode,
		InputOrigin:     b.Inputs.Origin,
		BaselineTool:    b.Baseline.Name(),
		VariantTool:     b.Variant.Name(),
		Reproducibility: ReproducibilityNotClaimed,
	}

	if b.Mode == ModeReplay {
		report.Divergences = b.reproduce()
		if len(report.Divergences) > 0 {
			report.Reproducibility = ReproducibilityDiverged
			report.Warning = "replay diverged: the recorded history could not be reproduced, so no attribution is made"
			return report, nil
		}
		report.Reproducibility = ReproducibilityVerified
		if b.CurrentWorld == nil {
			report.Warning = "no live world was supplied, so only recorded self-consistency was checked"
		}
	} else {
		report.Warning = "explore acquired fresh inputs, so this run makes no reproducibility claim"
	}

	baseline, err := b.runBaseline()
	if err != nil {
		return Report{}, err
	}
	variant, err := b.runVariant()
	if err != nil {
		return Report{}, err
	}
	report.Arms = []ArmResult{baseline, variant}

	diff, err := b.diff(baseline.Obs, variant.Obs)
	if err != nil {
		return Report{}, err
	}
	report.Diff = diff

	if len(diff) > 0 {
		conclusion := Conclusion{
			Claim:    ClaimAttribution,
			Diverged: true,
			Diff:     diff,
			Attribution: []string{fmt.Sprintf(
				"the difference is attributable to swapping %s -> %s on capability %s over %d pinned input(s)",
				b.Baseline.Name(), b.Variant.Name(), b.Variant.Capability(), len(b.Inputs.Obs))},
			Schedule: variant.Events,
		}
		if err := conclusion.Validate(); err != nil {
			return Report{}, err
		}
		report.Conclusion = &conclusion
	}
	return report, nil
}

func (b Backtest) reproduce() []Divergence {
	var divergences []Divergence

	for _, observation := range b.Inputs.Obs {

		if observation.In == "" {
			divergences = append(divergences, Divergence{
				Key: observation.Key, Kind: DivergenceMissingInput,
				Detail: "the record carries no input blob for this key",
			})
			continue
		}
		in, err := b.Store.Get(observation.In)
		if err != nil {
			divergences = append(divergences, Divergence{
				Key: observation.Key, Kind: DivergenceMissingInput,
				Expected: observation.In, Detail: err.Error(),
			})
			continue
		}

		if observation.Out == "" {
			divergences = append(divergences, Divergence{
				Key: observation.Key, Kind: DivergenceMissingOutput,
				Detail: "the record carries no output blob for this key",
			})
			continue
		}
		recorded, err := b.Store.Get(observation.Out)
		if err != nil {
			divergences = append(divergences, Divergence{
				Key: observation.Key, Kind: DivergenceMissingOutput,
				Expected: observation.Out, Detail: err.Error(),
			})
			continue
		}

		if b.CurrentWorld != nil {
			current, ok := b.CurrentWorld[observation.Key]
			switch {
			case !ok:
				divergences = append(divergences, Divergence{
					Key: observation.Key, Kind: DivergenceWorldDrift,
					Expected: observation.In,
					Detail:   "the key no longer exists in the current world",
				})
				continue
			case current != observation.In:
				divergences = append(divergences, Divergence{
					Key: observation.Key, Kind: DivergenceWorldDrift,
					Expected: observation.In, Got: current,
					ExpectedText: preview(b.Store, observation.In),
					GotText:      preview(b.Store, current),
					Detail:       "the world bytes changed since the checkpoint",
				})
				continue
			}
		}

		produced, err := b.Baseline.Run(in)
		if err != nil {
			divergences = append(divergences, Divergence{
				Key: observation.Key, Kind: DivergenceOutputMismatch,
				Expected: observation.Out, Detail: err.Error(),
			})
			continue
		}
		got, err := b.Store.Put(produced)
		if err != nil {
			return divergences
		}
		if got != observation.Out {
			divergences = append(divergences, Divergence{
				Key: observation.Key, Kind: DivergenceOutputMismatch,
				Expected: observation.Out, Got: got,
				ExpectedText: string(recorded),
				GotText:      string(produced),
				Detail:       "re-running the recorded tool did not reproduce the recorded output",
			})
		}
	}
	return divergences
}

func (b Backtest) runBaseline() (ArmResult, error) {
	arm := ArmResult{Arm: ArmBaseline, Tool: b.Baseline.Name()}

	if b.Mode == ModeReplay {

		arm.Executed = false
		arm.Obs = append([]Observation(nil), b.Inputs.Obs...)
		return arm, nil
	}

	arm.Executed = true
	for _, observation := range b.Inputs.Obs {
		in, err := b.Store.Get(observation.In)
		if err != nil {
			return ArmResult{}, fmt.Errorf("baseline %s: %w", observation.Key, err)
		}
		out, err := b.Baseline.Run(in)
		if err != nil {
			return ArmResult{}, fmt.Errorf("baseline %s: %w", observation.Key, err)
		}
		id, err := b.Store.Put(out)
		if err != nil {
			return ArmResult{}, err
		}
		arm.Obs = append(arm.Obs, Observation{Key: observation.Key, In: observation.In, Out: id})
	}
	return arm, nil
}

func (b Backtest) runVariant() (ArmResult, error) {
	arm := ArmResult{Arm: ArmVariant, Tool: b.Variant.Name(), Executed: true}
	emitter := &Emitter{}

	for index, observation := range b.Inputs.Obs {
		in, err := b.Store.Get(observation.In)
		if err != nil {
			return ArmResult{}, fmt.Errorf("variant %s: %w", observation.Key, err)
		}
		out, err := b.Variant.Run(in)
		if err != nil {
			return ArmResult{}, fmt.Errorf("variant %s: %w", observation.Key, err)
		}
		id, err := b.Store.Put(out)
		if err != nil {
			return ArmResult{}, err
		}
		arm.Obs = append(arm.Obs, Observation{Key: observation.Key, In: observation.In, Out: id})
		emitter.Raise(index+1, "OBSERVATION", id)
	}
	arm.Events = emitter.Events()
	return arm, nil
}

func (b Backtest) diff(baseline, variant []Observation) ([]DiffRow, error) {
	if len(baseline) != len(variant) {
		return nil, fmt.Errorf("%w: arms saw %d and %d observations",
			ErrMixedInput, len(baseline), len(variant))
	}
	rows := make([]DiffRow, 0, len(baseline))
	for index, left := range baseline {
		right := variant[index]
		if left.Key != right.Key {
			return nil, fmt.Errorf("%w: arm order differs at %d (%q vs %q)",
				ErrMixedInput, index, left.Key, right.Key)
		}
		if left.Out == right.Out {
			continue
		}
		rows = append(rows, DiffRow{
			Key:          left.Key,
			Baseline:     left.Out,
			Variant:      right.Out,
			BaselineText: preview(b.Store, left.Out),
			VariantText:  preview(b.Store, right.Out),
		})
	}
	return rows, nil
}

func PinnedInputs(record RunRecord) (InputSet, error) {
	if len(record.Samples) == 0 {
		return InputSet{}, fmt.Errorf("%w: factual run %s has no samples", ErrMissingPin, record.RunID)
	}
	observations := make([]Observation, 0, len(record.Samples))
	for _, sample := range record.Samples {
		if sample.In == "" {
			return InputSet{}, fmt.Errorf("%w: %s has no input blob", ErrMissingPin, sample.Key)
		}
		observations = append(observations, Observation{Key: sample.Key, In: sample.In, Out: sample.Out})
	}
	return InputSet{Origin: OriginPin, Obs: observations}, nil
}

func (r Report) Summary() string {
	switch r.Reproducibility {
	case ReproducibilityDiverged:
		return "replay diverged — no attribution"
	}
	if r.Conclusion != nil {
		return fmt.Sprintf("%d of %d input(s) differ", len(r.Diff), len(r.Arms[0].Obs))
	}
	return "no difference — the swap changed nothing observable"
}

func joinKeys(keys []string) string { return strings.Join(keys, ", ") }

// A Variant is a view over a pre-registry manifest: the AB path needs to name
// an implementation and build it, and the registry is the only place those
// names live. There is no second table of implementations.
type Variant struct {
	Name       string
	Capability string
	Documented string
	Manifest   Manifest
}

// Build instantiates the tool a manifest names. Both the arm name and the
// capability come from the manifest, so an arm cannot claim one thing and run
// another.
func (v Variant) Build() Tool {
	cap, err := CapabilityFor(v.Manifest.Body.Impl)
	if err != nil {
		return unbuildable{name: v.Name, capability: v.Capability, why: err}
	}
	return capTool{name: v.Name, capability: v.Capability, cap: cap}
}

const (
	CapabilityRead  = "read"
	CapabilityWrite = "write"
)

// BaselineVariant is the arm every swap is compared against.
const BaselineVariant = "read@v1"

// capabilityOfManifest maps a manifest to the capability it exposes, through the
// capability its impl names. One source, so the two cannot drift.
func capabilityOfManifest(m Manifest) string {
	if cap, err := CapabilityFor(m.Body.Impl); err == nil && cap.Name != "" {
		return cap.Name
	}
	if strings.HasPrefix(m.ID, "write") {
		return CapabilityWrite
	}
	return CapabilityRead
}

// armIDs are the manifests the AB path offers as comparison arms. Being
// runnable is not the same as being a swappable arm: the registry also holds
// declared capabilities such as tool.fs_write@v1, which resolve but are not
// something a user should pick between. This list names arms; it does not carry
// implementations, so the registry stays the single table of those.
var armIDs = []string{"read@v1", "read@v2", "read@v3", "write@v1"}

// preVariants reads the arm manifests out of the registry, in armIDs order so
// the result is stable across restarts and map iteration.
func (r *Registry) preVariants() []Variant {
	st := r.state()
	out := make([]Variant, 0, len(armIDs))
	for _, id := range armIDs {
		m, ok := st.pre[id]
		if !ok || m.Body.Kind != "atomic" {
			continue
		}
		if _, err := CapabilityFor(m.Body.Impl); err != nil {
			// Declared-only capabilities are visible in the registry but are
			// not swappable arms: there is nothing to run.
			continue
		}
		out = append(out, Variant{
			Name:       m.ID,
			Capability: capabilityOfManifest(m),
			Documented: m.Body.Abstraction,
			Manifest:   m,
		})
	}
	return out
}

// VariantNames lists the runnable arms, in table order.
func (r *Registry) VariantNames() []string {
	variants := r.arms()
	names := make([]string, 0, len(variants))
	for _, variant := range variants {
		names = append(names, variant.Name)
	}
	return names
}

// LookupVariant finds one runnable arm by name (pre arms + user transform arms).
func (r *Registry) LookupVariant(name string) (Variant, error) {
	for _, variant := range r.arms() {
		if variant.Name == name {
			return variant, nil
		}
	}
	return Variant{}, fmt.Errorf("%w: %q is not in the table (%s)",
		ErrUnknownVar, name, strings.Join(r.VariantNames(), ", "))
}

// arms is the AB table: compiled-in comparison arms plus user atomic manifests
// that name a known pure transform impl (so a registered version can be swapped).
func (r *Registry) arms() []Variant {
	out := r.preVariants()
	seen := make(map[string]bool, len(out))
	for _, v := range out {
		seen[v.Name] = true
	}
	st := r.state()
	ids := make([]string, 0, len(st.user))
	for id := range st.user {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		m := st.user[id]
		if m.Tombstone || m.Body.Kind != "atomic" || m.Body.Impl == "" || seen[id] {
			continue
		}
		cap, err := CapabilityFor(m.Body.Impl)
		if err != nil || cap.Transform == nil {
			continue
		}
		out = append(out, Variant{
			Name:       m.ID,
			Capability: capabilityOfManifest(m),
			Documented: m.Body.Abstraction,
			Manifest:   m,
		})
	}
	return out
}

// capTool adapts a capability to the AB path's Tool interface. An arm is a
// manifest id plus the capability its impl names, so there is no second list of
// implementations anywhere.
type capTool struct {
	name       string
	capability string
	cap        *Capability
}

func (t capTool) Name() string       { return t.name }
func (t capTool) Capability() string { return t.capability }

// Run applies the capability's pure transform to bytes the caller already
// holds. This is the AB path: it compares two versions of one capability over
// the same input, so it supplies the bytes instead of reading the world.
func (t capTool) Run(in []byte) ([]byte, error) {
	if t.cap.Transform == nil {
		return nil, fmt.Errorf("%w: %s has no pure transform to run over given bytes", ErrNoImpl, t.name)
	}
	return t.cap.Transform(in), nil
}

// unbuildable stands in for a manifest whose impl is missing, so a mistaken arm
// fails with a reason instead of a nil pointer.
type unbuildable struct {
	name       string
	capability string
	why        error
}

func (u unbuildable) Name() string               { return u.name }
func (u unbuildable) Capability() string         { return u.capability }
func (u unbuildable) Run([]byte) ([]byte, error) { return nil, u.why }

// preManifests is the compiled-in pre-registry, shared read-only by everything
// that needs to name an arm. Per-server registries add user manifests on top of
// an identical copy; the pre half never differs, so one instance serves.
var preManifests = seedPreRegistry()

// LookupVariant, VariantNames and Variants read the pre-registry only. Server
// paths that include user arms must use Registry.LookupVariant / arms instead.
func LookupVariant(name string) (Variant, error) { return preManifests.LookupVariant(name) }
func VariantNames() []string                     { return preManifests.VariantNames() }
func Variants() []Variant                        { return preManifests.preVariants() }

// preManifestCount is how many manifests the host ships with. Tests assert on
// it instead of a literal, so adding a pre-manifest does not silently break a
// merge-count check.
func preManifestCount() int {
	all, err := preManifests.All()
	if err != nil {
		return 0
	}
	return len(all)
}

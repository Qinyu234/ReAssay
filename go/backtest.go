package main

import (
	"fmt"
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

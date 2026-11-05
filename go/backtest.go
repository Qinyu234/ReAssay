// 基础 AB 测试：同 checkpoint、同输入、只换一个变量、两臂都跑、输出 diff。
//
// 这个文件只回答"两臂差在哪"，不回答"哪个更好"。选择需要重复与分布，
// 这里一次都不做——所以 `Conclusion.Validate` 会拒掉 `selection`。
//
// 三件事在这里落地：
//
//	F4 输入钉住  —— `InputSet.Origin` 与 `Mode` 必须对得上，混用直接拒绝。
//	F8 不可复现  —— replay 下先验"这份历史能不能重现"，不能就报出来、不归因。
//	只换一个变量 —— 能力必须相同、版本必须不同，否则没有比较可言。
package main

import (
	"fmt"
	"strings"
)

// 两条臂。命名固定，因为报告与记录里要按名字查。
const (
	ArmBaseline = "baseline"
	ArmVariant  = "variant"
)

// ClaimATTRIBUTION 是本运行时唯一允许下的结论类型。
const ClaimAttribution = "attribution"

// Divergence 一条"这份历史重现不了"的证据。**分种类**：
// 世界变了、工具变了、记录缺了，是三件不同的事，混成一句就没法处理。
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
	// DivergenceWorldDrift 记录里的字节与世界现在的字节不一致：世界没冻结。
	DivergenceWorldDrift = "world_drift"
	// DivergenceOutputMismatch 用记录里的工具重跑，产出与记录不一致：历史不自洽。
	DivergenceOutputMismatch = "output_mismatch"
	// DivergenceMissingInput 记录的输入 blob 不在库里（被删 / 被改 / 从没写过）。
	DivergenceMissingInput = "missing_input"
	// DivergenceMissingOutput 记录里没有这一条的产出，replay 无从比对。
	DivergenceMissingOutput = "missing_recorded_output"
)

// ArmResult 一条臂的结果。`Executed=false` 表示这次没有真的跑，
// 直接沿用了记录——报告里必须能看出来，否则"两臂都跑了"是假的。
type ArmResult struct {
	Arm      string        `json:"arm"`
	Tool     string        `json:"tool"`
	Executed bool          `json:"executed"`
	Obs      []Observation `json:"obs"`
	Events   []Event       `json:"events,omitempty"`
}

// DiffRow 一行差异。判定用 blob id，文本只给人看。
type DiffRow struct {
	Key          string `json:"key"`
	Baseline     string `json:"baseline"`
	Variant      string `json:"variant"`
	BaselineText string `json:"baseline_text,omitempty"`
	VariantText  string `json:"variant_text,omitempty"`
}

// Conclusion 归因。**只能声称 attribution**。
type Conclusion struct {
	Claim       string    `json:"claim"`
	Diverged    bool      `json:"diverged"`
	Diff        []DiffRow `json:"diff"`
	Attribution []string  `json:"attribution"`
	Schedule    []Event   `json:"schedule"`
}

// Validate 把"归因 ≠ 选择"变成一道检查，而不是一句注释。
func (c Conclusion) Validate() error {
	if c.Claim != ClaimAttribution {
		return fmt.Errorf("%w: %q — fork output may only attribute", ErrClaim, c.Claim)
	}
	return nil
}

// 可复现性三态。**explore 不是"可复现"，是"没声称"**——把两者都写成 true
// 会让报告在一件它没检查过的事情上给出肯定回答。
const (
	ReproducibilityVerified   = "verified"    // replay 且逐条对上了
	ReproducibilityDiverged   = "diverged"    // replay 且对不上，不归因
	ReproducibilityNotClaimed = "not_claimed" // explore：输入是现取的，本来就不承诺世界没变
)

// Report 是一次回测的完整回答。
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

// Backtest 是一次待跑的 AB。
//
// `CurrentWorld` 可空：给了就检查"世界是否还逐字节冻结"，不给就只查记录自洽。
// 这不是可选优化——不给的时候 replay 的结论弱一档，报告里会写明。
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

// validate 是所有拒绝发生的唯一地方：跑之前把"没得比"的情形挡住。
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
	// F4：输入出处与模式必须一致。混用会让"两臂看同一份输入"这个前提消失。
	if want := b.Mode.Origin(); b.Inputs.Origin != want {
		return fmt.Errorf("%w: mode %s needs origin %q, got %q",
			ErrMixedInput, b.Mode, want, b.Inputs.Origin)
	}
	// 只换一个变量：能力必须相同。
	if b.Baseline.Capability() != b.Variant.Capability() {
		return fmt.Errorf("%w: baseline is %s, variant is %s — different capabilities are not one variable",
			ErrSameTool, b.Baseline.Capability(), b.Variant.Capability())
	}
	// 只换一个变量：版本必须不同，否则两臂是同一条。
	if b.Baseline.Name() == b.Variant.Name() {
		return fmt.Errorf("%w: both arms are %s — nothing was swapped",
			ErrSameTool, b.Baseline.Name())
	}
	return nil
}

// Run 跑一次回测。返回的 Report 一定可以被序列化；错误只在"根本没法比"时返回。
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

	// F8：replay 下先确认这份历史能不能重现。**不能重现就不往下走**——
	// 在一个漂移过的世界上比较两臂，量到的是环境噪声，不是工具差异。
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

// reproduce 是 F8 的实现：逐条验"记录里的输入还在不在、世界还对不对、重跑还一样吗"。
func (b Backtest) reproduce() []Divergence {
	var divergences []Divergence

	for _, observation := range b.Inputs.Obs {
		// 1. 输入 blob 必须还在库里，否则这份历史已经不可读了。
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

		// 2. 记录里的产出必须存在——没有产出就无从比对。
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

		// 3. 世界是否还逐字节冻结。只比 blob id，不比你看到的文本。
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

		// 4. 用记录里的工具重跑一次，看产出是否还是记录里的那一段。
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

// runBaseline 跑事实臂：replay 直接沿用记录，explore 真的跑一遍。
func (b Backtest) runBaseline() (ArmResult, error) {
	arm := ArmResult{Arm: ArmBaseline, Tool: b.Baseline.Name()}

	if b.Mode == ModeReplay {
		// **沿用父线那一份观察**：不重算产出，只把记录搬过来。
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

// runVariant 跑变体臂：两臂共用同一份输入，只把工具换掉。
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

// diff 按 blob id 比。文本只填给报告看。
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

// PinnedInputs 从事实臂的记录里取出输入集（replay 的唯一来源）。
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

// Summary 给 UI 用的一句话摘要。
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

// joinKeys 只用于消息。
func joinKeys(keys []string) string { return strings.Join(keys, ", ") }

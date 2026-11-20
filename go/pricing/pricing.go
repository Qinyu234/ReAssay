package pricing

// 计价：价格是数据，公式是代码，验收是人。
//
// 为什么计价不能是一张「单价表」：
//   - DeepSeek 按时段打折（工作日 9-12、14-18 高峰，法定节假日全天空闲）
//   - Anthropic 与 Gemini 按 prompt 长度阶梯计价（超阈值整段提价）
//   - Gemini 的价格带生效日期（$0.75 到 2026-12-31，之后 $1.50）
//   - Gemini 的缓存还有「存储」分量，按 per hour 收费
//
// 所以单价不是标量，是 Price = 分段 × 时段 × 有效期。
// 而「哪些分量、怎么分档、节假日日历」是规则，规则要人读文档写下来。

import (
	"errors"
	"fmt"
	"time"
)

// Currency 是结算币种。不做跨币种换算：换算本身没有唯一正确答案。
type Currency string

const (
	CNY Currency = "CNY"
	USD Currency = "USD"
)

// Component 是计费分量。四家厂商的分量集合不同，缺的分量按 0 计价。
type Component string

const (
	// InputMiss 是输入中未命中缓存的部分。
	InputMiss Component = "input_miss"
	// InputHit 是输入中命中缓存的部分。注意：Anthropic 的 input_tokens 不含它。
	InputHit Component = "input_hit"
	// CacheWrite 是写入缓存的部分，可能分几档 TTL。
	CacheWrite Component = "cache_write"
	// Output 是输出的部分。Gemini 的 thinking token 计入 output。
	Output Component = "output"
)

// Tier 是同一分量下的细分档位，例如缓存 TTL 5min / 1h。
type Tier string

// Usage 是一次调用的用量，**按分量拆开**。
//
// 这里不做「prompt_tokens 含不含缓存」的猜测——那是 wire 层该做的换算，
// 到这一层必须是已经拆干净的量，并且带上「这一整次输入的规模」。
type Usage struct {
	// Tokens 是各分量的 token 数。
	Tokens map[Component]int64
	// Tiers 是分档细分，例如 {"cache_write": "1h"}。空表示用默认档。
	Tiers map[Component]Tier
	// PromptTokens 是这次请求的**总输入规模**，阶梯档位按它判断。
	//
	// 必须是全输入（含缓存命中部分），不是某一个分量的量。
	// 这个字段单独存在，是因为「按哪段长度分档」是厂商的规则，
	// 而「这一段有多长」是事实——事实不该被推算，该被填。
	PromptTokens int64
}

// Total 是该次调用的总 token 数。
func (u Usage) Total() int64 {
	var n int64
	for _, v := range u.Tokens {
		n += v
	}
	return n
}

// Bracket 是按输入规模分档：PromptsAtMost 为 0 表示「不设上限」。
type Bracket struct {
	// PromptsAtMost 是这档覆盖的最大输入规模（含）。0 = 无上限档。
	PromptsAtMost int64
	// PerMillion 是这一档每百万 token 的单价。
	PerMillion float64
}

// Rate 是一个分量在某一档位上的价格。
type Rate struct {
	Component Component
	Tier      Tier
	Currency  Currency
	// Brackets 按 PromptsAtMost 升序；最后一档必须是 0（无上限）。
	Brackets []Bracket
}

// Window 是时段折扣：在一周的某些小时内换一个乘数。
//
// 只为 DeepSeek 存在，但写成通用形状：哪天、几点到几点、乘多少。
// 节假日单独处理（见 Calendar），因为它们不是每周固定的。
type Window struct {
	// Weekdays 是生效的星期（time.Monday 等）。
	Weekdays []time.Weekday
	// FromMinute 是当天起始分钟（含），例如 9:00 = 540。
	FromMinute int
	// ToMinute 是结束分钟（不含），例如 12:00 = 720。
	ToMinute int
	// Multiplier 是乘数。DeepSeek 高峰 = 1.0，空闲 = 0.5。
	Multiplier float64
}

// Calendar 是节假日日历。它是**外部输入**：国务院每年才发布一次。
//
// 缺了它就不能算时段价——不是「猜一个」，因为猜错会让每次高峰调用都少算一半钱。
type Calendar interface {
	// IsHoliday 判断某地某天是否是法定节假日。
	IsHoliday(date time.Time, location string) bool
}

// Validity 是价格的有效期区间。两端都可以为空。
type Validity struct {
	From *time.Time
	To   *time.Time
}

func (v Validity) covers(at time.Time) bool {
	if v.From != nil && at.Before(*v.From) {
		return false
	}
	if v.To != nil && at.After(*v.To) {
		return false
	}
	return true
}

// Model 是一个模型在某一有效期内的计价规则。
type Model struct {
	Vendor   string
	ModelID  string
	Currency Currency
	Rates    []Rate
	// Windows 是时段折扣。空表示不分时段。
	Windows []Window
	// CalendarLocation 是判断节假日用的地区（例如 "CN"）。Windows 非空时必填。
	CalendarLocation string
	Validity         Validity
	// Source 是价格来源的 URL，便于事后核对。
	Source string
	// ScrapedAt 是抓到这份数据的时刻。
	ScrapedAt time.Time
	// AcceptedBy 是验收人。空表示**未验收**，不能用于计算。
	AcceptedBy string
}

// ErrNotAccepted 表示这份价格还没被人验收过。
var ErrNotAccepted = errors.New("价格未验收，拒绝用于计算")

// ErrNoCalendar 表示需要节假日日历但没提供。
var ErrNoCalendar = errors.New("该模型按时段计价，但缺少节假日日历")

// ErrNoWindowMatches 表示某一时刻没有匹配的时段。
var ErrNoWindowMatches = errors.New("没有任何时段覆盖这个时刻")

// ErrNoBracket 表示用量超出所有分档。
var ErrNoBracket = errors.New("用量超出所有分档")

// ErrPromptTokensMissing 表示没给出输入规模，无法判断阶梯档位。
var ErrPromptTokensMissing = errors.New("没给 PromptTokens，无法判断按哪一档计价")

// Charge 是一次计价的完整结果。
//
// 它把「用了哪条规则、乘了多少」都带出来，因为要落进记录：
// 事后争议时能回答「这个数是怎么来的」。
type Charge struct {
	Amount   float64
	Currency Currency
	// Lines 是每个分量的明细。
	Lines []ChargeLine
	// Multiplier 是本次生效的时段乘数。
	Multiplier float64
}

// ChargeLine 是一个分量的明细。
type ChargeLine struct {
	Component  Component
	Tier       Tier
	Tokens     int64
	PerMillion float64
	Multiplier float64
	Amount     float64
}

// Cost 是唯一的计价入口。
//
// 拒绝的几种情况都不是「估算」的借口：
//   - 价格未验收 → ErrNotAccepted
//   - 时段计价但没日历 → ErrNoCalendar
//   - 有阶梯但没给输入规模 → ErrPromptTokensMissing
//   - 用量超出所有分档 → ErrNoBracket
func (m Model) Cost(usage Usage, at time.Time, cal Calendar) (Charge, error) {
	if m.AcceptedBy == "" {
		return Charge{}, ErrNotAccepted
	}
	if !m.Validity.covers(at) {
		return Charge{}, fmt.Errorf("这份价格不覆盖 %s", at.Format(time.RFC3339))
	}

	needsPromptSize := m.hasBrackets()
	if needsPromptSize && usage.PromptTokens == 0 {
		return Charge{}, ErrPromptTokensMissing
	}

	mult, err := m.multiplierAt(at, cal)
	if err != nil {
		return Charge{}, err
	}

	charge := Charge{Currency: m.Currency, Multiplier: mult}
	for _, rate := range m.Rates {
		tokens := usage.Tokens[rate.Component]
		if tokens == 0 {
			continue
		}
		tier := usage.Tiers[rate.Component]
		if rate.Tier != "" && tier != rate.Tier {
			continue
		}
		perMillion, err := rate.unitPrice(usage.PromptTokens)
		if err != nil {
			return Charge{}, fmt.Errorf("%s: %w", rate.Component, err)
		}
		// 金额 = tokens / 1e6 × 单价 × 时段乘数
		amount := float64(tokens) / 1_000_000 * perMillion * mult
		charge.Lines = append(charge.Lines, ChargeLine{
			Component:  rate.Component,
			Tier:       rate.Tier,
			Tokens:     tokens,
			PerMillion: perMillion,
			Multiplier: mult,
			Amount:     amount,
		})
		charge.Amount += amount
	}
	return charge, nil
}

func (m Model) hasBrackets() bool {
	for _, r := range m.Rates {
		if len(r.Brackets) > 1 {
			return true
		}
	}
	return false
}

// unitPrice 按输入规模选档。
//
// 用的是**整次输入的规模**（promptTokens），不是某分量的 token 数——
// Anthropic 与 Gemini 都是「整个 prompt 超过阈值后，所有分量一起按高档计价」。
func (r Rate) unitPrice(promptTokens int64) (float64, error) {
	for _, b := range r.Brackets {
		if b.PromptsAtMost == 0 || promptTokens <= b.PromptsAtMost {
			return b.PerMillion, nil
		}
	}
	return 0, ErrNoBracket
}

func (m Model) multiplierAt(at time.Time, cal Calendar) (float64, error) {
	if len(m.Windows) == 0 {
		return 1, nil
	}
	if cal == nil {
		return 0, ErrNoCalendar
	}
	return m.windowMultiplier(at, cal.IsHoliday(at, m.CalendarLocation))
}

func (m Model) windowMultiplier(at time.Time, holiday bool) (float64, error) {
	// 时区取自 at 本身：调用方负责传对时区的时间点。
	minute := at.Hour()*60 + at.Minute()

	// 两遍查找，顺序很重要。
	//
	// 节假日要的是「全天空闲」这个乘数，而「全天空闲」通常是用一个 0-1440 的兜底窗口表达的。
	// 但那个兜底窗口也声明了所有星期，所以第一遍直接用会把工作日高峰窗口排到前面命中。
	// 因此：节假日先只看「跨越整天」的窗口（真正的节假日档），
	// 再看分段的；工作日按原样顺序匹配。
	if holiday {
		for _, w := range m.Windows {
			if w.FromMinute == 0 && w.ToMinute >= 24*60 {
				return w.Multiplier, nil
			}
		}
	}

	for _, w := range m.Windows {
		if !containsWeekday(w.Weekdays, at.Weekday()) {
			continue
		}
		if minute >= w.FromMinute && minute < w.ToMinute {
			return w.Multiplier, nil
		}
	}
	kind := "工作日"
	if holiday {
		kind = "节假日"
	}
	return 0, fmt.Errorf("%w：%s %s", ErrNoWindowMatches, kind, at.Format("2006-01-02 15:04"))
}

func containsWeekday(days []time.Weekday, d time.Weekday) bool {
	for _, x := range days {
		if x == d {
			return true
		}
	}
	return false
}

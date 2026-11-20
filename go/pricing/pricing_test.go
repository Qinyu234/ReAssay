package pricing

// 四条真实计价规则的回归测试。数字全部取自各家官方计价页（2026-11）。
//
// 写这些测试的目的不是「覆盖代码」，而是把**公式**钉住：
// 价格数字会变，公式不该变；如果哪天公式变了，必须有人在这里看见。

import (
	"fmt"
	"testing"
	"time"
)

// fakeCalendar 只认指定的几天是节假日。
type fakeCalendar map[string]bool

func (c fakeCalendar) IsHoliday(date time.Time, _ string) bool {
	// 日历按北京时间记日期，不按 UTC——否则 UTC+8 的上午会落到前一天。
	return c[date.In(beijing).Format("2006-01-02")]
}

var beijing = time.FixedZone("CST", 8*3600)

func mustTime(t *testing.T, layout, value string, zone *time.Location) time.Time {
	t.Helper()
	parsed, err := time.ParseInLocation(layout, value, zone)
	if err != nil {
		t.Fatalf("解析时间 %q 失败：%v", value, err)
	}
	return parsed
}

// DeepSeek：时段折扣。高峰 = 1.0，空闲 = 0.5。
//
// 官方：deepseek-v4-pro 高峰 输入未命中 9.0 元/M、输出 27.0 元/M；
// 空闲价格是高峰的一半。
func deepseekPro(t *testing.T) Model {
	t.Helper()
	return Model{
		Vendor:   "deepseek",
		ModelID:  "deepseek-v4-pro",
		Currency: CNY,
		Rates: []Rate{
			{Component: InputMiss, Currency: CNY, Brackets: []Bracket{{0, 9.0}}},
			{Component: Output, Currency: CNY, Brackets: []Bracket{{0, 27.0}}},
		},
		Windows: []Window{
			// 北京时间周一至周五 9:00-12:00、14:00-18:00 为高峰。
			{Weekdays: []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}, FromMinute: 9 * 60, ToMinute: 12 * 60, Multiplier: 1.0},
			{Weekdays: []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}, FromMinute: 14 * 60, ToMinute: 18 * 60, Multiplier: 1.0},
			// 其余所有时间空闲：用「全天」窗口兜底，乘数 0.5。
			{Weekdays: []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday, time.Sunday}, FromMinute: 0, ToMinute: 24 * 60, Multiplier: 0.5},
		},
		CalendarLocation: "CN",
		AcceptedBy:       "test",
	}
}

func TestDeepSeekPeakAndIdleHours(t *testing.T) {
	model := deepseekPro(t)
	usage := Usage{Tokens: map[Component]int64{InputMiss: 1_000_000, Output: 1_000_000}, PromptTokens: 1_000_000}
	cal := fakeCalendar{}

	// 2026-11-20 是周五。10:00 高峰。
	peak := mustTime(t, "2006-01-02 15:04", "2026-11-20 10:00", beijing)
	charge, err := model.Cost(usage, peak, cal)
	if err != nil {
		t.Fatal(err)
	}
	if charge.Multiplier != 1.0 {
		t.Fatalf("10:00 应当是高峰，得到乘数 %v", charge.Multiplier)
	}
	if want := 9.0 + 27.0; charge.Amount != want {
		t.Fatalf("高峰价应为 %v 元，得到 %v", want, charge.Amount)
	}

	// 同一天 12:30 是午休，空闲。
	idle := mustTime(t, "2006-01-02 15:04", "2026-11-20 12:30", beijing)
	charge, err = model.Cost(usage, idle, cal)
	if err != nil {
		t.Fatal(err)
	}
	if charge.Multiplier != 0.5 {
		t.Fatalf("12:30 应当是空闲，得到乘数 %v", charge.Multiplier)
	}
	if want := (9.0 + 27.0) * 0.5; charge.Amount != want {
		t.Fatalf("空闲价应为 %v 元，得到 %v", want, charge.Amount)
	}
}

// 节假日全天空闲：2026-10-01 是周四，但国庆节，所以任何时刻都按空闲算。
func TestDeepSeekHolidayIsIdleAllDay(t *testing.T) {
	model := deepseekPro(t)
	usage := Usage{Tokens: map[Component]int64{Output: 1_000_000}, PromptTokens: 10}
	cal := fakeCalendar{"2026-10-01": true}

	at := mustTime(t, "2006-01-02 15:04", "2026-10-01 10:00", beijing)
	charge, err := model.Cost(usage, at, cal)
	if err != nil {
		t.Fatal(err)
	}
	if charge.Multiplier != 0.5 {
		t.Fatalf("法定节假日上午应当空闲，得到乘数 %v", charge.Multiplier)
	}
}

// 缺日历就必须拒绝，不能当成工作日算。
func TestDeepSeekWithoutCalendarRefuses(t *testing.T) {
	model := deepseekPro(t)
	usage := Usage{Tokens: map[Component]int64{Output: 1_000_000}, PromptTokens: 10}
	at := mustTime(t, "2006-01-02 15:04", "2026-11-20 10:00", beijing)

	if _, err := model.Cost(usage, at, nil); err == nil {
		t.Fatal("没有日历就按时段计价，等于在猜；应当拒绝")
	}
}

// Anthropic Haiku 5.5：按 prompt 长度阶梯，超 100K 整段按 5 倍价。
//
// 官方：输入 ≤100K $0.10/M，>100K $0.50/M；输出 ≤100K $0.50/M，>100K $2.50/M。
func TestAnthropicLengthBrackets(t *testing.T) {
	model := Model{
		Vendor:   "anthropic",
		ModelID:  "claude-haiku-5-5",
		Currency: USD,
		Rates: []Rate{
			{Component: InputMiss, Currency: USD, Brackets: []Bracket{{100_000, 0.10}, {0, 0.50}}},
			{Component: Output, Currency: USD, Brackets: []Bracket{{100_000, 0.50}, {0, 2.50}}},
		},
		AcceptedBy: "test",
	}
	at := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)

	// 小 prompt：全按低档。
	small := Usage{Tokens: map[Component]int64{InputMiss: 80_000, Output: 1_000_000}, PromptTokens: 80_000}
	charge, err := model.Cost(small, at, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := 0.08*0.10 + 1.0*0.50; charge.Amount != want {
		t.Fatalf("小 prompt 应为 $%v，得到 $%v", want, charge.Amount)
	}

	// 大 prompt：**所有分量**一起提档，包括输出。
	big := Usage{Tokens: map[Component]int64{InputMiss: 150_000, Output: 1_000_000}, PromptTokens: 150_000}
	charge, err = model.Cost(big, at, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := 0.15*0.50 + 1.0*2.50; charge.Amount != want {
		t.Fatalf("大 prompt 应为 $%v，得到 $%v", want, charge.Amount)
	}
}

// Gemini：价格带生效日期。同一份用量，跨过 2027-01-01 翻倍。
func TestGeminiPriceChangesByDate(t *testing.T) {
	old := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	promo := Model{
		Vendor: "google", ModelID: "gemini-3.8-flash", Currency: USD,
		Rates:      []Rate{{Component: Output, Currency: USD, Brackets: []Bracket{{0, 3.75}}}},
		Validity:   Validity{To: &end},
		AcceptedBy: "test",
	}
	regular := promo
	regular.Rates = []Rate{{Component: Output, Currency: USD, Brackets: []Bracket{{0, 7.50}}}}
	regular.Validity = Validity{From: &end}

	usage := Usage{Tokens: map[Component]int64{Output: 1_000_000}, PromptTokens: 10}

	charge, err := promo.Cost(usage, old, nil)
	if err != nil {
		t.Fatal(err)
	}
	if charge.Amount != 3.75 {
		t.Fatalf("2026 年内应为 $3.75，得到 $%v", charge.Amount)
	}

	// 用同一份用量在 2027 年算促销价：必须拒绝，不能悄悄沿用旧价。
	if _, err := promo.Cost(usage, time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), nil); err == nil {
		t.Fatal("促销期已过，应当拒绝用旧价格计算")
	}

	charge, err = regular.Cost(usage, time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), nil)
	if err != nil {
		t.Fatal(err)
	}
	if charge.Amount != 7.50 {
		t.Fatalf("2027 年起应为 $7.50，得到 $%v", charge.Amount)
	}
}

// 缓存分量单独计价：Kimi 的缓存写入按 TTL 分档。
func TestKimiCacheWriteByTTL(t *testing.T) {
	model := Model{
		Vendor: "moonshot", ModelID: "kimi-k3", Currency: CNY,
		Rates: []Rate{
			{Component: CacheWrite, Tier: "5min", Currency: CNY, Brackets: []Bracket{{0, 1.0}}},
			{Component: CacheWrite, Tier: "1h", Currency: CNY, Brackets: []Bracket{{0, 4.0}}},
			{Component: InputHit, Currency: CNY, Brackets: []Bracket{{0, 0.2}}},
		},
		AcceptedBy: "test",
	}
	at := time.Date(2026, 11, 20, 0, 0, 0, 0, beijing)

	short := Usage{
		Tokens: map[Component]int64{CacheWrite: 1_000_000, InputHit: 1_000_000},
		Tiers:  map[Component]Tier{CacheWrite: "5min"},
	}
	charge, err := model.Cost(short, at, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := 1.0 + 0.2; charge.Amount != want {
		t.Fatalf("5min TTL 应为 %v 元，得到 %v", want, charge.Amount)
	}

	long := Usage{
		Tokens: map[Component]int64{CacheWrite: 1_000_000},
		Tiers:  map[Component]Tier{CacheWrite: "1h"},
	}
	charge, err = model.Cost(long, at, nil)
	if err != nil {
		t.Fatal(err)
	}
	if charge.Amount != 4.0 {
		t.Fatalf("1h TTL 应为 4 元，得到 %v", charge.Amount)
	}
}

// 未验收的价格不能用于计算。
func TestUnacceptedPriceRefuses(t *testing.T) {
	model := Model{
		Vendor: "deepseek", ModelID: "x", Currency: CNY,
		Rates: []Rate{{Component: Output, Currency: CNY, Brackets: []Bracket{{0, 1.0}}}},
	}
	usage := Usage{Tokens: map[Component]int64{Output: 1}, PromptTokens: 10}
	if _, err := model.Cost(usage, time.Now(), nil); err != ErrNotAccepted {
		t.Fatalf("未验收应当返回 ErrNotAccepted，得到 %v", err)
	}
}

// 明细必须能回答「这个数怎么来的」。
func TestChargeCarriesReasoning(t *testing.T) {
	model := deepseekPro(t)
	usage := Usage{Tokens: map[Component]int64{InputMiss: 2_000_000, Output: 500_000}, PromptTokens: 2_000_000}
	at := mustTime(t, "2006-01-02 15:04", "2026-11-20 10:00", beijing)

	charge, err := model.Cost(usage, at, fakeCalendar{})
	if err != nil {
		t.Fatal(err)
	}
	if len(charge.Lines) != 2 {
		t.Fatalf("应当有两条明细，得到 %d", len(charge.Lines))
	}
	for _, line := range charge.Lines {
		want := float64(line.Tokens) / 1e6 * line.PerMillion * line.Multiplier
		if fmt.Sprintf("%.10f", line.Amount) != fmt.Sprintf("%.10f", want) {
			t.Fatalf("%s 的金额对不上：%v vs %v", line.Component, line.Amount, want)
		}
	}
}

package pricing

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func closeTo(got, want float64) bool {
	return math.Abs(got-want) < 1e-9
}

func TestLookupExact(t *testing.T) {
	price, ok := Lookup("openai", "gpt-4o")
	if !ok {
		t.Fatal("gpt-4o 应当有价格")
	}
	if price.TableVersion != TableVersion {
		t.Fatalf("版本 = %q，期望 %q", price.TableVersion, TableVersion)
	}
	if price.InputPerMillion != 2.50 || price.CacheReadPerMillion != 1.25 || price.OutputPerMillion != 10.00 {
		t.Fatalf("gpt-4o 价格 = %+v", price)
	}
}

func TestLookupDatedSnapshotUsesLongestPrefix(t *testing.T) {
	mini, ok := Lookup("openai", "gpt-4o-mini-2024-07-18")
	if !ok {
		t.Fatal("带日期的 gpt-4o-mini 应当有价格")
	}
	if mini.OutputPerMillion != 0.60 {
		t.Fatalf("应当匹配 gpt-4o-mini，而不是 gpt-4o：%+v", mini)
	}
	full, ok := Lookup("openai", "gpt-4o-2024-08-06")
	if !ok || full.OutputPerMillion != 10.00 {
		t.Fatalf("带日期的 gpt-4o 价格 = %+v, %v", full, ok)
	}
}

func TestLookupNormalizesCaseAndProviderPrefix(t *testing.T) {
	price, ok := Lookup("OpenAI", "OpenAI/GPT-4O")
	if !ok {
		t.Fatal("大小写与厂商前缀应当被忽略")
	}
	if price.InputPerMillion != 2.50 {
		t.Fatalf("价格 = %+v", price)
	}
	google, ok := Lookup("Google", "gemini-2.5-pro")
	if !ok || google.InputPerMillion != 1.25 {
		t.Fatalf("google 别名价格 = %+v, %v", google, ok)
	}
}

func TestLookupUnknownIsUnpriced(t *testing.T) {
	if price, ok := Lookup("openai", "does-not-exist"); ok || price != (Price{}) {
		t.Fatalf("未知模型必须无价：%+v, %v", price, ok)
	}
	if price, ok := Lookup("unknown", "gpt-4o"); !ok || price.OutputPerMillion != 10.00 {
		t.Fatalf("未知厂商仍按模型查价：%+v, %v", price, ok)
	}
}

func TestQuoteCacheMath(t *testing.T) {
	quote := QuoteFor("openai", "gpt-4o", Tokens{
		Input:      1_000_000,
		CacheRead:  1_000_000,
		CacheWrite: 1_000_000,
		Output:     1_000_000,
	})
	if !quote.Priced {
		t.Fatal("应当定价")
	}
	if !closeTo(quote.InputCost, 2.50) {
		t.Fatalf("输入费用 = %v", quote.InputCost)
	}
	if !closeTo(quote.CacheReadCost, 1.25) {
		t.Fatalf("缓存读费用 = %v", quote.CacheReadCost)
	}
	if !closeTo(quote.CacheWriteCost, 2.50) {
		t.Fatalf("缓存写费用 = %v", quote.CacheWriteCost)
	}
	if !closeTo(quote.OutputCost, 10.00) {
		t.Fatalf("输出费用 = %v", quote.OutputCost)
	}
	if !closeTo(quote.TotalUSD, 16.25) {
		t.Fatalf("总费用 = %v", quote.TotalUSD)
	}
	if quote.TableVersion != TableVersion || quote.Price.TableVersion != TableVersion {
		t.Fatalf("版本 = %q / %q", quote.TableVersion, quote.Price.TableVersion)
	}
}

func TestQuoteUnknownAndNegativeTokens(t *testing.T) {
	quote := QuoteFor("openai", "does-not-exist", Tokens{Input: 100, Output: 100})
	if quote.Priced || quote.TotalUSD != 0 || quote.InputCost != 0 || quote.OutputCost != 0 {
		t.Fatalf("未知模型必须无价：%+v", quote)
	}
	negative := QuoteFor("openai", "gpt-4o", Tokens{Input: -10, CacheRead: -10, CacheWrite: -10, Output: -10})
	if !negative.Priced || negative.TotalUSD != 0 {
		t.Fatalf("负数 token 应当归零：%+v", negative)
	}
}

func TestQuoteReasoningIsNotBilledTwice(t *testing.T) {
	base := QuoteFor("deepseek", "deepseek-reasoner", Tokens{Output: 1_000_000})
	withReasoning := QuoteFor("deepseek", "deepseek-reasoner", Tokens{Output: 1_000_000, Reasoning: 700_000})
	if base.TotalUSD != withReasoning.TotalUSD {
		t.Fatalf("Reasoning 是 Output 的子集，不能重复计费：%v vs %v", base.TotalUSD, withReasoning.TotalUSD)
	}
}

func TestThroughput(t *testing.T) {
	generation, total := Throughput(100, 10*time.Second, 2*time.Second)
	if !closeTo(generation, 12.5) || !closeTo(total, 10) {
		t.Fatalf("吞吐 = %v / %v", generation, total)
	}
	if generation, total := Throughput(100, 0, 0); generation != 0 || total != 0 {
		t.Fatalf("零耗时吞吐 = %v / %v", generation, total)
	}
	if generation, total := Throughput(100, 2*time.Second, 3*time.Second); generation != 0 || !closeTo(total, 50) {
		t.Fatalf("TTFT 超过总耗时：%v / %v", generation, total)
	}
	if generation, total := Throughput(0, time.Second, 0); generation != 0 || total != 0 {
		t.Fatalf("零输出吞吐 = %v / %v", generation, total)
	}
}

func TestQuoteJSONRoundTripUsesSnakeCase(t *testing.T) {
	quote := QuoteFor("openai", "gpt-4o", Tokens{Input: 1000, CacheRead: 200, CacheWrite: 100, Output: 300, Reasoning: 40})
	raw, err := json.Marshal(quote)
	if err != nil {
		t.Fatalf("序列化报价：%v", err)
	}
	for _, key := range []string{
		`"priced"`, `"table_version"`, `"price"`, `"input_cost"`, `"cache_read_cost"`,
		`"cache_write_cost"`, `"output_cost"`, `"total_usd"`, `"input_per_million"`,
		`"cache_read_per_million"`, `"cache_write_per_million"`, `"output_per_million"`,
	} {
		if !strings.Contains(string(raw), key) {
			t.Fatalf("报价 JSON 缺少小写键 %s：%s", key, raw)
		}
	}
	var decoded Quote
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("反序列化报价：%v", err)
	}
	if !reflect.DeepEqual(decoded, quote) {
		t.Fatalf("报价往返不一致：%+v != %+v", decoded, quote)
	}
}

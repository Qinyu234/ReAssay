package pricing

import (
	"strings"
	"time"
)

const TableVersion = "2025-11"

type Tokens struct {
	Input      int
	CacheRead  int
	CacheWrite int
	Output     int
	Reasoning  int
}

type Price struct {
	InputPerMillion      float64 `json:"input_per_million"`
	CacheReadPerMillion  float64 `json:"cache_read_per_million"`
	CacheWritePerMillion float64 `json:"cache_write_per_million"`
	OutputPerMillion     float64 `json:"output_per_million"`
	TableVersion         string  `json:"table_version"`
}

type Quote struct {
	Priced         bool    `json:"priced"`
	TableVersion   string  `json:"table_version"`
	Price          Price   `json:"price"`
	InputCost      float64 `json:"input_cost"`
	CacheReadCost  float64 `json:"cache_read_cost"`
	CacheWriteCost float64 `json:"cache_write_cost"`
	OutputCost     float64 `json:"output_cost"`
	TotalUSD       float64 `json:"total_usd"`
}

type entry struct {
	provider string
	model    string
	price    Price
}

var table = []entry{
	{"openai", "gpt-4o", Price{2.50, 1.25, 2.50, 10.00, TableVersion}},
	{"openai", "gpt-4o-mini", Price{0.15, 0.075, 0.15, 0.60, TableVersion}},
	{"openai", "gpt-4.1", Price{2.00, 0.50, 2.00, 8.00, TableVersion}},
	{"openai", "gpt-4.1-mini", Price{0.40, 0.10, 0.40, 1.60, TableVersion}},
	{"openai", "o1", Price{15.00, 7.50, 15.00, 60.00, TableVersion}},
	{"openai", "o3", Price{2.00, 0.50, 2.00, 8.00, TableVersion}},
	{"openai", "o4-mini", Price{1.10, 0.275, 1.10, 4.40, TableVersion}},
	{"anthropic", "claude-sonnet-4", Price{3.00, 0.30, 3.75, 15.00, TableVersion}},
	{"anthropic", "claude-opus-4", Price{15.00, 1.50, 18.75, 75.00, TableVersion}},
	{"anthropic", "claude-3-5-haiku", Price{0.80, 0.08, 1.00, 4.00, TableVersion}},
	{"gemini", "gemini-2.5-pro", Price{1.25, 0.31, 1.25, 10.00, TableVersion}},
	{"gemini", "gemini-2.5-flash", Price{0.30, 0.075, 0.30, 2.50, TableVersion}},
	{"deepseek", "deepseek-chat", Price{0.27, 0.07, 0.27, 1.10, TableVersion}},
	{"deepseek", "deepseek-reasoner", Price{0.55, 0.14, 0.55, 2.19, TableVersion}},
	{"qwen", "qwen-max", Price{1.60, 0.40, 1.60, 6.40, TableVersion}},
	{"qwen", "qwen-plus", Price{0.40, 0.10, 0.40, 1.20, TableVersion}},
	{"moonshot", "moonshot-v1-8k", Price{1.68, 1.68, 1.68, 1.68, TableVersion}},
	{"moonshot", "moonshot-v1-32k", Price{3.36, 3.36, 3.36, 3.36, TableVersion}},
	{"moonshot", "moonshot-v1-128k", Price{8.40, 8.40, 8.40, 8.40, TableVersion}},
}

func normalizeProvider(provider string) string {
	provider = strings.ToLower(strings.TrimSpace(provider))
	switch provider {
	case "google", "google-ai", "google-gemini", "vertex", "vertex-ai":
		return "gemini"
	case "kimi", "moonshotai", "moonshot-ai":
		return "moonshot"
	}
	return provider
}

func knownProvider(provider string) bool {
	switch provider {
	case "openai", "anthropic", "gemini", "deepseek", "qwen", "moonshot":
		return true
	}
	return false
}

func normalizeModel(model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	if index := strings.LastIndex(model, "/"); index >= 0 {
		model = model[index+1:]
	}
	return model
}

func Lookup(provider, model string) (Price, bool) {
	normalizedProvider := normalizeProvider(provider)
	if normalizedProvider != "" && !knownProvider(normalizedProvider) {
		normalizedProvider = ""
	}
	normalizedModel := normalizeModel(model)
	if normalizedModel == "" {
		return Price{}, false
	}

	best := -1
	bestLength := 0
	for _, candidate := range table {
		if normalizedProvider != "" && candidate.provider != normalizedProvider {
			continue
		}
		if normalizedModel == candidate.model {
			return candidate.price, true
		}
	}
	for index, candidate := range table {
		if normalizedProvider != "" && candidate.provider != normalizedProvider {
			continue
		}
		if strings.HasPrefix(normalizedModel, candidate.model) && len(candidate.model) > bestLength {
			best = index
			bestLength = len(candidate.model)
		}
	}
	if best >= 0 {
		return table[best].price, true
	}
	return Price{}, false
}

func QuoteFor(provider, model string, tokens Tokens) Quote {
	input := clamp(tokens.Input)
	cacheRead := clamp(tokens.CacheRead)
	cacheWrite := clamp(tokens.CacheWrite)
	output := clamp(tokens.Output)

	price, ok := Lookup(provider, model)
	quote := Quote{Priced: ok, TableVersion: TableVersion}
	if !ok {
		return quote
	}
	quote.Price = price
	quote.InputCost = cost(input, price.InputPerMillion)
	quote.CacheReadCost = cost(cacheRead, price.CacheReadPerMillion)
	quote.CacheWriteCost = cost(cacheWrite, price.CacheWritePerMillion)
	quote.OutputCost = cost(output, price.OutputPerMillion)
	quote.TotalUSD = quote.InputCost + quote.CacheReadCost + quote.CacheWriteCost + quote.OutputCost
	return quote
}

func cost(tokens int, perMillion float64) float64 {
	return float64(tokens) / 1_000_000 * perMillion
}

func clamp(value int) int {
	if value < 0 {
		return 0
	}
	return value
}

func Throughput(output int, elapsed, ttft time.Duration) (generationTPS, totalTPS float64) {
	if output <= 0 || elapsed <= 0 {
		return 0, 0
	}
	totalTPS = float64(output) / elapsed.Seconds()
	if ttft < 0 {
		ttft = 0
	}
	generation := elapsed - ttft
	if generation <= 0 {
		return 0, totalTPS
	}
	return float64(output) / generation.Seconds(), totalTPS
}

package llm

type openAIChatUsage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens     int `json:"cached_tokens"`
		CacheWriteTokens int `json:"cache_write_tokens"`
	} `json:"prompt_tokens_details"`
	PromptCacheHitTokens    int `json:"prompt_cache_hit_tokens"`
	PromptCacheMissTokens   int `json:"prompt_cache_miss_tokens"`
	CachedTokens            int `json:"cached_tokens"`
	CompletionTokensDetails struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"completion_tokens_details"`
}

func (u openAIChatUsage) cacheRead() int {
	for _, v := range []int{u.PromptTokensDetails.CachedTokens, u.PromptCacheHitTokens, u.CachedTokens} {
		if v != 0 {
			return v
		}
	}
	return 0
}

func (u openAIChatUsage) usage() Usage {
	read := u.cacheRead()
	write := u.PromptTokensDetails.CacheWriteTokens
	return Usage{
		Input: nonneg(u.PromptTokens - read - write), CacheRead: read, CacheWrite: write,
		Output: u.CompletionTokens, Reasoning: u.CompletionTokensDetails.ReasoningTokens,
	}
}

func nonneg(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

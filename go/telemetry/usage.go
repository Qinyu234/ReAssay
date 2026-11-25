package telemetry

import (
	"encoding/json"
	"strconv"
)

func langfuseUsageDetails(attrs map[string]string) string {
	values := make(map[string]int)
	input, hasInput := attributeInt(attrs["gen_ai.usage.input_tokens"])
	output, hasOutput := attributeInt(attrs["gen_ai.usage.output_tokens"])
	cacheRead, hasCacheRead := attributeInt(attrs["gen_ai.usage.cache_read.input_tokens"])
	cacheCreation, hasCacheCreation := attributeInt(attrs["gen_ai.usage.cache_creation.input_tokens"])
	if hasInput {
		values["input"] = input
	}
	if hasOutput {
		values["output"] = output
	}
	if total, ok := attributeInt(attrs["gen_ai.usage.total_tokens"]); ok {
		values["total"] = total
	} else if hasInput && hasOutput {
		values["total"] = input + output
	}
	if hasCacheRead {
		values["cache_read_input_tokens"] = cacheRead
	}
	if hasCacheCreation {
		values["cache_creation_input_tokens"] = cacheCreation
	}
	if len(values) == 0 {
		return ""
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return ""
	}
	return string(raw)
}

func attributeInt(text string) (int, bool) {
	if text == "" {
		return 0, false
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, false
	}
	return value, true
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

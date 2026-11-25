package store

import (
	"encoding/json"
	"fmt"
	"sort"
)

func collectValues(value any, out *[]string) {
	if collectScalar(value, out) {
		return
	}
	collectNested(value, out)
}

func collectScalar(value any, out *[]string) bool {
	if text, ok := value.(string); ok {
		*out = append(*out, text)
		return true
	}
	if number, ok := value.(json.Number); ok {
		*out = append(*out, number.String())
		return true
	}
	return collectBool(value, out)
}

func collectBool(value any, out *[]string) bool {
	flag, ok := value.(bool)
	if ok {
		*out = append(*out, fmt.Sprint(flag))
	}
	return ok
}

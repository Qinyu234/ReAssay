package store

import "sort"

func collectNested(value any, out *[]string) {
	if list, ok := value.([]any); ok {
		collectList(list, out)
		return
	}
	if object, ok := value.(map[string]any); ok {
		collectMap(object, out)
	}
}

func collectList(list []any, out *[]string) {
	for _, child := range list {
		collectValues(child, out)
	}
}

func collectMap(object map[string]any, out *[]string) {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		collectValues(object[key], out)
	}
}

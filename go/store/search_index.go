package store

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"

	"golang.org/x/text/cases"
)

func foldText(text string) string {
	return cases.Fold().String(text)
}

func searchText(raw []byte) string {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return ""
	}
	values := make([]string, 0)
	collectValues(value, &values)
	return foldText(strings.Join(values, " "))
}

package world

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ParseEffect(op Op) (Effect, error) {
	if strings.TrimSpace(op.Note) == "" {
		return Effect{}, fmt.Errorf("%s has no Note: it only records what happened outside the world; without it nothing holds", op.Kind)
	}
	var e Effect
	if err := json.Unmarshal([]byte(op.Note), &e); err != nil {
		return Effect{}, fmt.Errorf("%s Note is not valid JSON: %w", op.Kind, err)
	}
	if e.Tier != 1 && e.Tier != 2 {
		return Effect{}, fmt.Errorf("%s Note has tier = %d; only 1 or 2 is accepted", op.Kind, e.Tier)
	}
	if e.Resource == "" {
		return Effect{}, fmt.Errorf("%s Note has no resource", op.Kind)
	}
	return e, nil
}

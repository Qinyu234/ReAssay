package world

import (
	"encoding/json"
	"errors"
	"fmt"
)

func EffectPair(e Effect) (Pair, error) {
	switch e.Tier {
	case 1:
		if e.Compensation == "" {
			return Pair{}, errors.New("tier 1 must specify a compensation: claiming it can be compensated without saying how is useless")
		}
	case 2:
		if e.Compensation != "" {
			return Pair{}, fmt.Errorf("tier 2 is truly irreversible and must not specify a compensation: %q", e.Compensation)
		}
		if e.Why == "" {
			return Pair{}, errors.New("tier 2 must explain Why: if it cannot be compensated, say why")
		}
	default:
		return Pair{}, fmt.Errorf("tier = %d; only 1 (locally compensable) or 2 (truly irreversible) is accepted", e.Tier)
	}
	if e.Resource == "" {
		return Pair{}, errors.New("effect has no resource: at least the kind of resource the effect lands on must be known")
	}
	note, err := json.Marshal(e)
	if err != nil {
		return Pair{}, err
	}
	forward := Op{Kind: KindExtEffect, Note: string(note)}
	inverse := Op{Kind: KindExtEffectUndo, Note: string(note)}
	return Pair{Forward: forward, Inverse: inverse}, nil
}

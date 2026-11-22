package world

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Effect struct {
	Tier         int    `json:"tier"`
	Resource     string `json:"resource"`
	Identity     string `json:"identity"`
	Before       string `json:"before,omitempty"`
	After        string `json:"after,omitempty"`
	Compensation string `json:"compensation"`
	Why          string `json:"why,omitempty"`
}

type ErrIrreversible struct {
	Tier         int
	Resource     string
	Compensation string
}

func (e ErrIrreversible) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "撤销在这里停住：这一步的效果发生在世界之外（tier %d，%s），没有字节级逆元。\n", e.Tier, e.Resource)
	if e.Compensation != "" {
		b.WriteString("补偿动作（要你自己跑；我们不会替你执行）：\n  ")
		b.WriteString(e.Compensation)
		b.WriteString("\n")
	} else {
		b.WriteString("没有补偿动作：这一类效果真不可逆，只能记录它发生过。\n")
	}
	return b.String()
}

func irreversibleError(e Effect) error {
	resource := e.Resource
	if e.Identity != "" {
		resource += " " + e.Identity
	}
	return ErrIrreversible{Tier: e.Tier, Resource: resource, Compensation: e.Compensation}
}

func EffectPair(e Effect) (Pair, error) {
	switch e.Tier {
	case 1:
		if e.Compensation == "" {
			return Pair{}, errors.New("tier 1 必须写补偿动作：说得出「能补」却不说怎么补，等于没说")
		}
	case 2:
		if e.Compensation != "" {
			return Pair{}, fmt.Errorf("tier 2 是真不可逆，不该写补偿动作：%q", e.Compensation)
		}
		if e.Why == "" {
			return Pair{}, errors.New("tier 2 必须写 Why：补不了就要说清为什么补不了")
		}
	default:
		return Pair{}, fmt.Errorf("tier = %d，只认 1（本机可补偿）或 2（真不可逆）", e.Tier)
	}
	if e.Resource == "" {
		return Pair{}, errors.New("effect 没有 resource：至少要知道效果落在哪类资源上")
	}
	note, err := json.Marshal(e)
	if err != nil {
		return Pair{}, err
	}
	forward := Op{Kind: KindExtEffect, Note: string(note)}
	inverse := Op{Kind: KindExtEffectUndo, Note: string(note)}
	return Pair{Forward: forward, Inverse: inverse}, nil
}

func ParseEffect(op Op) (Effect, error) {
	if strings.TrimSpace(op.Note) == "" {
		return Effect{}, fmt.Errorf("%s 没有 Note：它只记世界之外发生过什么，没写就什么都不成立", op.Kind)
	}
	var e Effect
	if err := json.Unmarshal([]byte(op.Note), &e); err != nil {
		return Effect{}, fmt.Errorf("%s 的 Note 不是合法 JSON：%w", op.Kind, err)
	}
	if e.Tier != 1 && e.Tier != 2 {
		return Effect{}, fmt.Errorf("%s 的 Note 里 tier = %d，只认 1 或 2", op.Kind, e.Tier)
	}
	if e.Resource == "" {
		return Effect{}, fmt.Errorf("%s 的 Note 里没有 resource", op.Kind)
	}
	return e, nil
}

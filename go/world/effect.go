package world

// 世界之外的效果：git 的 .git/、docker 的 daemon、curl 打中的远端。
//
// 世界是字节，而这些东西不在字节里。快照 diff 只能记「工作区里哪些文件变了」，
// 仓库状态、镜像、远端收到了什么它一概看不见。所以要有一类记录把「发生了什么、
// 能不能补、怎么补」写进链——它不是逆元，是一条诚实的欠条。
//
// 两个 op 的分工：
//   - ext.effect 正元：Apply 是空操作。效果已经发生了，重放会做第二遍。
//   - ext.effect_undo 逆元：Apply 不执行补偿，只返回 ErrIrreversible，
//     把补偿命令的原话交给调用方。撤销到这里必须停住且报错，不能假装做完。

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Effect 是 Note 的内容。Tier 决定「能不能补」：
//
//	1 = 本机有状态资源（git 仓库、镜像、容器）：可补偿，补偿是动作不是字节
//	2 = 真不可逆（网络写、push）：只记录，不假装
type Effect struct {
	Tier     int    `json:"tier"`
	Resource string `json:"resource"` // "git" / "docker" / "net"
	Identity string `json:"identity"` // 资源标识：HEAD、镜像 id、请求行
	Before   string `json:"before,omitempty"`
	After    string `json:"after,omitempty"`
	// Compensation 是人可读的补偿动作；tier=2 时是空串。
	Compensation string `json:"compensation"`
	// Why 说明为什么补不了（tier=2），或补偿的注意事项（tier=1）。
	Why string `json:"why,omitempty"`
}

// ErrIrreversible 是「这一步在世界之外，没有字节可以还原」的拒绝。
//
// Resource 带上了资源标识（如 "git <HEAD>"、"net curl ..."），所以单看错误
// 文案就知道拒绝的是哪一次效果。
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

// irreversibleError 把一条效果记录翻成拒绝。Resource 里带上 identifier，
// 是为了让错误本身就能回答「拒绝的是哪一次」。
func irreversibleError(e Effect) error {
	resource := e.Resource
	if e.Identity != "" {
		resource += " " + e.Identity
	}
	return ErrIrreversible{Tier: e.Tier, Resource: resource, Compensation: e.Compensation}
}

// EffectPair 把一条效果描述做成正逆对。
//
// 两条 op 的 Path 都留空：ext.* 不碰世界的任何路径。Note 是同一份 JSON，
// 所以逆元不依赖「现在的世界还记不记得」。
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

// ParseEffect 读回 Note。链是外部输入，所以这里逐条验：没 Note、不是 JSON、
// tier 不认识，都拒绝——按一条读不懂的记录去撤销，比不撤更糟。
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

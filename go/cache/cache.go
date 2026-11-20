package cache

// 缓存座位分配。
//
// 模型：每个 provider/model 有 N 个座位（厂商上限）。一个座位放的是一段前缀。
// 每轮新的消息追加在末尾，要决定这段前缀放进哪个座位。
//
// 分配规则只有三条，按顺序：
//   1. 有座位能命中 → 写它（扩展前缀，原有缓存仍然有效，命中是白得的）。
//   2. 没命中、还有空位 → 开新座位。开座位不破坏任何东西，所以优先开。
//   3. 没命中、座位满了 → 淘汰一个。
//      优先淘汰**不在飞行中**的座位；其中优先最老的；一样老选编号最小的。
//
// 第 3 条里「不在飞行中」是保护：一个座位若被尚未返回的请求占着，
// 覆盖它等于让那次请求的缓存白写。发出记录/返回记录成对存在，
// 就是为了能算出哪些座位此刻在飞行中。
//
// 座位本身是否收费不在这里考虑（目前不建模）。

import (
	"fmt"
	"sort"
	"strings"
)

// Identity 是路由的作用域。座位**只属于一个 Identity**。
//
// 这不是优化开关，是正确性前提：不同 provider 的座位互不相干，
// 同 provider 下不同 model 的座位也互不相干。拿 A 的前缀匹配 B 的座位，
// 得到的命中数看起来正常，但服务端根本不会命中。
type Identity struct {
	Provider string
	Model    string
}

func (i Identity) String() string { return i.Provider + "/" + i.Model }

// Seat 是一个缓存座位。
type Seat struct {
	// Key 是座位标识，只用于观测与报告。它在座位的整个生命周期内不变，
	// 所以「飞行中的是哪个座位」用 Key 表达，而不是下标。
	Key string
	// Prefix 是这个座位里当前记住的内容，按消息边界切好的片段。
	Prefix []string
	// UsedAt 是最后一次被写入的轮次序号，用于判断新旧。
	UsedAt int64
}

// History 是**某一个** Identity 的历史观测。
type History struct {
	Identity  Identity
	SeatLimit int
	Seats     []Seat
	Round     int64
}

// ErrForeignHistory 表示拿了别的 provider/model 的座位表。
var ErrForeignHistory = fmt.Errorf("座位表属于别的 provider/model")

// BusySet 是在飞行中的座位 Key 集合。
type BusySet map[string]bool

// Placement 是一次分配的结果。
type Placement struct {
	// Seat 是要写入的座位下标。-1 表示新开一个。
	Seat int
	// Reuse 是新前缀能在该座位里命中的片段数（新开时为 0）。
	Reuse int
	// EvictedKey 是本次被淘汰的座位标识；没淘汰时为空。
	EvictedKey string
	// EvictedBusy 表示被淘汰的座位当时正在飞行中。
	//
	// 这是真实的代价：那次请求的缓存白写了。它不该被静默吞掉。
	EvictedBusy bool
	// Reason 是给人看的一句话。
	Reason string
}

// MatchLen 返回 a 是 b 的前缀时，a 有多长（按片段计）。
//
// 缓存只认**从头开始**一致的部分：中间断开，后面再一样也不算命中。
func MatchLen(a, b []string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

// Place 决定新的前缀放哪。busy 是此刻在飞行中的座位 Key。
func Place(h History, who Identity, prefix []string, busy BusySet) (Placement, error) {
	if h.Identity != who {
		return Placement{}, fmt.Errorf("%w：座位表是 %s，调用方是 %s", ErrForeignHistory, h.Identity, who)
	}

	// 1. 能命中的座位里挑命中最多的；命中一样多时选编号最小的。
	bestSeat, bestReuse := -1, 0
	for i, seat := range h.Seats {
		reuse := MatchLen(seat.Prefix, prefix)
		if reuse > bestReuse {
			bestSeat, bestReuse = i, reuse
		}
	}
	if bestSeat >= 0 {
		return Placement{
			Seat:   bestSeat,
			Reuse:  bestReuse,
			Reason: fmt.Sprintf("命中 %s 的前 %d 段", h.Seats[bestSeat].Key, bestReuse),
		}, nil
	}

	// 2. 没命中，还有空位：开新座位，不动任何已有缓存。
	if h.SeatLimit <= 0 || len(h.Seats) < h.SeatLimit {
		return Placement{
			Seat:   -1,
			Reason: fmt.Sprintf("没命中，开新座位（%d/%d）", len(h.Seats)+1, h.SeatLimit),
		}, nil
	}

	// 3. 座位满了，必须淘汰一个。
	victim := pickVictim(h.Seats, busy)
	seat := h.Seats[victim]
	return Placement{
		Seat:        -1,
		EvictedKey:  seat.Key,
		EvictedBusy: busy[seat.Key],
		Reason:      evictionReason(seat.Key, busy[seat.Key]),
	}, nil
}

// pickVictim 选一个要淘汰的座位。
//
// 排序：不在飞行中的优先 → 最老的优先 → 编号最小的优先。
// 编号比较用字符串序，因为 Key 是 s0/s1/…/s10，字典序在这里正好等价于创建顺序。
func pickVictim(seats []Seat, busy BusySet) int {
	order := make([]int, len(seats))
	for i := range seats {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		x, y := order[a], order[b]
		sx, sy := seats[x], seats[y]
		if busy[sx.Key] != busy[sy.Key] {
			return !busy[sx.Key]
		}
		if sx.UsedAt != sy.UsedAt {
			return sx.UsedAt < sy.UsedAt
		}
		return sx.Key < sy.Key
	})
	return order[0]
}

func evictionReason(key string, busy bool) string {
	if busy {
		return "座位已满且全部在飞行中，淘汰 " + key + "（代价：那次请求的缓存白写）"
	}
	return "座位已满，淘汰 " + key
}

// Apply 把一次分配落到座位表上，返回新表与写入的座位 Key。
func Apply(h History, who Identity, placement Placement, prefix []string, busy BusySet) (History, string, error) {
	if h.Identity != who {
		return h, "", fmt.Errorf("%w：座位表是 %s，调用方是 %s", ErrForeignHistory, h.Identity, who)
	}
	h.Round++
	next := Seat{Prefix: append([]string(nil), prefix...), UsedAt: h.Round}

	switch {
	case placement.Seat >= 0:
		if placement.Seat >= len(h.Seats) {
			return h, "", fmt.Errorf("座位下标 %d 越界（共 %d 个）", placement.Seat, len(h.Seats))
		}
		next.Key = h.Seats[placement.Seat].Key
		h.Seats[placement.Seat] = next
		return h, next.Key, nil

	case placement.EvictedKey != "":
		// 按 Key 找被淘汰的座位，而不是按下标：
		// 下标是重建时的局部状态，Key 才是记录里稳定的标识。
		idx := indexOf(h.Seats, placement.EvictedKey)
		if idx < 0 {
			return h, "", fmt.Errorf("要淘汰的座位 %s 不在表里", placement.EvictedKey)
		}
		next.Key = h.Seats[idx].Key
		h.Seats[idx] = next
		return h, next.Key, nil

	default:
		if h.SeatLimit > 0 && len(h.Seats) >= h.SeatLimit {
			return h, "", fmt.Errorf("座位已满（%d），但没有指定淘汰对象", h.SeatLimit)
		}
		next.Key = newSeatKey(h.Seats)
		h.Seats = append(h.Seats, next)
		return h, next.Key, nil
	}
}

func indexOf(seats []Seat, key string) int {
	for i := range seats {
		if seats[i].Key == key {
			return i
		}
	}
	return -1
}

// newSeatKey 给新座位编号。编号只增不减，便于人对照记录。
func newSeatKey(seats []Seat) string {
	used := map[string]bool{}
	for _, s := range seats {
		used[s.Key] = true
	}
	for i := 0; ; i++ {
		key := fmt.Sprintf("s%d", i)
		if !used[key] {
			return key
		}
	}
}

// Cacheable 判断一段前缀是否值得作为座位内容。
func Cacheable(prefix []string) bool {
	if len(prefix) == 0 {
		return false
	}
	for _, part := range prefix {
		if strings.TrimSpace(part) != "" {
			return true
		}
	}
	return false
}

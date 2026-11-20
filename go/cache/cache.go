package cache

// 缓存座位分配。
//
// 模型：每个 provider/model 有 N 个缓存"座位"（各家的叫法不同，本质是：
// 服务端能同时记住多少段前缀）。一个座位里放的是一段前缀的 token 序列。
//
// 每一轮，新的消息追加在对话末尾。要决定的是：新的这段前缀，
// 放进哪一个座位，或者新开一个。
//
// 关键：**新开座位也是候选**。有时候新开比复用更划算——
// 比如旧座位里的前缀和新前缀只有很短一段重叠，复用它等于把整个座位作废。
//
// 本文件不涉及钱：只按"能命中多少 token"排序。座位本身要不要付租金是另一个问题，
// 目前不考虑（DeepSeek 这类只看 token 命中，没有座位概念）。

import (
	"fmt"
	"strings"
)

// Identity 是路由的作用域。座位**只属于一个 Identity**。
//
// 这不是一个优化开关，是正确性前提：不同 provider 的座位互不相干，
// 同一个 provider 下不同 model 的缓存也互不相干。把 A 的前缀拿去匹配 B 的座位，
// 得到的命中数是假的——它既不会真的命中，还会让路由做出错误的选择。
type Identity struct {
	Provider string
	Model    string
}

func (i Identity) String() string { return i.Provider + "/" + i.Model }

// Seat 是一个缓存座位。
type Seat struct {
	// Key 是座位标识，由 provider 分配或我们自拟，只用于观测。
	Key string
	// Prefix 是这个座位里当前记住的内容。
	//
	// 用语言无关的表示：按消息边界切好的片段。
	// 座位的命中只取决于它的内容是不是新前缀的**前缀**。
	Prefix []string
	// UsedAt 是最后一次被使用的时间序号，用于淘汰。
	UsedAt int64
}

// History 是**某一个** Identity 的历史观测。
//
// 它带着身份，而且是唯一入口：拿不到 History 就做不了 Place，
// 拿错了 History（别人的）会在 Place 里被拒绝。
type History struct {
	// Identity 是这份座位表属于谁。
	Identity Identity
	// SeatLimit 是这个模型允许的座位数。
	SeatLimit int
	Seats     []Seat
	// Round 是当前的轮次序号，每轮加一。
	Round int64
}

// ErrForeignHistory 表示拿别的 provider/model 的历史来做路由。
var ErrForeignHistory = fmt.Errorf("座位表属于别的 provider/model")

// Placement 是一次分配的结果。
type Placement struct {
	// Seat 是要写入的座位下标。-1 表示新开一个。
	Seat int
	// Reuse 是新前缀能在该座位里命中的片段数（新开时为 0）。
	Reuse int
	// Discard 是写入该座位时会作废的旧片段数。
	Discard int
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

// Place 决定新的前缀放哪。**只能**用同一个 Identity 的历史。
//
// 身份不匹配时返回 ErrForeignHistory：跨 provider/model 复用座位是错的，
// 而且错得很安静——命中数看起来很正常，但服务端根本不会命中。
//
// 排序规则，逐级比较：
//  1. 命中长度最多的优先——命中的 token 是直接省下来的钱。
//  2. 同样命中长度下，作废更少的优先——座位的空位也是资源。
//  3. 还是并列，选最近用过的——保留热的，淘汰冷的。
//  4. 新开座位同样是候选：它的 Reuse=0、Discard=0。
//     如果没有座位能命中任何片段，新开就自动胜出（并列时 Discard 更小）。
//
// 座位已满时，新开意味着淘汰最久未使用的那个。
func Place(h History, who Identity, prefix []string) (Placement, error) {
	if h.Identity != who {
		return Placement{}, fmt.Errorf("%w：座位表是 %s，调用方是 %s",
			ErrForeignHistory, h.Identity, who)
	}

	best := Placement{Seat: -1, Reason: "新开座位：没有座位能命中任何片段"}
	haveBest := false

	for i, seat := range h.Seats {
		reuse := MatchLen(seat.Prefix, prefix)
		// 写入这个座位会覆盖掉它原有的内容，作废的片段数就是它当前的长度。
		discard := len(seat.Prefix)

		candidate := Placement{
			Seat:    i,
			Reuse:   reuse,
			Discard: discard,
			Reason:  "复用已有座位",
		}

		if !haveBest || better(candidate, best, h.Seats) {
			best = candidate
			haveBest = true
		}
	}

	// 新开座位作为候选一起比：它有 0 命中，但也不用作废任何东西。
	fresh := Placement{Seat: -1, Reuse: 0, Discard: 0, Reason: "新开座位：比复用更划算"}
	if !haveBest || better(fresh, best, h.Seats) {
		best = fresh
	}

	if best.Seat >= 0 && best.Reuse == 0 && best.Discard > 0 {
		// 复用却不能命中，还要作废旧内容：纯亏。
		best = Placement{Seat: -1, Reuse: 0, Discard: 0, Reason: "复用命中不了，不如新开"}
	}
	if best.Seat < 0 {
		if len(h.Seats) >= h.SeatLimit {
			oldest := oldestSeat(h.Seats)
			best.Reason = "座位已满，淘汰最久未使用的座位 " + h.Seats[oldest].Key
		} else {
			best.Reason = "新开座位"
		}
	}

	return best, nil
}

// better 判断 a 是否优于 b。
func better(a, b Placement, seats []Seat) bool {
	if a.Reuse != b.Reuse {
		return a.Reuse > b.Reuse
	}
	if a.Discard != b.Discard {
		return a.Discard < b.Discard
	}
	// 并列时保留更近用过的座位。
	if a.Seat < 0 || b.Seat < 0 {
		// 新开与复用并列：优先复用，避免无谓地消耗座位额度。
		return a.Seat >= 0 && b.Seat < 0
	}
	return seats[a.Seat].UsedAt > seats[b.Seat].UsedAt
}

func oldestSeat(seats []Seat) int {
	oldest := 0
	for i := range seats {
		if seats[i].UsedAt < seats[oldest].UsedAt {
			oldest = i
		}
	}
	return oldest
}

// Apply 把一次分配落到历史上，返回新的座位表。
//
// 同样校验身份：不能把 A 的分配结果写进 B 的座位表。
func Apply(h History, who Identity, placement Placement, prefix []string) (History, error) {
	if h.Identity != who {
		return h, fmt.Errorf("%w：座位表是 %s，调用方是 %s",
			ErrForeignHistory, h.Identity, who)
	}
	h.Round++
	next := Seat{Key: "", Prefix: append([]string(nil), prefix...), UsedAt: h.Round}

	switch {
	case placement.Seat >= 0:
		if placement.Seat >= len(h.Seats) {
			return h, fmt.Errorf("座位下标 %d 越界（共 %d 个）", placement.Seat, len(h.Seats))
		}
		next.Key = h.Seats[placement.Seat].Key
		h.Seats[placement.Seat] = next
	case h.SeatLimit > 0 && len(h.Seats) >= h.SeatLimit:
		oldest := oldestSeat(h.Seats)
		next.Key = h.Seats[oldest].Key
		h.Seats[oldest] = next
	default:
		next.Key = newSeatKey(h.Seats)
		h.Seats = append(h.Seats, next)
	}
	return h, nil
}

func newSeatKey(seats []Seat) string {
	used := map[string]bool{}
	for _, s := range seats {
		used[s.Key] = true
	}
	for i := 0; ; i++ {
		key := string(rune('a'+i%26)) + strings.Repeat("'", i/26)
		if !used[key] {
			return key
		}
	}
}

// Cacheable 判断一段前缀是否值得作为座位内容。
//
// 空片段、纯空白不算——它们不构成可命中的 token 序列，
// 占着座位却命中不了任何东西。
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

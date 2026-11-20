package cache

// 记录层：座位表**只能**从记录重建，不能从别的地方来。
//
// 一次模型调用产生两条记录：
//   sent      发出前。记下我赌了哪个座位、以为能命中多少。
//   returned  返回后。记下实际拿到多少 token（input / hit / output）。
//
// 两条成对，缺一条就是「还没回来」。这个缺陷不是噪音：
// 它本身就是并发正在发生的证据，也是「哪些座位在飞行中」的唯一来源。
//
// 返回记录里的 hit **不做校验，也不回馈路由**。
// 理由：实际命中率取决于服务端实现细节，把它当成事实去修正座位表，
// 等于让一个我们观察不到的量去影响决策——那会累积错觉。
// 它只用于给人看：命中多少、输入多少、输出多少，够了。
//
// 座位上限只来自厂商。batch 并发不会提高它，所以并发会在上限内互抢。
// 这个代价无法通过路由消除：它体现为「淘汰了仍在飞行中的座位」（EvictedBusy）。

import (
	"fmt"
	"time"
)

// Kind 是记录的种类。
type Kind string

const (
	// Sent 是发出前的记录。
	Sent Kind = "sent"
	// Returned 是返回后的记录。
	Returned Kind = "returned"
)

// Attempt 是「发出前」记下的那次赌注。
type Attempt struct {
	// ID 在全链唯一；返回记录靠它配对。
	ID string
	// Identity 是这次调用的 provider/model。
	Identity Identity
	// At 是发出时刻。
	At time.Time
	// Prefix 是这一轮的前缀片段。重建座位表要用它。
	Prefix []string
	// Placement 是当时做出的决定。重建时必须复现出同一个决定。
	Placement Placement
	// WroteKey 是这次实际写入的座位 Key。
	//
	// 为什么不只记 Placement.Seat：新开座位时它恒为 -1，
	// 而「新开了 s3」和「淘汰了 s0 再写 s0」是两件不同的事。
	// 只记 -1 的话，座位上限变了、淘汰顺序变了，都看不出来。
	WroteKey string
}

// Outcome 是「返回后」记下的结果。
//
// 字段只用于观测。路由**不读**这里，见文件头。
type Outcome struct {
	// AttemptID 指向对应的发出记录。
	AttemptID string
	// At 是返回时刻。
	At time.Time
	// Input / Hit / Output 是厂商回报的 token 数。Hit = 0 表示没回报或没命中。
	Input  int64
	Hit    int64
	Output int64
	// Err 非空表示这次调用失败（超时、4xx/5xx 等）。
	Err string
}

// Record 是链上一条。Kind 决定哪个字段有效。
type Record struct {
	Kind    Kind
	Attempt *Attempt
	Outcome *Outcome
}

// Journal 是只追加的记录序列。
//
// 顺序即时间顺序：记录层负责给出确定的顺序，这里不再排序。
type Journal []Record

// AppendAttempt 追加一条发出记录。
//
// 同一 ID 不能出现两次：重复的尝试 ID 会让配对变得不确定。
func (j Journal) AppendAttempt(a Attempt) (Journal, error) {
	if a.ID == "" {
		return j, fmt.Errorf("发出记录必须有 ID")
	}
	if a.WroteKey == "" {
		return j, fmt.Errorf("发出记录必须知道写进了哪个座位")
	}
	for _, r := range j {
		if r.Attempt != nil && r.Attempt.ID == a.ID {
			return j, fmt.Errorf("发出记录 %s 重复", a.ID)
		}
	}
	copied := a
	copied.Prefix = append([]string(nil), a.Prefix...)
	return append(j, Record{Kind: Sent, Attempt: &copied}), nil
}

// AppendOutcome 追加一条返回记录。
func (j Journal) AppendOutcome(o Outcome) (Journal, error) {
	if o.AttemptID == "" {
		return j, fmt.Errorf("返回记录必须指向一次发出")
	}
	found := false
	for _, r := range j {
		if r.Attempt != nil && r.Attempt.ID == o.AttemptID {
			found = true
		}
		if r.Outcome != nil && r.Outcome.AttemptID == o.AttemptID {
			return j, fmt.Errorf("发出记录 %s 已经有返回记录了", o.AttemptID)
		}
	}
	if !found {
		return j, fmt.Errorf("没有对应的发出记录 %s", o.AttemptID)
	}
	return append(j, Record{Kind: Returned, Outcome: &o}), nil
}

// Divergence 是「重建出来的决定」与「当时记下的决定」不一致。
//
// 它不一定是 bug：厂商上限变了、算法改了、或者记录被改过，都会造成它。
// 但任何一种都需要人看见——沉默的不一致比错误更坏。
type Divergence struct {
	AttemptID string
	Field     string
	Recorded  string
	Replayed  string
}

func (d Divergence) String() string {
	return fmt.Sprintf("%s 的 %s：记录 %s，重建 %s", d.AttemptID, d.Field, d.Recorded, d.Replayed)
}

// Replay 从记录重建座位表，并核对每一步的决定。
//
// seatLimit 由厂商决定，是**输入**而不是从记录推出来的：
// 记录里只有「当时做了什么」，没有「当时允许做多少」。
func Replay(j Journal, who Identity, seatLimit int) (History, []Divergence, error) {
	h := History{Identity: who, SeatLimit: seatLimit}
	var divergences []Divergence

	// 在飞行中的座位，按记录顺序增量维护——
	// 「此刻谁在飞」是当时的局部状态，不能用整条链的总账去算。
	busy := BusySet{}
	inFlight := map[string]string{} // attemptID → 座位 Key

	for _, rec := range j {
		switch {
		case rec.Outcome != nil:
			o := rec.Outcome
			if key, ok := inFlight[o.AttemptID]; ok {
				delete(inFlight, o.AttemptID)
				if !stillInFlight(inFlight, key) {
					delete(busy, key)
				}
			}

		case rec.Attempt != nil:
			a := rec.Attempt
			if a.Identity != who {
				continue
			}

			recomputed, err := Place(h, who, a.Prefix, busy)
			if err != nil {
				return h, divergences, fmt.Errorf("重建 %s 时无法决定座位：%w", a.ID, err)
			}
			divergences = append(divergences, compare(a, recomputed)...)

			// 用**记录里的**决定推进，而不是重算的决定。
			//
			// 这样重建结果忠实于当时的真实行为；如果改用重算的决定，
			// 一旦算法有变，整条历史都会被悄悄改写。
			next, wroteKey, applyErr := Apply(h, who, a.Placement, a.Prefix, busy)
			if applyErr != nil {
				// 记录里的决定在当前上限下已经落不下去（例如厂商把座位数调小了）。
				// 这是一次「配置变了」的不一致，不是记录坏了——必须区分开。
				// 为了不让整条历史不可用，改用重算的决定继续，但要把这件事报出来。
				divergences = append(divergences, Divergence{
					AttemptID: a.ID,
					Field:     "inapplicable",
					Recorded:  fmt.Sprintf("seat=%d evict=%q", a.Placement.Seat, a.Placement.EvictedKey),
					Replayed:  fmt.Sprintf("%s（%v）", recomputed.Reason, applyErr),
				})
				next, wroteKey, applyErr = Apply(h, who, recomputed, a.Prefix, busy)
				if applyErr != nil {
					return h, divergences, fmt.Errorf("重建 %s 时无法落盘：%w", a.ID, applyErr)
				}
			}
			h = next

			if wroteKey != a.WroteKey {
				divergences = append(divergences, Divergence{
					AttemptID: a.ID,
					Field:     "wrote",
					Recorded:  a.WroteKey,
					Replayed:  wroteKey,
				})
			}

			// 这条记录让该座位进入飞行状态。
			inFlight[a.ID] = a.WroteKey
			busy[a.WroteKey] = true
		}
	}
	return h, divergences, nil
}

func stillInFlight(inFlight map[string]string, key string) bool {
	for _, k := range inFlight {
		if k == key {
			return true
		}
	}
	return false
}

func compare(recorded *Attempt, recomputed Placement) []Divergence {
	var out []Divergence
	if recorded.Placement.Seat != recomputed.Seat {
		out = append(out, Divergence{
			AttemptID: recorded.ID,
			Field:     "seat",
			Recorded:  fmt.Sprint(recorded.Placement.Seat),
			Replayed:  fmt.Sprint(recomputed.Seat),
		})
	}
	if recorded.Placement.Reuse != recomputed.Reuse {
		out = append(out, Divergence{
			AttemptID: recorded.ID,
			Field:     "reuse",
			Recorded:  fmt.Sprint(recorded.Placement.Reuse),
			Replayed:  fmt.Sprint(recomputed.Reuse),
		})
	}
	if recorded.Placement.EvictedKey != recomputed.EvictedKey {
		out = append(out, Divergence{
			AttemptID: recorded.ID,
			Field:     "evicted",
			Recorded:  recorded.Placement.EvictedKey,
			Replayed:  recomputed.EvictedKey,
		})
	}
	return out
}

// BusySeats 返回此刻在飞行中的座位 Key 集合。
//
// 只用于「现在要发一个新请求」这一时刻：它看的是链尾的未配对记录。
func BusySeats(j Journal, who Identity) BusySet {
	busy := BusySet{}
	open := map[string]string{}
	for _, rec := range j {
		switch {
		case rec.Outcome != nil:
			if key, ok := open[rec.Outcome.AttemptID]; ok {
				delete(open, rec.Outcome.AttemptID)
				if !stillInFlight(open, key) {
					delete(busy, key)
				}
			}
		case rec.Attempt != nil && rec.Attempt.Identity == who:
			open[rec.Attempt.ID] = rec.Attempt.WroteKey
			busy[rec.Attempt.WroteKey] = true
		}
	}
	return busy
}

// Outstanding 返回还没有返回记录的尝试，按发出顺序。
func Outstanding(j Journal, who Identity) []Attempt {
	answered := map[string]bool{}
	for _, r := range j {
		if r.Outcome != nil {
			answered[r.Outcome.AttemptID] = true
		}
	}
	var out []Attempt
	for _, r := range j {
		if r.Attempt == nil || r.Attempt.Identity != who {
			continue
		}
		if !answered[r.Attempt.ID] {
			out = append(out, *r.Attempt)
		}
	}
	return out
}

// Report 是给人看的汇总。它不参与任何决策。
type Report struct {
	Identity  Identity
	SeatLimit int
	Seats     int

	Sent        int
	Returned    int
	Outstanding int
	// MaxOutstanding 是历史上同时未返回的最大值。
	//
	// 它和 SeatLimit 的关系才是重点：
	//   MaxOutstanding <= SeatLimit  并发没有超过座位数
	//   MaxOutstanding >  SeatLimit  并发超过了座位数，必然有座位被抢
	MaxOutstanding int
	// EvictedBusy 是被覆盖时仍处于飞行中的座位次数。
	// 这是 batch 的真实代价：那几次的缓存白写了。
	EvictedBusy int

	Input  int64
	Hit    int64
	Output int64
	// HitRate 是 hit / input。input 为 0 时记 0。
	HitRate float64

	Divergences []Divergence
}

// Summarize 从记录算出报告。
func Summarize(j Journal, who Identity, seatLimit int) (Report, error) {
	h, divergences, err := Replay(j, who, seatLimit)
	if err != nil {
		return Report{}, err
	}

	rep := Report{
		Identity:    who,
		SeatLimit:   seatLimit,
		Seats:       len(h.Seats),
		Divergences: divergences,
	}

	// 按记录顺序走一遍，维护在飞行的数量与集合。
	open := map[string]string{} // attemptID → 座位 Key
	inFlightSeats := map[string]int{}
	for _, r := range j {
		switch {
		case r.Outcome != nil:
			if !belongsTo(r.Outcome.AttemptID, j, who) {
				continue
			}
			rep.Returned++
			rep.Input += r.Outcome.Input
			rep.Hit += r.Outcome.Hit
			rep.Output += r.Outcome.Output
			if key, ok := open[r.Outcome.AttemptID]; ok {
				delete(open, r.Outcome.AttemptID)
				inFlightSeats[key]--
			}

		case r.Attempt != nil && r.Attempt.Identity == who:
			a := r.Attempt
			rep.Sent++
			// 这次写入的座位若还有别的请求在飞，就是抢了一个在用的座位。
			if inFlightSeats[a.WroteKey] > 0 && a.Placement.EvictedKey != "" {
				rep.EvictedBusy++
			}
			open[a.ID] = a.WroteKey
			inFlightSeats[a.WroteKey]++
			if len(open) > rep.MaxOutstanding {
				rep.MaxOutstanding = len(open)
			}
		}
	}
	rep.Outstanding = len(open)
	if rep.Input > 0 {
		rep.HitRate = float64(rep.Hit) / float64(rep.Input)
	}
	return rep, nil
}

func belongsTo(attemptID string, j Journal, who Identity) bool {
	for _, r := range j {
		if r.Attempt != nil && r.Attempt.ID == attemptID {
			return r.Attempt.Identity == who
		}
	}
	return false
}

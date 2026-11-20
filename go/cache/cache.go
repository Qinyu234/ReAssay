package cache

// 这个包**不调度缓存**。
//
// 前缀缓存是厂商自动做的：服务端按前缀哈希把请求路由到某台推理机，
// 那台机器上恰好有这段 KV 就命中，没有就重新算。全程没有我们的决策点——
// 「现在哪些前缀是热的」查不到，「保留哪个、淘汰哪个」也没有接口。
//
// 于是座位表那套东西被删掉了。它不是错，是没有因果作用：同一批请求
// 无论按什么顺序发，总冷启动次数一样；所谓「淘汰」也删不掉服务端的任何东西，
// 只是我们自己不再发那个前缀而已。留着它只会让一个观察不到的量持续影响决策。
// 证据与厂商差异见 core/WIRE-SPEC.md Q17。
//
// 剩下的只有两件事，都不是调度：
//
//   1. 照实记录（发出前一条、返回后一条，成对）。
//   2. 量出**唯一由我们造成**的那个损失：把上一轮已经发过的前缀改掉了。
//      命中率高低多半是厂商的事；前缀被改写不是。这个数一旦上涨，
//      说明是我们在自己踩自己。

import (
	"fmt"
	"time"
)

// Identity 是记录与统计的作用域。
//
// 三者缺一不可：换 provider、换 model、换推理档位，服务端缓存的对象都变了。
// 尤其 Effort——它改变 messages 层的实际内容，于是前缀不再互通。
type Identity struct {
	Provider string
	Model    string
	// Effort 是推理档位。空表示这一档不适用。
	Effort string
}

func (i Identity) String() string {
	s := i.Provider + "/" + i.Model
	if i.Effort != "" {
		s += "@" + i.Effort
	}
	return s
}

// CommonPrefix 返回 a 与 b 从头开始一致的片段数。
//
// 它是命中的**上界**，不是命中数：厂商按 token 块取整
// （OpenAI 128、DeepSeek 以 unit 为单位、Anthropic/Qwen 块 ≥1024），
// 真实命中只会比它少。所以它只能用来判断「我们有没有改前缀」，
// 不能拿来算钱。
func CommonPrefix(a, b []string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

// Kind 是记录的种类。
type Kind string

const (
	// Sent 是发出前的记录。
	Sent Kind = "sent"
	// Returned 是返回后的记录。
	Returned Kind = "returned"
)

// Attempt 是「发出前」的那条记录。
//
// 它必须**先落盘再发**：这条记录存在，才证明了这次请求真的发出去过；
// 请求失败时它是唯一能说明「我们发过什么」的东西。
type Attempt struct {
	// ID 在全链唯一；返回记录靠它配对。
	ID string
	// Identity 是这次调用的 provider/model/effort。
	Identity Identity
	// At 是发出时刻。
	At time.Time
	// Prefix 是这次发出去的前缀片段。
	//
	// 存原文而不是哈希：要能回放「上一轮到底改了什么」。
	// 代价是它需要被当成数据对待（体积、敏感内容），
	// 这个取舍在别处处理，不在这里偷偷丢信息。
	Prefix []string
}

// Outcome 是「返回后」的那条记录。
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

// Journal 是只追加的记录序列。顺序即时间顺序。
type Journal []Record

// AppendAttempt 追加一条发出记录。同一 ID 不能出现两次。
func (j Journal) AppendAttempt(a Attempt) (Journal, error) {
	if a.ID == "" {
		return j, fmt.Errorf("发出记录必须有 ID")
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

// AppendOutcome 追加一条返回记录：必须指向一次发出，且只能配一次。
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

// Break 是一次「把上一轮发过的前缀改掉了」。
//
// 它记账的对象是**上一轮**：上一轮发出去的 Kept 之后的那些片段，
// 这一轮没有了，服务端里对应的那一段也就不可能命中。
type Break struct {
	AttemptID string
	At        time.Time
	// Kept 是这一轮还留住的片段数。
	Kept int
	// Was 是上一轮发了多少片段。
	Was int
}

func (b Break) String() string {
	return fmt.Sprintf("%s：上一轮发了 %d 段，这一轮只留下 %d 段", b.AttemptID, b.Was, b.Kept)
}

// Report 是给人看的汇总。它不参与任何决策（也没有决策可参与）。
type Report struct {
	Identity Identity

	Sent        int
	Returned    int
	Outstanding int
	// MaxOutstanding 是历史上同时未返回的最大值。
	//
	// 它有意义：同一前缀的并发超过服务端单机的处理能力时，
	// 多出来的请求会被分到别的机器上各自冷启动。这个数涨了，
	// 命中率会掉——但掉多少由厂商决定，我们只能看见它涨了。
	MaxOutstanding int

	// Appends 是「这一轮只在末尾追加」的次数：前缀没被改动。
	Appends int
	// PrefixBreaks 是「这一轮改掉了上一轮已经发过的内容」的次数。
	//
	// 这是本包里**唯一由我们造成**的损失。命中率是结果，这个是原因里
	// 我们唯一能动手的那一半。
	PrefixBreaks int
	// Breaks 是每次的明细，按发生顺序。
	Breaks []Break

	Input  int64
	Hit    int64
	Output int64
	// HitRate 是 hit / input。input 为 0 时记 0。
	HitRate float64
}

// Summarize 从记录算出报告。产出的每条数字都来自记录，没有估算。
func Summarize(j Journal, who Identity) Report {
	rep := Report{Identity: who}

	var last []string
	hasPrev := false

	open := map[string]bool{}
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
			delete(open, r.Outcome.AttemptID)

		case r.Attempt != nil && r.Attempt.Identity == who:
			a := r.Attempt
			rep.Sent++

			if hasPrev {
				if kept := CommonPrefix(last, a.Prefix); kept < len(last) {
					rep.PrefixBreaks++
					rep.Breaks = append(rep.Breaks, Break{
						AttemptID: a.ID,
						At:        a.At,
						Kept:      kept,
						Was:       len(last),
					})
				} else {
					rep.Appends++
				}
			}
			last, hasPrev = a.Prefix, true

			open[a.ID] = true
			if len(open) > rep.MaxOutstanding {
				rep.MaxOutstanding = len(open)
			}
		}
	}
	rep.Outstanding = len(open)
	if rep.Input > 0 {
		rep.HitRate = float64(rep.Hit) / float64(rep.Input)
	}
	return rep
}

func belongsTo(attemptID string, j Journal, who Identity) bool {
	for _, r := range j {
		if r.Attempt != nil && r.Attempt.ID == attemptID {
			return r.Attempt.Identity == who
		}
	}
	return false
}

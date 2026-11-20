package cache

import (
	"testing"
	"time"
)

var (
	t0       = time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)
	deepseek = Identity{Provider: "deepseek", Model: "deepseek-flash"}
)

func msg(parts ...string) []string { return parts }

// send 记一次成功的调用。
func send(t *testing.T, j Journal, id string, prefix []string) Journal {
	t.Helper()
	var err error
	j, err = j.AppendAttempt(Attempt{ID: id, Identity: deepseek, At: t0, Prefix: prefix})
	if err != nil {
		t.Fatal(err)
	}
	j, err = j.AppendOutcome(Outcome{AttemptID: id, At: t0, Input: 100, Hit: 80, Output: 10})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// —— 记录 ——

// 返回记录必须指向一次发出。
func TestOutcomeNeedsAttempt(t *testing.T) {
	var j Journal
	if _, err := j.AppendOutcome(Outcome{AttemptID: "nope"}); err == nil {
		t.Fatal("没有发出记录却接受了返回记录")
	}
}

// 同一次调用不能返回两次。
func TestOutcomePairsOnlyOnce(t *testing.T) {
	var j Journal
	j, err := j.AppendAttempt(Attempt{ID: "a1", Identity: deepseek, At: t0, Prefix: msg("甲")})
	if err != nil {
		t.Fatal(err)
	}
	j, err = j.AppendOutcome(Outcome{AttemptID: "a1", At: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.AppendOutcome(Outcome{AttemptID: "a1", At: t0}); err == nil {
		t.Fatal("同一次调用被配对两次")
	}
}

// 重复的发出 ID 会让配对变得不确定。
func TestDuplicateAttemptIDIsRefused(t *testing.T) {
	var j Journal
	j, err := j.AppendAttempt(Attempt{ID: "a1", Identity: deepseek, At: t0, Prefix: msg("甲")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.AppendAttempt(Attempt{ID: "a1", Identity: deepseek, At: t0, Prefix: msg("乙")}); err == nil {
		t.Fatal("重复的发出 ID 被接受了")
	}
}

// 没有 ID 的发出记录无法配对。
func TestAttemptNeedsID(t *testing.T) {
	var j Journal
	if _, err := j.AppendAttempt(Attempt{Identity: deepseek}); err == nil {
		t.Fatal("没有 ID 的发出记录被接受了")
	}
}

// 发出记录必须复制前缀，不能和调用方共享底层数组。
func TestAttemptCopiesPrefix(t *testing.T) {
	prefix := msg("甲", "乙")
	var j Journal
	j, err := j.AppendAttempt(Attempt{ID: "a1", Identity: deepseek, Prefix: prefix})
	if err != nil {
		t.Fatal(err)
	}
	prefix[0] = "改了"
	if j[0].Attempt.Prefix[0] != "甲" {
		t.Fatal("记录里的前缀被外部改动了")
	}
}

// —— 前缀比对 ——

// 前缀只认从头开始一致的部分。
func TestCommonPrefixStopsAtFirstDifference(t *testing.T) {
	if got := CommonPrefix(msg("a", "b", "c"), msg("a", "b", "d")); got != 2 {
		t.Fatalf("应当一致 2 段，得到 %d", got)
	}
	if got := CommonPrefix(msg("a"), msg("a", "b")); got != 1 {
		t.Fatalf("短的一边是全序，应当 1 段，得到 %d", got)
	}
	if got := CommonPrefix(nil, msg("a")); got != 0 {
		t.Fatalf("空前缀应当 0 段，得到 %d", got)
	}
}

// —— 唯一由我们造成的损失 ——

// 第一轮没有「上一轮」，不算改动。
func TestFirstAttemptIsNotABreak(t *testing.T) {
	var j Journal
	j = send(t, j, "a1", msg("系统", "第一问"))

	rep := Summarize(j, deepseek)
	if rep.PrefixBreaks != 0 || rep.Appends != 0 {
		t.Fatalf("第一轮不该被算作改动或追加，得到 %+v", rep)
	}
}

// 只在末尾追加：前缀没被改动。
func TestAppendIsNotABreak(t *testing.T) {
	var j Journal
	j = send(t, j, "a1", msg("系统", "第一问"))
	j = send(t, j, "a2", msg("系统", "第一问", "答一", "第二问"))

	rep := Summarize(j, deepseek)
	if rep.PrefixBreaks != 0 {
		t.Fatalf("追加不该算改动，得到 %+v", rep.Breaks)
	}
	if rep.Appends != 1 {
		t.Fatalf("应当有 1 次追加，得到 %d", rep.Appends)
	}
}

// 改掉早前的一轮：那就是自己踩自己，必须被数出来。
func TestRewritingEarlierMessageIsABreak(t *testing.T) {
	var j Journal
	j = send(t, j, "a1", msg("系统", "第一问", "答一", "第二问"))
	j = send(t, j, "a2", msg("系统", "第一问", "答一改过了", "第二问"))

	rep := Summarize(j, deepseek)
	if rep.PrefixBreaks != 1 {
		t.Fatalf("应当记 1 次改动，得到 %d", rep.PrefixBreaks)
	}
	b := rep.Breaks[0]
	if b.AttemptID != "a2" || b.Kept != 2 || b.Was != 4 {
		t.Fatalf("明细不对：%+v", b)
	}
	if b.String() == "" {
		t.Fatal("改动必须能说清发生在哪")
	}
}

// 删掉中间一段也算改动，即使后面内容没变。
func TestRemovingMiddleBlockIsABreak(t *testing.T) {
	var j Journal
	j = send(t, j, "a1", msg("系统", "甲", "乙", "丙"))
	j = send(t, j, "a2", msg("系统", "甲", "丙"))

	if rep := Summarize(j, deepseek); rep.PrefixBreaks != 1 {
		t.Fatalf("删掉中间一段应当算改动，得到 %+v", rep)
	}
}

// 每轮都改 = 每轮都记账；改动次数不会因为重复发送被隐藏。
func TestEveryRoundIsCounted(t *testing.T) {
	var j Journal
	j = send(t, j, "a1", msg("第一版", "问题"))
	j = send(t, j, "a2", msg("第二版", "问题"))
	j = send(t, j, "a3", msg("第三版", "问题"))

	if rep := Summarize(j, deepseek); rep.PrefixBreaks != 2 {
		t.Fatalf("应当记 2 次改动，得到 %d", rep.PrefixBreaks)
	}
}

// 完全相同地再发一次不算改动。
func TestIdenticalResendIsNotABreak(t *testing.T) {
	var j Journal
	j = send(t, j, "a1", msg("系统", "问题"))
	j = send(t, j, "a2", msg("系统", "问题"))

	if rep := Summarize(j, deepseek); rep.PrefixBreaks != 0 || rep.Appends != 1 {
		t.Fatalf("原样重发应当算追加，得到 %+v", rep)
	}
}

// 改动只在同一个 Identity 内比较：别人的前缀与自己无关。
func TestBreakScopeIsPerIdentity(t *testing.T) {
	other := Identity{Provider: "moonshot", Model: "kimi-k3"}

	var j Journal
	var err error
	j, err = j.AppendAttempt(Attempt{ID: "o1", Identity: other, At: t0, Prefix: msg("完全不同的东西")})
	if err != nil {
		t.Fatal(err)
	}
	j = send(t, j, "a1", msg("系统", "问题"))

	if rep := Summarize(j, deepseek); rep.PrefixBreaks != 0 {
		t.Fatalf("别的 Identity 的前缀不该触发改动，得到 %+v", rep)
	}
	if rep := Summarize(j, other); rep.PrefixBreaks != 0 {
		t.Fatalf("自己第一条不该算改动，得到 %+v", rep)
	}
}

// —— 汇总 ——

// 命中、输入、输出照实累加；命中率只用于看。
func TestReportSumsUsage(t *testing.T) {
	var j Journal
	j = send(t, j, "a1", msg("一"))
	j = send(t, j, "a2", msg("一", "二"))

	rep := Summarize(j, deepseek)
	if rep.Sent != 2 || rep.Returned != 2 {
		t.Fatalf("次数不对：%+v", rep)
	}
	if rep.Input != 200 || rep.Hit != 160 || rep.Output != 20 {
		t.Fatalf("用量不对：%+v", rep)
	}
	if rep.HitRate != 0.8 {
		t.Fatalf("命中率应当 0.8，得到 %v", rep.HitRate)
	}
}

// 没有返回记录的尝试仍然在飞：这是并发正在发生的证据。
func TestOutstandingAndMaxConcurrency(t *testing.T) {
	var j Journal
	var err error
	for _, id := range []string{"a1", "a2", "a3"} {
		j, err = j.AppendAttempt(Attempt{ID: id, Identity: deepseek, At: t0, Prefix: msg("同一段")})
		if err != nil {
			t.Fatal(err)
		}
	}

	rep := Summarize(j, deepseek)
	if rep.Outstanding != 3 || rep.MaxOutstanding != 3 {
		t.Fatalf("并发数不对：%+v", rep)
	}
	if got := len(Outstanding(j, deepseek)); got != 3 {
		t.Fatalf("应当有 3 条没回来，得到 %d", got)
	}

	j, err = j.AppendOutcome(Outcome{AttemptID: "a2", At: t0})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(Outstanding(j, deepseek)); got != 2 {
		t.Fatalf("返回一条后应当剩 2 条，得到 %d", got)
	}
}

// 失败也要留痕：错误是记录的一部分。
func TestFailureIsRecorded(t *testing.T) {
	var j Journal
	j, err := j.AppendAttempt(Attempt{ID: "a1", Identity: deepseek, At: t0, Prefix: msg("甲")})
	if err != nil {
		t.Fatal(err)
	}
	j, err = j.AppendOutcome(Outcome{AttemptID: "a1", At: t0, Err: "timeout"})
	if err != nil {
		t.Fatal(err)
	}

	rep := Summarize(j, deepseek)
	if rep.Returned != 1 {
		t.Fatalf("失败的调用也应当计入返回，得到 %+v", rep)
	}
	if rep.Input != 0 || rep.HitRate != 0 {
		t.Fatalf("失败不该凭空产生用量，得到 %+v", rep)
	}
}

// —— 作用域 ——

// 换档位是另一个作用域：前缀不再互通，也不该互相比较。
func TestEffortIsPartOfIdentity(t *testing.T) {
	high := Identity{Provider: "deepseek", Model: "deepseek-flash", Effort: "high"}
	if got, want := high.String(), "deepseek/deepseek-flash@high"; got != want {
		t.Fatalf("String() = %q，想要 %q", got, want)
	}

	var j Journal
	var err error
	j, err = j.AppendAttempt(Attempt{ID: "a1", Identity: high, At: t0, Prefix: msg("系统", "问题")})
	if err != nil {
		t.Fatal(err)
	}
	j = send(t, j, "a2", msg("系统", "问题改过"))

	if rep := Summarize(j, deepseek); rep.PrefixBreaks != 0 {
		t.Fatalf("high 档的前缀不该和默认档比较，得到 %+v", rep)
	}
	if rep := Summarize(j, high); rep.Sent != 1 {
		t.Fatalf("high 档应当只算自己那一条，得到 %+v", rep)
	}
}

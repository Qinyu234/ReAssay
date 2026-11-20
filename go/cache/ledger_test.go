package cache

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)

// send 走一遍「决定 → 写发出记录」。
func send(t *testing.T, j Journal, h History, id string, prefix []string, at time.Time) (Journal, History) {
	t.Helper()
	p, err := Place(h, h.Identity, prefix)
	if err != nil {
		t.Fatalf("分配失败：%v", err)
	}
	next, wrote, err := applyAndLocate(h, h.Identity, p, prefix)
	if err != nil {
		t.Fatalf("落盘失败：%v", err)
	}
	// Wrote 必须在落盘之后才知道：它取决于当时座位表还有没有空位。
	j, err = j.AppendAttempt(Attempt{
		ID: id, Identity: h.Identity, At: at, Prefix: prefix, Placement: p, Wrote: wrote,
	})
	if err != nil {
		t.Fatalf("追加发出记录失败：%v", err)
	}
	return j, next
}

func baseHistory() History {
	return History{Identity: deepseek, SeatLimit: 4}
}

// 正常的两次调用：记录能重建出同样的座位表。
func TestReplayRebuildsSeats(t *testing.T) {
	var j Journal
	h := baseHistory()

	j, h = send(t, j, h, "a1", msg("系统", "第一问"), t0)
	j, h = send(t, j, h, "a2", msg("系统", "第一问", "我答", "第二问"), t0.Add(time.Minute))

	rebuilt, divs, err := Replay(j, deepseek, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(divs) != 0 {
		t.Fatalf("正常的记录不该有分歧：%v", divs)
	}
	if len(rebuilt.Seats) != len(h.Seats) {
		t.Fatalf("座位数不一致：%d vs %d", len(rebuilt.Seats), len(h.Seats))
	}
	for i := range rebuilt.Seats {
		if len(rebuilt.Seats[i].Prefix) != len(h.Seats[i].Prefix) {
			t.Fatalf("座位 %d 内容长度不一致", i)
		}
	}
}

// 记录被人改过（座位写错了）：重建能发现，并且不中断。
func TestReplayDetectsTampering(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("系统", "第一问"), t0)

	// 手工把「写到哪个座位」改成 5。原记录是 0（第一轮新开座位）。
	j[0].Attempt.Wrote = 5

	_, divs, err := Replay(j, deepseek, 4)
	if err != nil {
		t.Fatalf("分歧不该中断重建：%v", err)
	}
	if len(divs) == 0 {
		t.Fatal("记录被改过却没有报出分歧")
	}
	if divs[0].Field != "wrote" {
		t.Fatalf("应当报 wrote 分歧，得到 %v", divs[0])
	}
}

// 重建用的是**记录里的**决定，不是重算的——记录优先。
func TestReplayFollowsRecordedPlacement(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("系统"), t0)
	j, h = send(t, j, h, "a2", msg("别的开头的", "内容"), t0.Add(time.Minute))

	// 第二个记录本来是新开座位（-1）。把它改成复用座位 0。
	j[1].Attempt.Placement.Seat = 0

	rebuilt, divs, err := Replay(j, deepseek, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(divs) == 0 {
		t.Fatal("应当报出分歧")
	}
	// 按记录走：座位 0 被覆盖成第二个前缀。
	if len(rebuilt.Seats) != 1 {
		t.Fatalf("按记录应当只有 1 个座位，得到 %d", len(rebuilt.Seats))
	}
	if rebuilt.Seats[0].Prefix[0] != "别的开头的" {
		t.Fatalf("座位 0 应当被覆盖，得到 %v", rebuilt.Seats[0].Prefix)
	}
}

// 只算了发出、还没返回的：能数出来。
func TestOutstanding(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("一"), t0)
	j, h = send(t, j, h, "a2", msg("二"), t0)
	j, _ = j.AppendOutcome(Outcome{AttemptID: "a1", At: t0, Input: 100, Hit: 80, Output: 10})

	open := Outstanding(j, deepseek)
	if len(open) != 1 || open[0].ID != "a2" {
		t.Fatalf("应当只剩 a2 未返回，得到 %+v", open)
	}
}

// 配对规则：不能重复回报，也不能对不存在的发出回报。
func TestOutcomePairing(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, _ = send(t, j, h, "a1", msg("一"), t0)

	j, err := j.AppendOutcome(Outcome{AttemptID: "a1", At: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.AppendOutcome(Outcome{AttemptID: "a1", At: t0}); err == nil {
		t.Fatal("重复回报应当被拒")
	}
	if _, err := j.AppendOutcome(Outcome{AttemptID: "不存在", At: t0}); err == nil {
		t.Fatal("对不存在的发出回报应当被拒")
	}
}

// 发出记录 ID 不能重复。
func TestDuplicateAttemptRejected(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, _ = send(t, j, h, "a1", msg("一"), t0)
	if _, err := j.AppendAttempt(Attempt{ID: "a1", Identity: deepseek, Prefix: msg("二")}); err == nil {
		t.Fatal("重复的发出 ID 应当被拒")
	}
}

// batch 并发：上限固定，所以并发超过上限时座位互抢。
// 这个代价不能靠算法消除，只能在报告里可见。
func TestConcurrencyBeyondLimitIsVisible(t *testing.T) {
	var j Journal
	h := History{Identity: deepseek, SeatLimit: 2}

	j, h = send(t, j, h, "b1", msg("批 1 的前缀"), t0)
	j, h = send(t, j, h, "b2", msg("批 2 的前缀"), t0)
	j, h = send(t, j, h, "b3", msg("批 3 的前缀"), t0)

	rep, err := Summarize(j, deepseek, 2)
	if err != nil {
		t.Fatal(err)
	}
	if rep.MaxOutstanding != 3 {
		t.Fatalf("并发峰值应当是 3，得到 %d", rep.MaxOutstanding)
	}
	if rep.MaxOutstanding <= rep.SeatLimit {
		t.Fatal("这个用例就是要让并发超过座位上限")
	}
	if rep.Seats != 2 {
		t.Fatalf("座位数不该超过上限 2，得到 %d", rep.Seats)
	}
}

// 报告里的 token 只做汇总，不参与决策。
func TestReportTotals(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("系统", "问"), t0)
	j, h = send(t, j, h, "a2", msg("系统", "问", "答", "再问"), t0.Add(time.Minute))

	j, _ = j.AppendOutcome(Outcome{AttemptID: "a1", At: t0, Input: 1000, Hit: 800, Output: 100})
	j, _ = j.AppendOutcome(Outcome{AttemptID: "a2", At: t0.Add(2 * time.Minute), Input: 1500, Hit: 1200, Output: 200})

	rep, err := Summarize(j, deepseek, 4)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Sent != 2 || rep.Returned != 2 || rep.Outstanding != 0 {
		t.Fatalf("计数不对：%+v", rep)
	}
	if rep.Input != 2500 || rep.Hit != 2000 || rep.Output != 300 {
		t.Fatalf("token 汇总不对：%+v", rep)
	}
	if rep.HitRate < 0.79 || rep.HitRate > 0.81 {
		t.Fatalf("命中率应当约为 0.8，得到 %v", rep.HitRate)
	}
}

// 座位上限是厂商给的输入，不从记录推。
// 改上限会让重建出的座位表变，这件事会以分歧的形式出现——必须看得见。
func TestLimitChangeShowsUpAsDivergence(t *testing.T) {
	var j Journal
	h := History{Identity: deepseek, SeatLimit: 4}
	j, h = send(t, j, h, "a1", msg("一"), t0)
	j, h = send(t, j, h, "a2", msg("二"), t0)
	j, h = send(t, j, h, "a3", msg("三"), t0)
	j, h = send(t, j, h, "a4", msg("四"), t0)
	j, h = send(t, j, h, "a5", msg("五"), t0)

	// 原本上限 4，第 5 次是淘汰。现在把上限降到 2 再重建。
	_, divs, err := Replay(j, deepseek, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(divs) == 0 {
		t.Fatal("上限变了，重建出的座位选择会变，应当报分歧")
	}
}

// 别的 provider 的记录不干扰本作用域的重建。
func TestReplayIgnoresOtherIdentities(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("系统"), t0)

	other := Identity{Provider: "moonshot", Model: "kimi-k3"}
	oh := History{Identity: other, SeatLimit: 4}
	j, _ = send(t, j, oh, "k1", msg("别的系统"), t0)

	rebuilt, divs, err := Replay(j, deepseek, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(divs) != 0 {
		t.Fatalf("别人的记录不该造成分歧：%v", divs)
	}
	if len(rebuilt.Seats) != 1 {
		t.Fatalf("只该有本作用域的 1 个座位，得到 %d", len(rebuilt.Seats))
	}
}

// 报告只统计本作用域。
func TestReportScopedToIdentity(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("系统"), t0)
	j, _ = j.AppendOutcome(Outcome{AttemptID: "a1", At: t0, Input: 100, Hit: 50, Output: 10})

	other := Identity{Provider: "moonshot", Model: "kimi-k3"}
	oh := History{Identity: other, SeatLimit: 4}
	j, _ = send(t, j, oh, "k1", msg("别的"), t0)
	j, _ = j.AppendOutcome(Outcome{AttemptID: "k1", At: t0, Input: 999, Hit: 999, Output: 999})

	rep, err := Summarize(j, deepseek, 4)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Input != 100 {
		t.Fatalf("不该把别家的 token 算进来，得到 %d", rep.Input)
	}
	if rep.Sent != 1 || rep.Returned != 1 {
		t.Fatalf("不该把别家的记录算进来：%+v", rep)
	}
}

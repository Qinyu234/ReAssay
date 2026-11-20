package cache

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)

// msg 把参数当作消息片段。
func msg(parts ...string) []string { return parts }

// deepseek 是所有用例的作用域。
var deepseek = Identity{Provider: "deepseek", Model: "deepseek-flash"}

// send 走一遍「决定 → 落盘 → 写发出记录」。
func send(t *testing.T, j Journal, h History, id string, prefix []string, at time.Time) (Journal, History) {
	t.Helper()
	busy := BusySeats(j, h.Identity)
	p, err := Place(h, h.Identity, prefix, busy)
	if err != nil {
		t.Fatalf("分配失败：%v", err)
	}
	next, wroteKey, err := Apply(h, h.Identity, p, prefix, busy)
	if err != nil {
		t.Fatalf("落盘失败：%v", err)
	}
	j, err = j.AppendAttempt(Attempt{
		ID: id, Identity: h.Identity, At: at, Prefix: prefix, Placement: p, WroteKey: wroteKey,
	})
	if err != nil {
		t.Fatalf("追加发出记录失败：%v", err)
	}
	return j, next
}

func baseHistory() History {
	return History{Identity: deepseek, SeatLimit: 4}
}

// —— 记录重建 ——

// 正常两次调用：记录能重建出同样的座位表，且没有分歧。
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
		if rebuilt.Seats[i].Key != h.Seats[i].Key {
			t.Fatalf("座位 %d 的 Key 不一致", i)
		}
	}
}

// 记录被改过（写错座位 Key）：重建能发现，且不中断。
func TestReplayDetectsTampering(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("系统"), t0)

	j[0].Attempt.WroteKey = "s9"

	_, divs, err := Replay(j, deepseek, 4)
	if err != nil {
		t.Fatalf("分歧不该中断重建：%v", err)
	}
	if len(divs) == 0 {
		t.Fatal("记录被改过却没有报分歧")
	}
	if divs[0].Field != "wrote" {
		t.Fatalf("应当报 wrote 分歧，得到 %v", divs[0])
	}
}

// 重建按记录里的决定走，不按重算的决定——记录优先。
func TestReplayFollowsRecordedPlacement(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("系统"), t0)
	j, h = send(t, j, h, "a2", msg("别的开头", "内容"), t0.Add(time.Minute))

	// 第二条本意是新开 s1。改成复用座位 0。
	j[1].Attempt.Placement.Seat = 0

	rebuilt, divs, err := Replay(j, deepseek, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(divs) == 0 {
		t.Fatal("应当报出分歧")
	}
	if len(rebuilt.Seats) != 1 {
		t.Fatalf("按记录应当只有 1 个座位，得到 %d", len(rebuilt.Seats))
	}
	if rebuilt.Seats[0].Prefix[0] != "别的开头" {
		t.Fatalf("座位 0 应当被覆盖，得到 %v", rebuilt.Seats[0].Prefix)
	}
}

// 座位上限是厂商给的输入；改上限会让重建结果变，这件事必须可见。
func TestLimitChangeShowsUpAsDivergence(t *testing.T) {
	var j Journal
	h := History{Identity: deepseek, SeatLimit: 4}
	j, h = send(t, j, h, "a1", msg("一"), t0)
	j, h = send(t, j, h, "a2", msg("二"), t0)
	j, h = send(t, j, h, "a3", msg("三"), t0)
	j, h = send(t, j, h, "a4", msg("四"), t0)
	j, h = send(t, j, h, "a5", msg("五"), t0)

	_, divs, err := Replay(j, deepseek, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(divs) == 0 {
		t.Fatal("上限变了，重建出的选择会变，应当报分歧")
	}
}

// 别的 provider 的记录不干扰本作用域。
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

// —— 飞行中的座位 ——

// 只发了还没回的：算得出哪些座位在飞行中。
func TestBusySeatsFromOutstanding(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("一"), t0)
	j, h = send(t, j, h, "a2", msg("二"), t0)

	busy := BusySeats(j, deepseek)
	if !busy["s0"] || !busy["s1"] {
		t.Fatalf("两个座位都在飞行中，得到 %v", busy)
	}

	j, _ = j.AppendOutcome(Outcome{AttemptID: "a1", At: t0})
	busy = BusySeats(j, deepseek)
	if busy["s0"] {
		t.Fatalf("a1 已返回，s0 不该还在飞行中：%v", busy)
	}
	if !busy["s1"] {
		t.Fatalf("a2 还没回，s1 应当还在飞行中：%v", busy)
	}
}

// 同一个座位被两批共用，一批回来不代表座位空闲。
func TestBusySeatStaysBusyWhileAnyAttemptOpen(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 4}
	var j Journal

	p, err := Place(h, deepseek, msg("共同前缀"), nil)
	if err != nil {
		t.Fatal(err)
	}
	h, wrote, err := Apply(h, deepseek, p, msg("共同前缀"), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = h

	j, err = j.AppendAttempt(Attempt{ID: "x1", Identity: deepseek, At: t0, Prefix: msg("共同前缀"), Placement: p, WroteKey: wrote})
	if err != nil {
		t.Fatal(err)
	}
	j, err = j.AppendAttempt(Attempt{ID: "x2", Identity: deepseek, At: t0, Prefix: msg("共同前缀"), Placement: p, WroteKey: wrote})
	if err != nil {
		t.Fatal(err)
	}

	j, _ = j.AppendOutcome(Outcome{AttemptID: "x1", At: t0})
	if !BusySeats(j, deepseek)[wrote] {
		t.Fatal("x2 还没回，这个座位仍然在飞行中")
	}
	j, _ = j.AppendOutcome(Outcome{AttemptID: "x2", At: t0})
	if BusySeats(j, deepseek)[wrote] {
		t.Fatal("两条都回来了，座位应当空闲")
	}
}

// 座位满了、全部空闲：淘汰最老的，不算抢。
func TestEvictionOfIdleSeatIsNotACost(t *testing.T) {
	var j Journal
	h := History{Identity: deepseek, SeatLimit: 2}
	j, h = send(t, j, h, "a1", msg("甲"), t0)
	j, h = send(t, j, h, "a2", msg("乙"), t0)
	j, _ = j.AppendOutcome(Outcome{AttemptID: "a1", At: t0})
	j, _ = j.AppendOutcome(Outcome{AttemptID: "a2", At: t0})

	j, h = send(t, j, h, "a3", msg("丙"), t0.Add(time.Minute))

	rep, err := Summarize(j, deepseek, 2)
	if err != nil {
		t.Fatal(err)
	}
	if rep.EvictedBusy != 0 {
		t.Fatalf("淘汰空闲座位不是代价，得到 %d", rep.EvictedBusy)
	}
	if rep.Seats != 2 {
		t.Fatalf("座位数不该超过上限，得到 %d", rep.Seats)
	}
}

// 座位满了、全在飞行中：只能抢，且代价必须出现在报告里。
func TestEvictionOfBusySeatIsCounted(t *testing.T) {
	var j Journal
	h := History{Identity: deepseek, SeatLimit: 2}
	j, h = send(t, j, h, "b1", msg("批 1"), t0)
	j, h = send(t, j, h, "b2", msg("批 2"), t0)

	// 两条都还没回，座位满了，第三条必须抢。
	j, h = send(t, j, h, "b3", msg("批 3"), t0)

	rep, err := Summarize(j, deepseek, 2)
	if err != nil {
		t.Fatal(err)
	}
	if rep.MaxOutstanding != 3 {
		t.Fatalf("并发峰值应当是 3，得到 %d", rep.MaxOutstanding)
	}
	if rep.EvictedBusy != 1 {
		t.Fatalf("应当有 1 次抢占在飞行中的座位，得到 %d", rep.EvictedBusy)
	}
}

// —— 报告 ——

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

// —— 记录自身的约束 ——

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

func TestDuplicateAttemptRejected(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, _ = send(t, j, h, "a1", msg("一"), t0)
	if _, err := j.AppendAttempt(Attempt{ID: "a1", Identity: deepseek, Prefix: msg("二"), WroteKey: "s0"}); err == nil {
		t.Fatal("重复的发出 ID 应当被拒")
	}
}

func TestAttemptRequiresWroteKey(t *testing.T) {
	var j Journal
	if _, err := j.AppendAttempt(Attempt{ID: "a1", Identity: deepseek, Prefix: msg("一")}); err == nil {
		t.Fatal("不知道写进哪个座位的发出记录应当被拒")
	}
}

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

package cache

import "testing"

// placeDirect 直接按分配结果落盘，不走记录（用于只测分配规则的用例）。
func placeDirect(t *testing.T, h History, prefix []string) History {
	t.Helper()
	p, err := Place(h, h.Identity, prefix, nil)
	if err != nil {
		t.Fatalf("分配失败：%v", err)
	}
	next, _, err := Apply(h, h.Identity, p, prefix, nil)
	if err != nil {
		t.Fatalf("落盘失败：%v", err)
	}
	return next
}

// —— 分配规则 ——

// 空历史：开第一个座位。
func TestFirstPlacementOpensSeat(t *testing.T) {
	h := baseHistory()
	p, err := Place(h, deepseek, msg("系统", "你好"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != -1 || p.EvictedKey != "" {
		t.Fatalf("应当新开座位，得到 %+v", p)
	}

	next, wrote, err := Apply(h, deepseek, p, msg("系统", "你好"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if wrote != "s0" {
		t.Fatalf("第一个座位应当编号 s0，得到 %q", wrote)
	}
	if len(next.Seats) != 1 {
		t.Fatalf("应当有 1 个座位，得到 %d", len(next.Seats))
	}
}

// 追加一轮：命中已有座位，写它。
func TestAppendReusesMatchingSeat(t *testing.T) {
	var j Journal
	h := baseHistory()
	j, h = send(t, j, h, "a1", msg("系统提示", "第一问"), t0)

	p, err := Place(h, deepseek, msg("系统提示", "第一问", "我答", "第二问"), BusySeats(j, deepseek))
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != 0 || p.Reuse != 2 {
		t.Fatalf("应当命中座位 0 的前 2 段，得到 %+v", p)
	}
}

// 中间断开：只命中到断开处。
func TestMatchStopsAtFirstDivergence(t *testing.T) {
	h := placeDirect(t, baseHistory(), msg("系统提示", "第一问"))

	p, err := Place(h, deepseek, msg("系统提示", "别的", "第一问"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Reuse != 1 {
		t.Fatalf("应当只命中 1 段，得到 %d", p.Reuse)
	}
}

// 命中最多的座位优先。
func TestPicksLongestMatch(t *testing.T) {
	h := baseHistory()
	h = placeDirect(t, h, msg("A", "A2", "A3"))
	h = placeDirect(t, h, msg("B", "B2"))

	p, err := Place(h, deepseek, msg("A", "A2", "A3", "新"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != 0 || p.Reuse != 3 {
		t.Fatalf("应当命中座位 0 的 3 段，得到 %+v", p)
	}
}

// 没命中但有空位：开新座位，绝不覆盖已有缓存。
func TestNoMatchOpensNewSeatWhenRoom(t *testing.T) {
	h := placeDirect(t, baseHistory(), msg("完全不同的开头"))

	p, err := Place(h, deepseek, msg("新对话"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != -1 || p.EvictedKey != "" {
		t.Fatalf("有空位时不该淘汰，应当开新座位，得到 %+v", p)
	}
	if len(h.Seats) != 1 {
		t.Fatal("分配不该改动座位表")
	}
}

// 座位满了、没命中：淘汰最老的。
func TestEvictsOldestWhenFull(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 2}
	h = placeDirect(t, h, msg("甲"))
	h = placeDirect(t, h, msg("乙"))

	p, err := Place(h, deepseek, msg("丙"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.EvictedKey != "s0" {
		t.Fatalf("应当淘汰最老的 s0，得到 %+v", p)
	}
}

// 一样老时淘汰编号最小的。
func TestEvictsLowestKeyOnTie(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 2}
	h.Seats = []Seat{
		{Key: "s1", Prefix: msg("甲"), UsedAt: 7},
		{Key: "s2", Prefix: msg("乙"), UsedAt: 7},
	}

	p, err := Place(h, deepseek, msg("丙"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.EvictedKey != "s1" {
		t.Fatalf("一样老应当淘汰编号最小的 s1，得到 %+v", p)
	}
}

// 飞行中的座位不该被淘汰：优先淘汰空闲的，即使它更新。
func TestBusySeatIsProtected(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 2}
	h = placeDirect(t, h, msg("甲")) // s0，最老
	h = placeDirect(t, h, msg("乙")) // s1，较新

	busy := BusySet{"s0": true}

	p, err := Place(h, deepseek, msg("丙"), busy)
	if err != nil {
		t.Fatal(err)
	}
	if p.EvictedKey != "s1" {
		t.Fatalf("应当淘汰空闲的 s1，得到 %+v", p)
	}
	if p.EvictedBusy {
		t.Fatal("s1 不在飞行中，不该标记为 busy")
	}
}

// 全部在飞行中：只能淘汰，但必须把代价说出来。
func TestAllBusyEvictionIsFlagged(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 2}
	h = placeDirect(t, h, msg("甲"))
	h = placeDirect(t, h, msg("乙"))

	busy := BusySet{"s0": true, "s1": true}
	p, err := Place(h, deepseek, msg("丙"), busy)
	if err != nil {
		t.Fatal(err)
	}
	if !p.EvictedBusy {
		t.Fatalf("全部在飞行中时淘汰应当标记代价，得到 %+v", p)
	}
	if p.EvictedKey != "s0" {
		t.Fatalf("仍然应当淘汰最老的 s0，得到 %+v", p)
	}
}

// —— 作用域 ——

// 跨 provider/model 复用座位是错的，必须拒绝。
func TestForeignHistoryIsRefused(t *testing.T) {
	h := placeDirect(t, baseHistory(), msg("系统提示"))

	other := Identity{Provider: "moonshot", Model: "kimi-k3"}
	if _, err := Place(h, other, msg("系统提示", "新"), nil); err == nil {
		t.Fatal("换 provider 应当被拒绝")
	}
	if _, _, err := Apply(h, other, Placement{Seat: 0}, msg("x"), nil); err == nil {
		t.Fatal("换 provider 不能写进座位表")
	}
}

// 同 provider 下换 model 也是另一个作用域。
func TestModelSwitchIsAlsoForeign(t *testing.T) {
	h := placeDirect(t, baseHistory(), msg("系统提示"))

	sibling := Identity{Provider: "deepseek", Model: "deepseek-v4-pro"}
	if _, err := Place(h, sibling, msg("系统提示", "新"), nil); err == nil {
		t.Fatal("同 provider 换 model 也应当被拒绝")
	}
}

// 空前缀不构成座位内容。
func TestCacheableRejectsBlank(t *testing.T) {
	if Cacheable(nil) || Cacheable(msg("", "   ", "\n")) {
		t.Fatal("空/空白不该缓存")
	}
	if !Cacheable(msg("有内容")) {
		t.Fatal("有内容应当可缓存")
	}
}

// 每个决定都要能回答「为什么」。
func TestEveryPlacementExplainsItself(t *testing.T) {
	h := placeDirect(t, baseHistory(), msg("a"))

	for _, prefix := range [][]string{msg("a", "b"), msg("完全不同")} {
		p, err := Place(h, deepseek, prefix, nil)
		if err != nil {
			t.Fatal(err)
		}
		if p.Reason == "" {
			t.Fatalf("前缀 %v 没有理由", prefix)
		}
	}
}

package cache

import "testing"

// —— batch 分配 ——

// 同一条前缀链上的一批请求：先落的写热，后面全部命中。
func TestBatchHitsBecauseItSharesOnePrefixChain(t *testing.T) {
	h := placeDirect(t, baseHistory(), msg("系统提示", "第一问"))

	batch := [][]string{
		msg("系统提示", "第一问", "答一", "第二问"),
		msg("系统提示", "第一问", "答一", "第二问", "答二", "第三问"),
		msg("系统提示", "第一问", "答一", "第二问", "答二", "第三问", "答三", "第四问"),
	}

	plan, err := PlaceBatch(h, deepseek, batch, nil, 4)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Deferred != 0 {
		t.Fatalf("不该有排队，得到 %d 条", plan.Deferred)
	}
	for i, p := range plan.Placements {
		if p.Seat < 0 {
			t.Fatalf("第 %d 条应当命中已有座位，得到 %+v", i, p)
		}
	}
	// 全部落在同一个座位上：它们本来就是一条链。
	for i, key := range plan.WroteKeys {
		if key != "s0" {
			t.Fatalf("第 %d 条应当写进 s0，得到 %q", i, key)
		}
	}
	if len(plan.History.Seats) != 1 {
		t.Fatalf("应当仍然只有 1 个座位，得到 %d", len(plan.History.Seats))
	}
}

// 座位不够时先扩到厂商上限，而不是一开始就排队。
func TestBatchGrowsUpToVendorLimit(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 1}

	batch := [][]string{msg("甲"), msg("乙"), msg("丙"), msg("丁")}
	plan, err := PlaceBatch(h, deepseek, batch, nil, 4)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Deferred != 0 {
		t.Fatalf("厂商上限 4 够装，不该排队，得到 %d 条", plan.Deferred)
	}
	if len(plan.History.Seats) != 4 {
		t.Fatalf("应当开到 4 个座位，得到 %d", len(plan.History.Seats))
	}
	if plan.History.SeatLimit != 4 {
		t.Fatalf("座位上限应当归一到厂商上限 4，得到 %d", plan.History.SeatLimit)
	}
}

// 到厂商上限还装不下的，排到下一批；这一批的座位一个都不动。
func TestBatchDefersOverflowInsteadOfEvicting(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 2}
	h = placeDirect(t, h, msg("甲"))
	h = placeDirect(t, h, msg("乙"))

	batch := [][]string{msg("丙"), msg("丁")}
	plan, err := PlaceBatch(h, deepseek, batch, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Deferred != 2 {
		t.Fatalf("2 条都该排队，得到 %d", plan.Deferred)
	}
	for i, p := range plan.Placements {
		if !p.Deferred || p.Reason == "" {
			t.Fatalf("第 %d 条应当是排队且说清原因，得到 %+v", i, p)
		}
		if p.EvictedKey != "" {
			t.Fatalf("第 %d 条不该淘汰任何座位，得到 %+v", i, p)
		}
	}
	if len(plan.History.Seats) != 2 {
		t.Fatalf("座位数不该变，得到 %d", len(plan.History.Seats))
	}
	if plan.History.Seats[0].Prefix[0] != "甲" || plan.History.Seats[1].Prefix[0] != "乙" {
		t.Fatal("原有座位的内容被改动了")
	}
}

// 飞行中的座位在 batch 里也不会被覆盖，只会排队。
func TestBatchNeverStealsBusySeat(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 1}
	h = placeDirect(t, h, msg("甲"))

	plan, err := PlaceBatch(h, deepseek, [][]string{msg("乙")}, BusySet{"s0": true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Deferred != 1 {
		t.Fatalf("应当排队，得到 %d", plan.Deferred)
	}
	if plan.History.Seats[0].Prefix[0] != "甲" {
		t.Fatal("飞行中的座位被覆盖了")
	}
}

// 排队的那条不能落盘。
func TestApplyRefusesDeferred(t *testing.T) {
	h := baseHistory()
	if _, _, err := Apply(h, deepseek, Placement{Seat: -1, Deferred: true, Reason: "x"}, msg("甲"), nil); err == nil {
		t.Fatal("排队的请求不该被落盘")
	}
}

// —— Identity 的边界 ——

// 换推理档位是另一个作用域：前缀不再互通。
func TestEffortIsPartOfIdentity(t *testing.T) {
	h := placeDirect(t, baseHistory(), msg("系统提示"))

	high := Identity{Provider: "deepseek", Model: "deepseek-flash", Effort: "high"}
	if _, err := Place(h, high, msg("系统提示", "新"), nil); err == nil {
		t.Fatal("换 effort 应当被拒绝")
	}
	if got, want := high.String(), "deepseek/deepseek-flash@high"; got != want {
		t.Fatalf("String() = %q，想要 %q", got, want)
	}
}

// —— 命中一样多时的偏序 ——

// 命中长度一样时选最老的：让它再被写一次，等于免费续命。
func TestTieBreakPrefersOldestSeat(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 4}
	h.Seats = []Seat{
		{Key: "s0", Prefix: msg("共同前缀"), UsedAt: 9},
		{Key: "s1", Prefix: msg("共同前缀"), UsedAt: 3},
	}

	p, err := Place(h, deepseek, msg("共同前缀", "新"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != 1 {
		t.Fatalf("应当命中更老的 s1（下标 1），得到 %+v", p)
	}
}

// 一样老时选编号最小的。
func TestTieBreakFallsBackToLowestKey(t *testing.T) {
	h := History{Identity: deepseek, SeatLimit: 4}
	h.Seats = []Seat{
		{Key: "s2", Prefix: msg("共同前缀"), UsedAt: 3},
		{Key: "s1", Prefix: msg("共同前缀"), UsedAt: 3},
	}

	p, err := Place(h, deepseek, msg("共同前缀", "新"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != 1 {
		t.Fatalf("一样老应当选编号最小的 s1（下标 1），得到 %+v", p)
	}
}

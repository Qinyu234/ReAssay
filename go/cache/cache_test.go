package cache

import (
	"errors"
	"strings"
	"testing"
)

// msg 是造测试数据的便利函数：把参数当作消息片段。
func msg(parts ...string) []string { return parts }

// 测试用的身份。座位只属于它。
var deepseek = Identity{Provider: "deepseek", Model: "deepseek-flash"}

func newHistory(limit int) History {
	return History{Identity: deepseek, SeatLimit: limit}
}

// place 是「算一次分配并落盘」的简写。
func place(t *testing.T, h History, prefix []string) History {
	t.Helper()
	return placeAs(t, h, deepseek, prefix)
}

func placeAs(t *testing.T, h History, who Identity, prefix []string) History {
	t.Helper()
	p, err := Place(h, who, prefix)
	if err != nil {
		t.Fatalf("分配失败：%v", err)
	}
	next, err := Apply(h, who, p, prefix)
	if err != nil {
		t.Fatalf("落盘失败：%v", err)
	}
	return next
}

// 空历史 + 新前缀：新开座位。
func TestFirstPlacementOpensSeat(t *testing.T) {
	h := newHistory(4)
	p, err := Place(h, deepseek, msg("你是一个助手", "你好"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != -1 {
		t.Fatalf("空历史应当新开座位，得到 %+v", p)
	}
	h = place(t, h, msg("你是一个助手", "你好"))
	if len(h.Seats) != 1 {
		t.Fatalf("应当有 1 个座位，得到 %d", len(h.Seats))
	}
}

// 追加一轮：应复用同一个座位，命中之前全部片段。
func TestAppendReusesSeat(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("系统提示", "第一问"))

	p, err := Place(h, deepseek, msg("系统提示", "第一问", "我答", "第二问"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != 0 {
		t.Fatalf("应当复用座位 0，得到 %+v", p)
	}
	if p.Reuse != 2 {
		t.Fatalf("应当命中前 2 段，得到 %d", p.Reuse)
	}
}

// 前缀中间断开：只能命中到断开处为止。
func TestMatchStopsAtFirstDivergence(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("系统提示", "第一问"))

	p, err := Place(h, deepseek, msg("系统提示", "换成别的了", "第一问"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Reuse != 1 {
		t.Fatalf("中间断开后只该命中 1 段，得到 %d", p.Reuse)
	}
}

// 多个座位时，挑命中最多的那个。
func TestPicksSeatWithLongestMatch(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("A", "A2", "A3"))
	h = place(t, h, msg("B", "B2"))

	p, err := Place(h, deepseek, msg("A", "A2", "A3", "新"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != 0 {
		t.Fatalf("应当选命中更多的座位 0，得到 %+v", p)
	}
	if p.Reuse != 3 {
		t.Fatalf("应当命中 3 段，得到 %d", p.Reuse)
	}
}

// 命中一样多时，作废更少的优先。
func TestTieBreaksOnDiscard(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("公共"))
	h = place(t, h, msg("长尾巴", "再长一点"))

	p, err := Place(h, deepseek, msg("公共", "不同"))
	if err != nil {
		t.Fatal(err)
	}
	// 座位 0 命中 1 段、作废 1 段；座位 1 命中 0 段、作废 2 段。
	if p.Seat != 0 {
		t.Fatalf("应当选作废更少的座位 0，得到 %+v", p)
	}
	if p.Discard != 1 {
		t.Fatalf("应作废 1 段，得到 %d", p.Discard)
	}
}

// 没有座位能命中任何片段：新开，而不是白白作废旧内容。
func TestNoMatchOpensNewSeat(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("完全不同的开头", "内容"))

	p, err := Place(h, deepseek, msg("新对话", "新内容"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != -1 {
		t.Fatalf("命中 0 段时不该复用座位，得到 %+v", p)
	}
}

// 座位满了：新的只能淘汰最久未用的。
func TestFullSeatsEvictOldest(t *testing.T) {
	h := newHistory(2)
	h = place(t, h, msg("A"))
	h = place(t, h, msg("B"))

	p, err := Place(h, deepseek, msg("C"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != -1 {
		t.Fatalf("座位满了应当走淘汰，得到 %+v", p)
	}
	if !strings.Contains(p.Reason, "淘汰") {
		t.Fatalf("理由应当说明是淘汰，得到 %q", p.Reason)
	}

	h = place(t, h, msg("C"))
	if len(h.Seats) != 2 {
		t.Fatalf("淘汰后仍应保持 2 个座位，得到 %d", len(h.Seats))
	}
	for _, s := range h.Seats {
		if len(s.Prefix) > 0 && s.Prefix[0] == "A" {
			t.Fatalf("最久未用的 A 应当被淘汰，剩下了 %+v", h.Seats)
		}
	}
}

// 同长度命中、同作废量时，保留更近用过的。
func TestTieBreaksOnRecency(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("甲的公共", "尾巴"))
	h = place(t, h, msg("乙的公共", "尾巴"))

	// 两个座位此时各命中 0 段（前缀不同），手工把命中调成一致来测「并列」。
	h.Seats[0] = Seat{Key: "a", Prefix: msg("公共", "尾巴"), UsedAt: 5}
	h.Seats[1] = Seat{Key: "b", Prefix: msg("公共", "尾巴"), UsedAt: 9}

	p, err := Place(h, deepseek, msg("公共", "尾巴", "新"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != 1 {
		t.Fatalf("应当保留最近用过的座位 1，得到 %+v", p)
	}
}

// 跨 provider/model 复用座位是错的，必须拒绝。
func TestForeignHistoryIsRefused(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("系统提示", "第一问"))

	other := Identity{Provider: "moonshot", Model: "kimi-k3"}
	if _, err := Place(h, other, msg("系统提示", "第一问", "新内容")); !errors.Is(err, ErrForeignHistory) {
		t.Fatalf("换 provider 应当被拒绝，得到 %v", err)
	}

	if _, err := Apply(h, other, Placement{Seat: 0}, msg("x")); !errors.Is(err, ErrForeignHistory) {
		t.Fatalf("换 provider 不能写进座位表，得到 %v", err)
	}
}

// 同一 provider 下换 model 也是另一个作用域。
func TestModelSwitchIsAlsoForeign(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("系统提示"))

	sibling := Identity{Provider: "deepseek", Model: "deepseek-v4-pro"}
	if _, err := Place(h, sibling, msg("系统提示", "新")); !errors.Is(err, ErrForeignHistory) {
		t.Fatalf("同 provider 换 model 也应当被拒绝，得到 %v", err)
	}
}

// 身份相同才能复用——这是「provider/model 是硬边界」的正向一半。
func TestSameIdentityReuses(t *testing.T) {
	h := newHistory(4)
	h = place(t, h, msg("系统提示"))

	p, err := Place(h, deepseek, msg("系统提示", "新"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Seat != 0 || p.Reuse != 1 {
		t.Fatalf("同身份应当复用座位 0 且命中 1 段，得到 %+v", p)
	}
}

// 空前缀不构成座位。
func TestCacheableRejectsBlank(t *testing.T) {
	if Cacheable(nil) {
		t.Fatal("空前缀不该缓存")
	}
	if Cacheable(msg("", "   ", "\n")) {
		t.Fatal("纯空白不该缓存")
	}
	if !Cacheable(msg("有内容")) {
		t.Fatal("有内容应当可缓存")
	}
}

// 每个决定都要给理由。
func TestEveryPlacementExplainsItself(t *testing.T) {
	h := newHistory(2)
	h = place(t, h, msg("a"))
	for _, prefix := range [][]string{msg("a", "b"), msg("x")} {
		p, err := Place(h, deepseek, prefix)
		if err != nil {
			t.Fatal(err)
		}
		if p.Reason == "" {
			t.Fatalf("前缀 %v 没有理由", prefix)
		}
	}
}

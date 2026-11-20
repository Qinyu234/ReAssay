package watch

import (
	"errors"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)

func newCloset(t *testing.T) Closet {
	t.Helper()
	return Closet{
		"deepseek/pricing":  {ID: "deepseek/pricing", URL: "https://api-docs.deepseek.com/zh-cn/quick_start/pricing"},
		"anthropic/pricing": {ID: "anthropic/pricing", URL: "https://www.anthropic.com/pricing"},
	}
}

func observe(t *testing.T, c Closet, id string, body string, at time.Time) Closet {
	t.Helper()
	next, err := Observe(c, Observation{ID: id, Body: []byte(body), At: at})
	if err != nil {
		t.Fatalf("观察 %s 失败：%v", id, err)
	}
	return next
}

// 第一次看只记基准，不该报「变了」。
func TestFirstLookIsBaseline(t *testing.T) {
	c := observe(t, newCloset(t), "deepseek/pricing", "输入 1元 输出 4元", t0)
	if got := Todos(c, t0); len(got) != 0 {
		t.Fatalf("第一次不该有待办，得到 %d 条", len(got))
	}
	if c["deepseek/pricing"].Status != Same {
		t.Fatalf("第一次应当是 Same，得到 %s", c["deepseek/pricing"].Status)
	}
}

// 内容一样 → 没有待办。
func TestSameContentNoTodo(t *testing.T) {
	c := observe(t, newCloset(t), "deepseek/pricing", "输入 1元 输出 4元", t0)
	c = observe(t, c, "deepseek/pricing", "输入 1元 输出 4元", t0.Add(24*time.Hour))
	if got := Todos(c, t0.Add(24*time.Hour)); len(got) != 0 {
		t.Fatalf("内容没变却有待办：%+v", got)
	}
}

// 内容变了 → 一条待办，带上从什么时候开始。
func TestChangedContentRaisesTodo(t *testing.T) {
	c := observe(t, newCloset(t), "deepseek/pricing", "输入 1元 输出 4元", t0)
	later := t0.Add(24 * time.Hour)
	c = observe(t, c, "deepseek/pricing", "输入 2元 输出 8元", later)

	todos := Todos(c, later.Add(2*time.Hour))
	if len(todos) != 1 {
		t.Fatalf("应当有 1 条待办，得到 %d", len(todos))
	}
	if todos[0].FirstSeen != later {
		t.Fatalf("FirstSeen 应当是最早发现变化的时刻 %v，得到 %v", later, todos[0].FirstSeen)
	}
	if todos[0].Age != 2*time.Hour {
		t.Fatalf("挂了 2 小时，得到 %v", todos[0].Age)
	}
}

// 连着几天都变：FirstSeen 保持最早那次，不要每次刷新。
func TestFirstSeenStaysAtEarliest(t *testing.T) {
	c := observe(t, newCloset(t), "deepseek/pricing", "版本 A", t0)
	first := t0.Add(24 * time.Hour)
	c = observe(t, c, "deepseek/pricing", "版本 B", first)
	c = observe(t, c, "deepseek/pricing", "版本 C", first.Add(24*time.Hour))
	c = observe(t, c, "deepseek/pricing", "版本 D", first.Add(48*time.Hour))

	todos := Todos(c, first)
	if len(todos) != 1 || todos[0].FirstSeen != first {
		t.Fatalf("FirstSeen 应当固定为 %v，得到 %+v", first, todos)
	}
}

// 人确认之后，比对基准换成新内容。
func TestAcceptRebaselines(t *testing.T) {
	c := observe(t, newCloset(t), "deepseek/pricing", "版本 A", t0)
	c = observe(t, c, "deepseek/pricing", "版本 B", t0.Add(time.Hour))

	if err := Accept(c, "deepseek/pricing", []byte("版本 B"), t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := Todos(c, t0.Add(2*time.Hour)); len(got) != 0 {
		t.Fatalf("确认后不该还有待办：%+v", got)
	}

	// 再拿版本 B 去观察：应当算「没变」，说明基准真的换了。
	c = observe(t, c, "deepseek/pricing", "版本 B", t0.Add(3*time.Hour))
	if got := Todos(c, t0.Add(3*time.Hour)); len(got) != 0 {
		t.Fatalf("确认后的基准应当是版本 B：%+v", got)
	}
}

// 抓取失败不算「没变」：状态保持原样，并且要能被 Unchecked 抓出来。
func TestFetchFailureDoesNotClearChange(t *testing.T) {
	c := observe(t, newCloset(t), "deepseek/pricing", "版本 A", t0)
	c = observe(t, c, "deepseek/pricing", "版本 B", t0.Add(time.Hour))

	_, err := Observe(c, Observation{ID: "deepseek/pricing", Err: errors.New("超时"), At: t0.Add(2 * time.Hour)})
	if err == nil {
		t.Fatal("抓取失败应当返回错误")
	}
	if c["deepseek/pricing"].Status != Changed {
		t.Fatalf("抓取失败不该清掉待办，得到 %s", c["deepseek/pricing"].Status)
	}
}

// 空响应也不算「没变」。
func TestEmptyBodyIsNotUnchanged(t *testing.T) {
	c := newCloset(t)
	if _, err := Observe(c, Observation{ID: "deepseek/pricing", Body: nil, At: t0}); err == nil {
		t.Fatal("空响应不该被当成一次成功的观察")
	}
}

// 没检查上的页面要报出来——静默失效的监护比没有监护更糟。
func TestUncheckedSurfacesSilentFailures(t *testing.T) {
	c := observe(t, newCloset(t), "deepseek/pricing", "版本 A", t0)

	stale := Unchecked(c, t0.Add(48*time.Hour), 24*time.Hour)
	if len(stale) != 2 {
		t.Fatalf("两天没检查的应当有两条，得到 %v", stale)
	}
	fresh := Unchecked(c, t0.Add(time.Hour), 24*time.Hour)
	if len(fresh) != 1 || fresh[0] != "anthropic/pricing" {
		t.Fatalf("只有 anthropic 从没检查过，得到 %v", fresh)
	}
}

// 天天变的构建号和时间戳不该触发提醒。
func TestVolatileBitsAreIgnored(t *testing.T) {
	a := `<script src="main.12345678.js"></script>更新于 <span>2026-11-20</span> 输入 1元`
	b := `<script src="main.77bb01d9.js"></script>更新于 <span>2026-11-21</span> 输入 1元`

	c := observe(t, newCloset(t), "deepseek/pricing", a, t0)
	c = observe(t, c, "deepseek/pricing", b, t0.Add(24*time.Hour))
	if got := Todos(c, t0.Add(24*time.Hour)); len(got) != 0 {
		t.Fatalf("只有构建号和时间戳变了，不该提醒：%+v", got)
	}
}

// 真正的数字变化要被抓住。
func TestRealPriceChangeIsCaught(t *testing.T) {
	a := `<span>2026-11-20</span> 输入 1元`
	b := `<span>2026-11-20</span> 输入 2元`

	c := observe(t, newCloset(t), "deepseek/pricing", a, t0)
	c = observe(t, c, "deepseek/pricing", b, t0.Add(24*time.Hour))
	if got := Todos(c, t0.Add(24*time.Hour)); len(got) != 1 {
		t.Fatalf("价格数字变了却没提醒：%+v", got)
	}
}

// 存了再读，状态不丢。
func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/pages.json"
	c := observe(t, newCloset(t), "deepseek/pricing", "版本 A", t0)
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	back, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if back["deepseek/pricing"].Hash != c["deepseek/pricing"].Hash {
		t.Fatalf("哈希没存下来")
	}
}

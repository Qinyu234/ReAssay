package cache

import "testing"

// 这些数字不是任何厂商的真实价格，只为验证比较逻辑。
var cheapWrite = Price{InputMiss: 2.0, InputHit: 0.2, CacheWrite: 0.5}
var noWriteFee = Price{InputMiss: 2.0, InputHit: 0.2, CacheWrite: 0}

// 只读一次：写缓存是纯亏，因为折扣用不上。
func TestSingleReadDoesNotWrite(t *testing.T) {
	d := Route(noWriteFee, Request{PrefixTokens: 1_000_000, FutureReads: 1})
	if d.Write {
		t.Fatalf("只读一次不该写缓存：%+v", d)
	}
}

// 完全不给定未来：按 0 次算，也就是不写。
func TestUnknownFutureDoesNotWrite(t *testing.T) {
	d := Route(noWriteFee, Request{PrefixTokens: 1_000_000, FutureReads: 0})
	if d.Write {
		t.Fatalf("不知道会不会复用就不该预先付费：%+v", d)
	}
}

// 会复用很多次、且没有写入费：一定写。
func TestFrequentReuseWithoutWriteFeeWrites(t *testing.T) {
	d := Route(noWriteFee, Request{PrefixTokens: 1_000_000, FutureReads: 10})
	if !d.Write {
		t.Fatalf("复用时写入免费，应当写：%+v", d)
	}
}

// 有写入费时，复用次数必须足够多才划算。
//
// CacheWrite=0.5，每百万；InputMiss=2.0，InputHit=0.2，差额 1.8。
// 写入成本 = 0.5；reads-1 次收益 = 1.8×(reads-1)。
// reads=2 → 收益 1.8 > 0.5，写。
func TestWriteFeeNeedsEnoughReuse(t *testing.T) {
	d := Route(cheapWrite, Request{PrefixTokens: 1_000_000, FutureReads: 2})
	if !d.Write {
		t.Fatalf("复用 2 次收益已覆盖写入成本，应当写：%+v", d)
	}

	// 写入费很高时，2 次不够。
	expensive := Price{InputMiss: 2.0, InputHit: 1.9, CacheWrite: 5.0}
	d = Route(expensive, Request{PrefixTokens: 1_000_000, FutureReads: 2})
	if d.Write {
		t.Fatalf("写入费太高、折扣太小，不该写：%+v", d)
	}
	if d.Savings >= d.WriteCost {
		t.Fatalf("结论和数字对不上：省 %v vs 写 %v", d.Savings, d.WriteCost)
	}
}

// 已经在缓存里：不重写。
func TestAlreadyCachedDoesNotRewrite(t *testing.T) {
	d := Route(noWriteFee, Request{PrefixTokens: 1_000_000, FutureReads: 100, AlreadyCached: true})
	if d.Write {
		t.Fatalf("已经缓存了不该再写：%+v", d)
	}
}

// 命中价不低于未命中价：缓存没有收益。
func TestNoBenefitWhenHitNotCheaper(t *testing.T) {
	p := Price{InputMiss: 1.0, InputHit: 1.0, CacheWrite: 0}
	d := Route(p, Request{PrefixTokens: 1_000_000, FutureReads: 100})
	if d.Write {
		t.Fatalf("命中价和未命中价一样，缓存没有收益：%+v", d)
	}
}

// 没有前缀：什么也不做。
func TestNoPrefixNoWrite(t *testing.T) {
	d := Route(noWriteFee, Request{PrefixTokens: 0, FutureReads: 100})
	if d.Write {
		t.Fatalf("没有前缀不该写：%+v", d)
	}
}

// 每个决定都要能回答「为什么」。
func TestEveryDecisionExplainsItself(t *testing.T) {
	cases := []Request{
		{},
		{PrefixTokens: 1_000_000, FutureReads: 1},
		{PrefixTokens: 1_000_000, FutureReads: 100},
		{PrefixTokens: 1_000_000, FutureReads: 100, AlreadyCached: true},
	}
	for _, r := range cases {
		d := Route(cheapWrite, r)
		if d.Reason == "" {
			t.Fatalf("请求 %+v 没有给出理由", r)
		}
	}
}

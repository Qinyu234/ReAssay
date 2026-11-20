package cache

// 缓存命中路由。只有一件事：这一轮该不该写缓存。
//
// 为什么只做这一件事：
//   - Anthropic 的 cache_control 断点由调用方指定，我们直接通过，不碰。
//   - DeepSeek / Kimi 这类只看 token 前缀命中，判断很干净，适合做。
//
// 判据是一个两数比较：
//
//   写入成本   = 写价 × 前缀token
//   省下的钱   = (输入价 − 命中价) × 前缀token × 后续命中次数
//   写 ⟺ 省下的钱 > 写入成本
//
// 唯一的未知数是「后续命中次数」。它必须由调用方给，因为我们不会预测未来。
// 不给就默认 1 —— 按「只读一次」算，也就是最保守的估计。

// Price 是一次路由需要的最少价格信息。它不是计价器，只是比较用的几个数。
//
// 单位任意，只要是同一币种、同一量纲（例如都是「每百万 token」）。
// 本包不做货币换算，也不做分段。
type Price struct {
	// InputMiss 是未命中缓存的输入单价。
	InputMiss float64
	// InputHit 是命中缓存的输入单价。
	InputHit float64
	// CacheWrite 是写缓存的单价。DeepSeek 这类没有单独写价的填 0。
	CacheWrite float64
}

// Request 是路由要看的输入。
type Request struct {
	// PrefixTokens 是可能被缓存的前缀长度。
	//
	// 注意这是「前缀」不是「全部输入」：只有从头开始那段一模一样的内容才会命中。
	// 算错了这个数，判断就错了。
	PrefixTokens int64
	// FutureReads 是预计之后还会用这段前缀的次数。0 或 1 表示不会再复用。
	FutureReads int64
	// AlreadyCached 表示这段前缀已经在缓存里了，不需要再写。
	AlreadyCached bool
	// CacheTTLMinutes 是缓存的存活时间。DeepSeek 这类没有 TTL 概念的留 0。
	CacheTTLMinutes int
}

// Decision 是路由的结论。
type Decision struct {
	// Write 表示这一轮应当把前缀写进缓存。
	Write bool
	// Reason 是给人看的一句话，要能直接回答「为什么」。
	Reason string
	// WriteCost 和 Savings 是判断依据的两个数，附在上面方便核对。
	WriteCost float64
	Savings   float64
}

// Route 决定这一轮要不要写缓存。
//
// 它不预测未来：FutureReads 由调用方给。给不出来就传 0，
// 结果会是「不写」——这是对的，因为不知道会不会再用就不该预先付费。
func Route(p Price, r Request) Decision {
	if r.PrefixTokens <= 0 {
		return Decision{Write: false, Reason: "没有可缓存的前缀"}
	}

	// 命中价不低于未命中价：缓存没有任何优惠，写它纯亏。
	if p.InputHit >= p.InputMiss {
		return Decision{
			Write:  false,
			Reason: "命中价不低于未命中价，缓存没有收益",
		}
	}

	if r.AlreadyCached {
		return Decision{Write: false, Reason: "这段前缀已经在缓存里，不需要重写"}
	}

	reads := r.FutureReads
	if reads < 2 {
		// 只读一次：省下的钱只够一次折扣，还要付写入费，不划算。
		// 这条不是保守估计，是算术结论。
		return Decision{
			Write:  false,
			Reason: "预计不会再复用（后续读取 < 2 次），写缓存付了写入费却用不上折扣",
		}
	}

	unit := float64(r.PrefixTokens) / 1_000_000
	writeCost := unit * p.CacheWrite
	// 第一次读本来就要按未命中付费；从第二次起才产生差额。
	savings := unit * (p.InputMiss - p.InputHit) * float64(reads-1)

	if savings <= writeCost {
		return Decision{
			Write:     false,
			Reason:    "省下的钱不足以覆盖写入成本",
			WriteCost: writeCost,
			Savings:   savings,
		}
	}

	return Decision{
		Write:     true,
		Reason:    "复用次数足够，省的比写的多",
		WriteCost: writeCost,
		Savings:   savings,
	}
}

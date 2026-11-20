package core

import "strconv"

// 记录：链上唯一的一等对象。
//
// 形状即契约：缺 ServiceVersion 的记录构造不出来，因此无法用错的版本重放。
// 承诺 A 在这里落地——不是靠「有个 inverse 函数」，而是靠记录里
// 一定带着能重建它的数据，或者明确声明「这个对象本来就无法重建」。

// RecordKind 是记录的种类。
type RecordKind string

const (
	KindInstruction RecordKind = "instruction"
	KindDenial      RecordKind = "denial"
	KindDegradation RecordKind = "degradation"
	KindExternal    RecordKind = "external"
	KindIntent      RecordKind = "intent"
)

// HLC 是混合逻辑钟：时间只用来排序，不用来裁决。
type HLC struct {
	PhysicalMS int64
	Logical    int64
	Node       string
}

// Before 是唯一的比较实现。任何地方要比 HLC 都调这里，不许自己写。
func (a HLC) Before(b HLC) bool {
	if a.PhysicalMS != b.PhysicalMS {
		return a.PhysicalMS < b.PhysicalMS
	}
	if a.Logical != b.Logical {
		return a.Logical < b.Logical
	}
	return a.Node < b.Node
}

// Rebuildable 说明这条记录恢复什么、怎么恢复。
// 承诺 A 的判据从这里读，不从「有没有逆元函数」读。
type Rebuildable struct {
	// Object 是被写的对象（路径、键名等）。
	Object string
	// Inverse 是逆元名；不适用时为空。
	Inverse string
	// Prior 是前像；没存时为空。
	Prior []byte
}

// CanRebuild 是承诺 A 对单条记录的判据。
func (r Rebuildable) CanRebuild() bool {
	return r.Inverse != "" || len(r.Prior) > 0
}

// Record 是链上的一条。字段全部导出是为了能序列化；
// 构造只能经 NewRecord，因为它会拒绝不合法的形状。
type Record struct {
	ID             string
	HLC            HLC
	Parents        []string
	Actor          string
	Service        string
	ServiceVersion string
	Kind           RecordKind
	Forward        []byte
	// Rebuild 为空表示这条记录不改变世界（纯读、拒绝、意图）。
	Rebuild []Rebuildable
	// Degraded 是本次降级声明：能力可以降，可见性不行。
	Degraded *Degradation
}

// Degradation 是能力退化的显式声明。
type Degradation struct {
	Promise    string
	From       Tier
	To         Tier
	Reason     string
	ResumeWhen string
}

// RecordRefused 是记录形状不合法。
type RecordRefused struct {
	Field  string
	Reason string
}

func (e *RecordRefused) Error() string {
	return "record refused: " + e.Field + ": " + e.Reason
}

// NewRecord 是唯一能造出 Record 的入口。
//
// 它拒绝的东西就是「重放时会发生的事」：
//   - 没有 ServiceVersion  → 重放时不知道该用哪版实现
//   - 没有 HLC 或 Node     → 顺序不可确定（承诺 B）
//   - 写类指令没有恢复数据  → 无法重建（承诺 A）
func NewRecord(r Record) (Record, error) {
	if r.ID == "" {
		return Record{}, &RecordRefused{"ID", "记录必须有 id"}
	}
	if r.Service == "" {
		return Record{}, &RecordRefused{"Service", "记录必须知道是哪个服务写的"}
	}
	if r.ServiceVersion == "" {
		return Record{}, &RecordRefused{"ServiceVersion", "重放必须知道用哪一版实现"}
	}
	if r.HLC.Node == "" {
		return Record{}, &RecordRefused{"HLC.Node", "没有节点名的时钟无法排序"}
	}
	switch r.Kind {
	case KindInstruction, KindDenial, KindDegradation, KindExternal, KindIntent:
	default:
		return Record{}, &RecordRefused{"Kind", "未知的记录种类"}
	}

	// 只有 instruction 会改世界；改世界就必须能重建。
	if r.Kind == KindInstruction && len(r.Rebuild) == 0 && r.Degraded == nil {
		return Record{}, &RecordRefused{
			"Rebuild",
			"改世界的指令必须登记恢复数据；确实无法重建时要声明降级",
		}
	}
	for i, rb := range r.Rebuild {
		if !rb.CanRebuild() {
			return Record{}, &RecordRefused{
				"Rebuild[" + strconv.Itoa(i) + "]",
				"这一项既没有逆元也没有前像",
			}
		}
	}

	return r, nil
}



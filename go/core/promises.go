package core

// 承诺表：SSOT 的另一半。一条承诺必须带档位与判据，档位是承诺的一部分。
//
// 档位有三档，软承诺是正当的——唯一的缺陷是「没说自己是软承诺」。
//   guarantee   设计上让违背不可表达或注册期拒绝
//   checked     执行前检查，检查不过就不执行
//   best_effort 尽力而为，失败必须记录，不得静默
//
// 注意 A 的措辞：承诺的是**信息等价、可重建**，不是「有逆元」。
// 逆元只是一种手段，而且不是所有操作都有；有逆元的写操作降级用它，
// 没有的就用前像或重做。手段可以换，判据不能换。

// Tier 是承诺的诚实度，不是强度。
type Tier string

const (
	Guarantee  Tier = "guarantee"
	Checked    Tier = "checked"
	BestEffort Tier = "best_effort"
)

// Promise 是一条对外承诺。
type Promise struct {
	ID string
	// Name 是给人看的短名，不是实现名字。
	Name string
	Tier Tier
	// Limit 是设计期限制：让违背不可表达（guarantee）或执行前就拒（checked）。
	Limit string
	// Check 是会失败的判据。skip 不算通过。
	Check string
}

// Promises 是已声明的全部承诺。顺序即优先级。
var Promises = []Promise{
	{
		ID:   "A",
		Name: "状态可重建",
		Tier: Guarantee,
		Limit: "每个写记录必须声明自己的重建手段：逆元（写操作适用时）或前像，二者至少其一；" +
			"两者都没有的记录构造不出来。重建手段是记录的一部分，不随实现变化",
		Check: "从任一前缀重建，与直接 fold 全链逐字段相等；重建不看原始请求，只看记录",
	},
	{
		ID:   "B",
		Name: "顺序可确定",
		Tier: Guarantee,
		Limit: "记录必带 HLC 与因果父；时间只排序不裁决；HLC 启动时从链尾恢复而非本地时钟",
		Check: "系统时钟回拨一小时重放，链顺序与 fold 结果不变",
	},
	{
		ID:   "C",
		Name: "权限可复现",
		Tier: Guarantee,
		Limit: "can(op,V) 是唯一判定点；策略只追加，版本绑定历史；无策略全拒",
		Check: "重放旧链同一步拒绝、同一理由；追加放宽策略后历史判定不变",
	},
	{
		ID:   "D",
		Name: "无旁路",
		Tier: Guarantee,
		Limit: "工具集即写入口；子进程的写与模型的读也在入口内；不合规能力注册期拒绝",
		Check: "关掉入口后世界不变；未注册的服务无法产生记录",
	},
	{
		ID:   "E",
		Name: "密钥不出进程",
		Tier: Guarantee,
		Limit: "机密只经解封出现；普通读只得占位符；替换发生在执行瞬间",
		Check: "无能力读取得到 «secret:path»；日志与出站无明文",
	},
	{
		ID:   "F",
		Name: "归因完备",
		Tier: Guarantee,
		Limit: "世界每个字节都可指回一条记录；链外改动可被检出",
		Check: "在链外改一个文件，检出报出路径与字节",
	},
	{
		ID:   "G",
		Name: "提交即持久",
		Tier: Guarantee,
		Limit: "提交必须 fsync 且只追加；已发布的核心版本字节不变",
		Check: "写 → flush → kill -9 → 重放，承诺 A 的判据仍成立",
	},
	{
		ID:   "H",
		Name: "隔离",
		Tier: BestEffort,
		Limit: "调 OS 原语（AppContainer / Seatbelt / Landlock+seccomp），不自研沙箱",
		Check: "声明的后端下越界读写失败；后端不可用时拒绝执行，不静默放行",
	},
}

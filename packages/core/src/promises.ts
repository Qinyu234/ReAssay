// 承诺表：SSOT 的另一半。一条承诺必须带档位与判据，档位是承诺的一部分。
// 允许软承诺；软承诺必须自己说出来。

export type Tier = "guarantee" | "checked" | "best_effort";

export interface Promise {
	readonly id: string;
	readonly name: string;
	readonly tier: Tier;
	/** 设计期限制：让违背不可表达（guarantee）或执行前就拒（checked）。 */
	readonly limit: string;
	/** 会失败的判据。skip 不算通过。 */
	readonly check: string;
}

export const PROMISES: readonly Promise[] = Object.freeze([
	{
		id: "A",
		name: "指令可逆",
		tier: "guarantee",
		limit: "合同的 write 必须同时给出正向、逆向、撤销后断言；缺逆元的 write 注册不进来",
		check: "写 → 撤销 → 按声明字段重算，逐项相等；撤销任意前缀与从该前缀重算结果相同",
	},
	{
		id: "B",
		name: "顺序可确定",
		tier: "guarantee",
		limit: "记录必带 HLC 与因果父；时间只排序不裁决；HLC 启动时从链尾恢复",
		check: "系统时钟回拨一小时重放，链顺序与 fold 结果不变",
	},
	{
		id: "C",
		name: "权限可复现",
		tier: "guarantee",
		limit: "can(op,V) 是唯一判定点；策略只追加，版本绑定历史；无策略全拒",
		check: "重放旧链同一步拒绝、同一理由；追加放宽策略后历史判定不变",
	},
	{
		id: "D",
		name: "无旁路",
		tier: "guarantee",
		limit: "工具集即写入口；子进程的写与模型的读也在入口内；不合规能力注册期拒绝",
		check: "关掉入口后世界不变；未注册的服务无法产生记录",
	},
	{
		id: "E",
		name: "密钥不出进程",
		tier: "guarantee",
		limit: "机密只经 Confidential 解封；普通读只得占位符；替换发生在执行瞬间",
		check: "无能力读取得到 «secret:path»；日志与出站无明文",
	},
	{
		id: "F",
		name: "归因完备",
		tier: "guarantee",
		limit: "世界每个字节都可指回一条记录；链外改动可被 scrub 检出",
		check: "在链外改一个文件，scrub 报出路径与字节",
	},
	{
		id: "G",
		name: "提交即持久",
		tier: "guarantee",
		limit: "提交必须 fsync 且只追加；已发布的核心版本字节不变",
		check: "写 → flush → kill -9 → 重放，承诺 A 的断言仍成立",
	},
	{
		id: "H",
		name: "隔离",
		tier: "best_effort",
		limit: "调 OS 原语（AppContainer / Seatbelt / Landlock+seccomp），不自研沙箱",
		check: "声明的后端下越界读写失败；后端不可用时拒绝执行，不静默放行",
	},
]);

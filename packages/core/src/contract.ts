// 合同：能力在注册期提交的声明。声明即门槛——缺项不是运行期报错，是装不进来。

import { int, num, obj, oneOf, opt, str, unknown, type Static } from "@earendil-works/pi-schema";

export const Effect = oneOf(["pure", "read", "write", "irreversible"]);
export type Effect = Static<typeof Effect>;

/** 预算：至少一项。gate 检查「至少一项」，因为零预算与无限预算是两种不同的意思。 */
export const Budget = obj({
	money: opt(num({ minimum: 0 })),
	ms: opt(int({ minimum: 0 })),
	bytes: opt(int({ minimum: 0 })),
	calls: opt(int({ minimum: 0 })),
});
export type Budget = Static<typeof Budget>;

export const Permission = obj({
	action: str({ minLength: 1 }),
	path: opt(str()),
});
export type Permission = Static<typeof Permission>;

export const ContractSpec = obj({
	name: str({ minLength: 1, pattern: "^[a-z][a-z0-9_.-]*$" }),
	version: str({ minLength: 1 }),
	effect: Effect,
	/** write 必须有逆元；irreversible 必须给 intent（且默认拒付）。 */
	inverse: opt(unknown()),
	intent: opt(unknown()),
	/** 撤销后要重算什么，写在这里；空对象等于没有断言，gate 会拒。 */
	assert: unknown(),
	budget: Budget,
	permission: Permission,
});
export type ContractSpec = Static<typeof ContractSpec>;

export interface Registered {
	readonly name: string;
	readonly version: string;
	readonly effect: Effect;
	readonly spec: ContractSpec;
}

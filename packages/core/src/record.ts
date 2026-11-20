// 记录：链上唯一的一等对象。
// 形状即契约：缺 service_version 的记录无法构造，因此无法用错的版本重放。

import { arr, int, obj, oneOf, opt, str, unknown, type Static } from "@earendil-works/pi-schema";
import { Budget } from "./contract.ts";

export const RecordKind = oneOf(["instruction", "denial", "degradation", "external", "intent"]);
export type RecordKind = Static<typeof RecordKind>;

/** 混合逻辑钟：时间只用来排序，不用来裁决。 */
export const Hlc = obj({
	physical_ms: int({ minimum: 0 }),
	logical: int({ minimum: 0 }),
	node: str({ minLength: 1 }),
});
export type Hlc = Static<typeof Hlc>;

export const RecordSpec = obj({
	id: str({ minLength: 1 }),
	hlc: Hlc,
	parents: arr(str()),
	actor: str({ minLength: 1 }),
	service: str({ minLength: 1 }),
	service_version: str({ minLength: 1 }),
	kind: RecordKind,
	forward: opt(unknown()),
	inverse: opt(unknown()),
	assert: opt(unknown()),
	budget: opt(Budget),
});
export type RecordSpec = Static<typeof RecordSpec>;

import assert from "node:assert/strict";
import test from "node:test";
import { compile } from "@earendil-works/pi-schema";
import {
	CORE_VERSION,
	createRegistry,
	PROMISES,
	RecordSpec,
	RegistrationRefused,
} from "../src/index.ts";

const good = {
	name: "fs.write",
	version: "1",
	effect: "write",
	inverse: { op: "fs.write", bytes: "<前像>" },
	assert: { fields: ["bytes"] },
	budget: { calls: 1 },
	permission: { action: "fs:write", path: "src/**" },
} as const;

test("核心版本已冻结", () => {
	assert.equal(CORE_VERSION, "1");
});

test("完整的 write 合同可以注册", () => {
	const registry = createRegistry();
	const registered = registry.register(good);
	assert.equal(registered.name, "fs.write");
	assert.deepEqual(registry.versions("fs.write"), ["1"]);
});

test("write 缺逆元 → 注册期拒绝，且指出字段", () => {
	const registry = createRegistry();
	const { inverse: _inverse, ...noInverse } = good;
	assert.throws(
		() => registry.register(noInverse),
		(error: unknown) => {
			assert.ok(error instanceof RegistrationRefused);
			assert.deepEqual(
				error.refusals.map((r) => r.field),
				["inverse"],
			);
			return true;
		},
	);
});

test("irreversible 缺 intent → 拒绝；给逆元也拒绝", () => {
	const registry = createRegistry();

	assert.throws(
		() => registry.register({ ...good, effect: "irreversible", inverse: undefined }),
		(error: unknown) => {
			assert.ok(error instanceof RegistrationRefused);
			assert.ok(error.refusals.some((r) => r.code === "intent_required"));
			return true;
		},
	);

	assert.throws(
		() => registry.register({ ...good, effect: "irreversible", intent: { op: "send" } }),
		(error: unknown) => {
			assert.ok(error instanceof RegistrationRefused);
			assert.ok(error.refusals.some((r) => r.code === "inverse_forbidden"));
			return true;
		},
	);
});

test("空断言 → 拒绝（等于没有判据）", () => {
	const registry = createRegistry();
	assert.throws(
		() => registry.register({ ...good, assert: {} }),
		(error: unknown) => {
			assert.ok(error instanceof RegistrationRefused);
			assert.ok(error.refusals.some((r) => r.code === "assert_required"));
			return true;
		},
	);
});

test("零预算 → 拒绝（缺省不是无限）", () => {
	const registry = createRegistry();
	assert.throws(
		() => registry.register({ ...good, budget: {} }),
		(error: unknown) => {
			assert.ok(error instanceof RegistrationRefused);
			assert.ok(error.refusals.some((r) => r.code === "budget_required"));
			return true;
		},
	);
});

test("同 name 同 version 不能注册两次（改实现要升版本）", () => {
	const registry = createRegistry();
	registry.register(good);
	assert.throws(
		() => registry.register(good),
		(error: unknown) => {
			assert.ok(error instanceof RegistrationRefused);
			assert.ok(error.refusals.some((r) => r.code === "duplicate"));
			return true;
		},
	);
	assert.deepEqual(registry.versions("fs.write"), ["1"]);
});

test("多版本共存：1 与 2 同时可用", () => {
	const registry = createRegistry();
	registry.register(good);
	registry.register({ ...good, version: "2" });
	assert.deepEqual(registry.versions("fs.write"), ["1", "2"]);
	assert.equal(registry.get("fs.write", "1")?.version, "1");
});

test("记录缺 service_version 不合法（重放必须知道用哪个版本）", () => {
	const validator = compile(RecordSpec);
	const record = {
		id: "r1",
		hlc: { physical_ms: 1, logical: 0, node: "local" },
		parents: [],
		actor: "me",
		service: "fs.write",
		kind: "instruction",
	};
	const result = validator.validate({ ...record, service_version: "1" });
	assert.equal(result.ok, true);
	assert.equal(validator.validate(record).ok, false);
});

test("承诺表：每条都有档位与判据，id 不重复", () => {
	assert.ok(PROMISES.length >= 7);
	const ids = new Set(PROMISES.map((p) => p.id));
	assert.equal(ids.size, PROMISES.length);
	for (const promise of PROMISES) {
		assert.match(promise.tier, /^(guarantee|checked|best_effort)$/);
		assert.ok(promise.check.length > 0);
		assert.ok(promise.limit.length > 0);
	}
});

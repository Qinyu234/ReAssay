// 注册门槛：核心唯一做的事就是「拒绝」。
// 缺效应类、缺逆元、缺断言、缺预算、缺权限——任一项，能力装不进来，不是运行期报错。

import { compile, type ValidationError } from "@earendil-works/pi-schema";
import { ContractSpec, type ContractSpec as Spec, type Effect, type Registered } from "./contract.ts";

const contractValidator = compile(ContractSpec);

export interface Refusal {
	readonly code: string;
	readonly field: string;
	readonly message: string;
}

export class RegistrationRefused extends Error {
	readonly refusals: readonly Refusal[];

	constructor(name: string, refusals: readonly Refusal[]) {
		super(`registration refused: ${name}: ${refusals.map((r) => `${r.field} ${r.message}`).join("; ")}`);
		this.name = "RegistrationRefused";
		this.refusals = refusals;
	}
}

const isPresent = (value: unknown): boolean =>
	value !== undefined && value !== null && !(typeof value === "object" && Object.keys(value).length === 0);

function semanticRefusals(spec: Spec): Refusal[] {
	const refusals: Refusal[] = [];

	if (spec.effect === "write" && !isPresent(spec.inverse)) {
		refusals.push({ code: "inverse_required", field: "inverse", message: "write 必须给出逆元" });
	}
	if (spec.effect === "irreversible" && !isPresent(spec.intent)) {
		refusals.push({ code: "intent_required", field: "intent", message: "irreversible 必须先声明 intent" });
	}
	if (spec.effect === "irreversible" && isPresent(spec.inverse)) {
		refusals.push({ code: "inverse_forbidden", field: "inverse", message: "不可逆的能力不能假装有逆元" });
	}
	if (!isPresent(spec.assert)) {
		refusals.push({ code: "assert_required", field: "assert", message: "撤销后要重算什么，必须声明" });
	}
	if (Object.values(spec.budget).every((limit) => limit === undefined)) {
		refusals.push({ code: "budget_required", field: "budget", message: "预算至少给一项，缺省不是无限" });
	}

	return refusals;
}

export interface Registry {
	register(spec: unknown): Registered;
	get(name: string, version: string): Registered | undefined;
	versions(name: string): readonly string[];
}

/** 多版本共存：旧记录用旧版本重放，新记录用新版本。 */
export function createRegistry(): Registry {
	const table = new Map<string, Registered>();
	const byName = new Map<string, Set<string>>();
	const key = (name: string, version: string): string => `${name}@${version}`;

	return {
		register(spec: unknown): Registered {
			const result = contractValidator.validate(spec);
			const name = typeof spec === "object" && spec !== null && "name" in spec ? String(spec.name) : "<unnamed>";
			if (!result.ok) {
				throw new RegistrationRefused(name, result.errors.map(toRefusal));
			}

			const refusals = semanticRefusals(result.value);
			if (refusals.length > 0) {
				throw new RegistrationRefused(result.value.name, refusals);
			}

			const registered: Registered = Object.freeze({
				name: result.value.name,
				version: result.value.version,
				effect: result.value.effect as Effect,
				spec: Object.freeze(result.value),
			});

			const id = key(registered.name, registered.version);
			if (table.has(id)) {
				throw new RegistrationRefused(registered.name, [
					{ code: "duplicate", field: "version", message: `${id} 已注册；改实现要升版本` },
				]);
			}

			table.set(id, registered);
			const versions = byName.get(registered.name) ?? new Set<string>();
			versions.add(registered.version);
			byName.set(registered.name, versions);
			return registered;
		},

		get(name: string, version: string): Registered | undefined {
			return table.get(key(name, version));
		},

		versions(name: string): readonly string[] {
			return Object.freeze([...(byName.get(name) ?? [])].sort());
		},
	};
}

function toRefusal(error: ValidationError): Refusal {
	return {
		code: `schema_${error.keyword}`,
		field: error.path === "" ? "<root>" : error.path,
		message: error.message,
	};
}

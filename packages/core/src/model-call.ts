// 第一个模型调用：读 message 文件 → 从 api_keys 块取 key → 按厂商形状发出去 → 拿回文本。
//
// 请求形状由厂商 shim 决定（catalog.ts 里的一行数据），因此这里没有 if (vendor === ...)。
// 加一家厂商不需要改这个文件；这是本项目要守住的分界。
//
// 仍然是 core 里注册过的能力：副作用写死 irreversible（发出去收不回），
// 预算写死 calls: 1（一次调用一次账）。假装可逆比承认不可逆危险得多。

import { readFileSync } from "node:fs";
import { findVendor, type Vendor } from "./catalog.ts";
import type { ContractSpec } from "./contract.ts";
import { wireOf, type WireReply } from "./wire/index.ts";

export const MODEL_CALL_CONTRACT: ContractSpec = {
	name: "model.call",
	version: "1",
	effect: "irreversible",
	intent: { act: "send-message-to-provider", exits: ["message", "api-key"] },
	assert: { record: ["vendor", "wire", "model", "usage"] },
	budget: { calls: 1 },
	permission: { action: "model:call" },
};

export class MessageUnreadable extends Error {
	constructor(path: string, reason: string) {
		super(`读不到 message 文件 ${path}：${reason}`);
		this.name = "MessageUnreadable";
	}
}

export class VendorUnknown extends Error {
	readonly vendor: string;

	constructor(vendor: string, known: readonly string[]) {
		super(`没有这个厂商：${vendor}。已注册：${known.join(", ")}`);
		this.name = "VendorUnknown";
		this.vendor = vendor;
	}
}

export class ModelRequired extends Error {
	constructor(vendor: string, hints: readonly string[]) {
		const hint = hints.length === 0 ? "该厂商没有默认模型提示" : `常见的：${hints.join(", ")}`;
		super(`${vendor} 没指定模型（${hint}）。用 --model 指定，或在 seal 时记下。`);
		this.name = "ModelRequired";
	}
}

export interface ModelReply extends WireReply {
	readonly vendor: string;
	readonly wire: string;
}

export function readMessage(path: string): string {
	let text: string;
	try {
		text = readFileSync(path, "utf8");
	} catch (error) {
		throw new MessageUnreadable(path, error instanceof Error ? error.message : String(error));
	}
	if (text.trim() === "") throw new MessageUnreadable(path, "文件是空的");
	return text;
}

export function resolveVendor(id: string, known: readonly string[]): Vendor {
	const vendor = findVendor(id);
	if (vendor === undefined) throw new VendorUnknown(id, known);
	return vendor;
}

export interface CallModelInput {
	readonly vendor: Vendor;
	readonly apiKey: string;
	readonly modelId?: string;
	readonly message: string;
	readonly system?: string;
	readonly maxTokens?: number;
	readonly baseUrl?: string;
	readonly timeoutMs?: number;
}

export async function callModel(input: CallModelInput): Promise<ModelReply> {
	const modelId = input.modelId ?? input.vendor.defaultModel;
	if (modelId === undefined) throw new ModelRequired(input.vendor.id, input.vendor.hints ?? []);

	const wire = wireOf(input.vendor.wire);
	const reply = await wire.send({
		baseUrl: input.baseUrl ?? input.vendor.baseUrl,
		apiKey: input.apiKey,
		model: modelId,
		prompt: input.message,
		system: input.system,
		maxTokens: input.maxTokens,
		timeoutMs: input.timeoutMs,
		quirks: input.vendor.quirks,
	});

	return { ...reply, vendor: input.vendor.id, wire: wire.id };
}

// 第一个模型调用：读 message 文件 → PI 从 api_keys 块取 key → 发出去 → 拿回文本。
//
// 这里的代码之所以这么短，是因为请求、鉴权、重试、计费都在 pi-ai 里：
// models.complete() 自己去 CredentialStore 要 key（await store.read(provider)），
// 自己拼 wire 协议，自己算 usage。我们只提供存储，不提供协议。
//
// 仍然是 core 里注册过的能力：副作用写死 irreversible（发出去收不回），
// 预算写死 calls: 1（一次调用一次账）。假装可逆比承认不可逆危险得多。

import { contentText, type Api, type CredentialStore, type Model } from "@earendil-works/pi-ai";
import { builtinModels } from "@earendil-works/pi-ai/providers/all";
import { readFileSync } from "node:fs";
import type { ContractSpec } from "./contract.ts";

export const MODEL_CALL_CONTRACT: ContractSpec = {
	name: "model.call",
	version: "1",
	effect: "irreversible",
	intent: { act: "send-message-to-provider", exits: ["message", "api-key"] },
	assert: { record: ["provider", "model", "status", "usage"] },
	budget: { calls: 1 },
	permission: { action: "model:call" },
};

export class MessageUnreadable extends Error {
	constructor(path: string, reason: string) {
		super(`读不到 message 文件 ${path}：${reason}`);
		this.name = "MessageUnreadable";
	}
}

export class ModelUnavailable extends Error {
	readonly provider: string;
	readonly known: readonly string[];

	constructor(provider: string, modelId: string, known: readonly string[]) {
		const hint = known.length === 0 ? "这个 provider 没有可用模型" : `可用：${known.slice(0, 8).join(", ")}`;
		super(`找不到模型 ${provider}/${modelId}（${hint}）`);
		this.name = "ModelUnavailable";
		this.provider = provider;
		this.known = known;
	}
}

export class ProviderFailed extends Error {
	readonly stopReason: string;

	constructor(message: string, stopReason: string) {
		super(message);
		this.name = "ProviderFailed";
		this.stopReason = stopReason;
	}
}

export interface ModelReply {
	readonly provider: string;
	readonly model: string;
	readonly text: string;
	readonly usage: unknown;
	readonly stopReason: string;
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

export interface CallModelInput {
	readonly provider: string;
	readonly modelId: string;
	readonly message: string;
	/** 覆盖模型自带的端点：本地服务、代理、或 api_keys 块里记的 base_url。 */
	readonly baseUrl?: string;
	readonly timeoutMs?: number;
}

export async function callModel(credentials: CredentialStore, input: CallModelInput): Promise<ModelReply> {
	const models = builtinModels({ credentials });
	const found: Model<Api> | undefined = models.getModel(input.provider, input.modelId);
	if (found === undefined) {
		throw new ModelUnavailable(
			input.provider,
			input.modelId,
			models.getModels(input.provider).map((model) => model.id),
		);
	}

	const model: Model<Api> = input.baseUrl === undefined ? found : { ...found, baseUrl: input.baseUrl };
	const reply = await models.complete(model, {
		messages: [{ role: "user", content: input.message, timestamp: Date.now() }],
	});

	if (reply.stopReason === "error") {
		throw new ProviderFailed(reply.errorMessage ?? "provider 报错，没有给出原因", reply.stopReason);
	}

	return {
		provider: reply.provider,
		model: reply.model,
		text: contentText(reply.content),
		usage: reply.usage,
		stopReason: reply.stopReason,
	};
}

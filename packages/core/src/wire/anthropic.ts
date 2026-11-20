// Anthropic messages。和 OpenAI 形状的差别比想象中大：
//   - 鉴权是 x-api-key，不是 Authorization
//   - max_tokens 必填（不是可选项）
//   - system 是顶层字段，不是 messages 里的一条
//   - 回答是 content[] 块数组，文本在 type:"text" 的块里
// Kimi 等厂商也开了这个形状的兼容端点，所以它值得单独一份实现。

import { asArray, asNumber, asRecord, asString, joinUrl, postJson } from "./http.ts";
import type { StopReason, Usage, Wire, WireReply } from "./types.ts";

const ANTHROPIC_VERSION = "2023-06-01";
const DEFAULT_MAX_TOKENS = 4096;

const STOP: Record<string, StopReason> = {
	end_turn: "stop",
	stop_sequence: "stop",
	max_tokens: "length",
	tool_use: "tool_use",
	refusal: "refusal",
	pause_turn: "other",
};

export const anthropicMessages: Wire = {
	id: "anthropic-messages",

	async send(request): Promise<WireReply> {
		const url = joinUrl(request.baseUrl, "/v1/messages");
		const body = {
			model: request.model,
			max_tokens: request.maxTokens ?? DEFAULT_MAX_TOKENS,
			...(request.system === undefined ? {} : { system: request.system }),
			messages: [{ role: "user", content: request.prompt }],
			stream: false,
		};
		const headers: Record<string, string> =
			request.quirks?.anthropicAuth === "bearer"
				? { authorization: `Bearer ${request.apiKey}`, "anthropic-version": ANTHROPIC_VERSION }
				: { "x-api-key": request.apiKey, "anthropic-version": ANTHROPIC_VERSION };

		const response = await postJson(url, request, headers, body);
		const payload = asRecord(response.body);
		const usage = asRecord(payload?.usage);
		const input = asNumber(usage?.input_tokens);
		const output = asNumber(usage?.output_tokens);

		return {
			text: textOf(payload?.content),
			model: asString(payload?.model) ?? request.model,
			stopReason: STOP[asString(payload?.stop_reason) ?? ""] ?? "other",
			usage: {
				input,
				output,
				total: input + output,
				cacheRead: asNumber(usage?.cache_read_input_tokens),
			},
			raw: response.body,
		};
	},
};

function textOf(content: unknown): string {
	// 只取 text 块。thinking 是模型的草稿，不该混进回答。
	return asArray(content)
		.map((item) => {
			const block = asRecord(item);
			return asString(block?.type) === "text" ? (asString(block?.text) ?? "") : "";
		})
		.join("");
}

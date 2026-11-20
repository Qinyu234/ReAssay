// OpenAI chat completions：事实标准。DeepSeek、Kimi、Qwen、OpenRouter、硅基流动、Groq、
// Together、Mistral、xAI、智谱、火山……都照这个形状说话，差别只在几个开关。

import {
	asArray,
	asNumber,
	asRecord,
	asString,
	joinUrl,
	postJson,
} from "./http.ts";
import type { StopReason, Usage, Wire, WireReply } from "./types.ts";

const FINISH: Record<string, StopReason> = {
	stop: "stop",
	end_turn: "stop",
	length: "length",
	max_tokens: "length",
	tool_calls: "tool_use",
	function_call: "tool_use",
	content_filter: "refusal",
	refusal: "refusal",
};

export const openAIChat: Wire = {
	id: "openai-chat",

	async send(request): Promise<WireReply> {
		const url = joinUrl(request.baseUrl, "/chat/completions");
		const tokenField = request.quirks?.maxTokensField ?? "max_tokens";
		const body = {
			model: request.model,
			messages: [
				...(request.system === undefined ? [] : [{ role: "system", content: request.system }]),
				{ role: "user", content: request.prompt },
			],
			stream: false,
			...(request.maxTokens === undefined ? {} : { [tokenField]: request.maxTokens }),
		};

		const response = await postJson(
			url,
			request,
			{ authorization: `Bearer ${request.apiKey}` },
			body,
		);
		const payload = asRecord(response.body);
		const choice = asRecord(asArray(payload?.choices)[0]);
		const message = asRecord(choice?.message);

		return {
			text: textOf(message?.content),
			model: asString(payload?.model) ?? request.model,
			stopReason: FINISH[asString(choice?.finish_reason) ?? ""] ?? "other",
			usage: usageOf(payload, choice, request.quirks?.usageInChoice === true),
			raw: response.body,
		};
	},
};

/** content 可能是字符串，也可能是内容块数组（部分厂商这样回）。 */
function textOf(content: unknown): string {
	const direct = asString(content);
	if (direct !== undefined) return direct;
	return asArray(content)
		.map((block) => asString(asRecord(block)?.text) ?? "")
		.join("");
}

function usageOf(
	payload: Record<string, unknown> | undefined,
	choice: Record<string, unknown> | undefined,
	usageInChoice: boolean,
): Usage {
	const source = asRecord(payload?.usage) ?? (usageInChoice ? asRecord(choice?.usage) : undefined);
	const input = asNumber(source?.prompt_tokens);
	const output = asNumber(source?.completion_tokens);
	const details = asRecord(source?.prompt_tokens_details);
	const cacheRead =
		asNumber(details?.cached_tokens) ||
		asNumber(source?.prompt_cache_hit_tokens) ||
		asNumber(source?.cached_tokens);
	return {
		input,
		output,
		total: asNumber(source?.total_tokens) || input + output,
		cacheRead,
	};
}

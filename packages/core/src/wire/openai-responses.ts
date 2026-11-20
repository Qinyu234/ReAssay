// OpenAI responses：OpenAI 自己的新接口形状。输入是 input[]，输出是 output[]，
// 文本埋在 output[].content[].output_text 里——和 chat completions 像但不是同一个东西。

import { asArray, asNumber, asRecord, asString, joinUrl, postJson } from "./http.ts";
import type { StopReason, Usage, Wire, WireReply } from "./types.ts";

const INCOMPLETE: Record<string, StopReason> = {
	max_output_tokens: "length",
	content_filter: "refusal",
};

export const openAIResponses: Wire = {
	id: "openai-responses",

	async send(request): Promise<WireReply> {
		const url = joinUrl(request.baseUrl, "/responses");
		const body = {
			model: request.model,
			...(request.system === undefined ? {} : { instructions: request.system }),
			input: [
				{
					role: "user",
					content: [{ type: "input_text", text: request.prompt }],
				},
			],
			store: false,
			...(request.maxTokens === undefined ? {} : { max_output_tokens: request.maxTokens }),
		};

		const response = await postJson(url, request, { authorization: `Bearer ${request.apiKey}` }, body);
		const payload = asRecord(response.body);

		return {
			text: textOf(payload),
			model: asString(payload?.model) ?? request.model,
			stopReason: stopReasonOf(payload),
			usage: usageOf(payload),
			raw: response.body,
		};
	},
};

function textOf(payload: Record<string, unknown> | undefined): string {
	const direct = asString(payload?.output_text);
	if (direct !== undefined) return direct;

	let text = "";
	for (const item of asArray(payload?.output)) {
		const output = asRecord(item);
		if (asString(output?.type) !== "message") continue;
		for (const part of asArray(output?.content)) {
			const block = asRecord(part);
			if (asString(block?.type) === "output_text") text += asString(block?.text) ?? "";
		}
	}
	return text;
}

function stopReasonOf(payload: Record<string, unknown> | undefined): StopReason {
	const status = asString(payload?.status);
	if (status === "incomplete") {
		return INCOMPLETE[asString(asRecord(payload?.incomplete_details)?.reason) ?? ""] ?? "other";
	}
	if (status === "failed") return "error";
	const reason = asString(payload?.stop_reason);
	return reason === undefined ? "stop" : (INCOMPLETE[reason] ?? (reason === "end_turn" ? "stop" : "other"));
}

function usageOf(payload: Record<string, unknown> | undefined): Usage {
	const source = asRecord(payload?.usage);
	const input = asNumber(source?.input_tokens);
	const output = asNumber(source?.output_tokens);
	return {
		input,
		output,
		total: asNumber(source?.total_tokens) || input + output,
		cacheRead: asNumber(asRecord(source?.input_tokens_details)?.cached_tokens),
	};
}

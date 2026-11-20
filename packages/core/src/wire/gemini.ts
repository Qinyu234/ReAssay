// Google Gemini (generative language API)。第三个真正不同的形状：
//   - 模型在 URL 里（/models/{model}:generateContent），不在 body 里
//   - 文本在 contents[].parts[] 里，role 只有 user / model
//   - 密钥用 x-goog-api-key 头（不放 ?key=，否则密钥会进 URL、进代理日志）
//   - max tokens 藏在 generationConfig.maxOutputTokens

import { asArray, asNumber, asRecord, asString, joinUrl, postJson } from "./http.ts";
import type { StopReason, Usage, Wire, WireReply } from "./types.ts";

const FINISH: Record<string, StopReason> = {
	STOP: "stop",
	MAX_TOKENS: "length",
	SAFETY: "refusal",
	RECITATION: "refusal",
	PROHIBITED_CONTENT: "refusal",
	BLOCKLIST: "refusal",
	SPII: "refusal",
	OTHER: "other",
	MALFORMED_FUNCTION_CALL: "error",
};

export const gemini: Wire = {
	id: "gemini",

	async send(request): Promise<WireReply> {
		const url = joinUrl(
			request.baseUrl,
			`/models/${encodeURIComponent(request.model)}:generateContent`,
		);
		const body = {
			...(request.system === undefined
				? {}
				: { systemInstruction: { parts: [{ text: request.system }] } }),
			contents: [{ role: "user", parts: [{ text: request.prompt }] }],
			...(request.maxTokens === undefined
				? {}
				: { generationConfig: { maxOutputTokens: request.maxTokens } }),
		};

		const response = await postJson(url, request, { "x-goog-api-key": request.apiKey }, body);
		const payload = asRecord(response.body);
		const candidate = asRecord(asArray(payload?.candidates)[0]);
		const meta = asRecord(payload?.usageMetadata);
		const input = asNumber(meta?.promptTokenCount);
		const output = asNumber(meta?.candidatesTokenCount) + asNumber(meta?.thoughtsTokenCount);

		return {
			text: textOf(candidate?.content),
			model: asString(payload?.modelVersion) ?? request.model,
			stopReason: FINISH[asString(candidate?.finishReason) ?? ""] ?? "other",
			usage: {
				input,
				output,
				total: asNumber(meta?.totalTokenCount) || input + output,
				cacheRead: asNumber(meta?.cachedContentTokenCount),
			},
			raw: response.body,
		};
	},
};

function textOf(content: unknown): string {
	// parts 里可能有 thought 段（thinking）。非 thought 的 text 才是回答。
	return asArray(asRecord(content)?.parts)
		.map((part) => {
			const block = asRecord(part);
			if (block?.thought === true) return "";
			return asString(block?.text) ?? "";
		})
		.join("");
}

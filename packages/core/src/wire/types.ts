// 协议（wire）不是厂商。
//
// 厂商是数据，协议是代码。现实里真正不同的请求形状只有四种：
//   openai-chat        POST /chat/completions   —— 几百家「兼容 OpenAI」都是这个
//   openai-responses   POST /responses          —— OpenAI 自己的新接口
//   anthropic-messages POST /v1/messages        —— Anthropic，以及 Kimi 等推出的兼容端点
//   gemini             POST /models/{m}:generateContent
// 所以「每家做个 shim」不是每家写一个客户端，而是每家写一行数据 + 协议里留一个 quirk 开关。

export type StopReason = "stop" | "length" | "tool_use" | "refusal" | "other" | "error";

export interface Usage {
	readonly input: number;
	readonly output: number;
	readonly total: number;
	/** 命中缓存的输入 token；没报就是 0。 */
	readonly cacheRead: number;
}

export interface WireQuirks {
	/** OpenAI 已弃用 max_tokens，但多数兼容厂商只认它。 */
	readonly maxTokensField?: "max_tokens" | "max_completion_tokens";
	/** Anthropic 兼容端点里，有的要 x-api-key，有的要 Authorization: Bearer。 */
	readonly anthropicAuth?: "x-api-key" | "bearer";
	/** 少数厂商把 usage 放在 choice 里而不是顶层（Moonshot 老行为）。 */
	readonly usageInChoice?: boolean;
}

export interface WireRequest {
	readonly baseUrl: string;
	readonly apiKey: string;
	readonly model: string;
	readonly prompt: string;
	readonly system?: string;
	readonly maxTokens?: number;
	readonly timeoutMs?: number;
	readonly fetchImpl?: typeof fetch;
	readonly quirks?: WireQuirks;
}

export interface WireReply {
	readonly text: string;
	readonly model: string;
	readonly stopReason: StopReason;
	readonly usage: Usage;
	/** 原样保留的响应体，留作记录与排错。 */
	readonly raw: unknown;
}

export interface Wire {
	readonly id: string;
	send(request: WireRequest): Promise<WireReply>;
}

// 厂商 shim：全部是数据，没有一行逻辑。
//
// 一家厂商 = 一个 wire 形状 + 一个 baseUrl + 一个环境变量名（只作提示）+ 一份模型提示。
// 新增厂商 = 加一条记录。新增一种「形状」才需要写代码——这是刻意的分工：
// 形状是协议事实（少、稳定），厂商是商业事实（多、变动）。
//
// 模型提示（hints）只是帮人少查一次文档，不作校验：任何 id 都会原样发出去。
// 硬校验模型列表的代价是「新模型上线那天你就用不了」，那比拼错模型名更糟。

import type { WireId, WireQuirks } from "./wire/index.ts";
export interface Vendor {
	readonly id: string;
	readonly name: string;
	readonly wire: WireId;
	readonly baseUrl: string;
	/** 环境变量名：只用于提示「该封哪把 key」，运行时不读它。 */
	readonly env: readonly string[];
	readonly defaultModel?: string;
	readonly hints?: readonly string[];
	readonly quirks?: WireQuirks;
}

export const VENDORS: readonly Vendor[] = [
	// —— 国内 ——
	{
		id: "deepseek",
		name: "DeepSeek",
		wire: "openai-chat",
		baseUrl: "https://api.deepseek.com",
		env: ["DEEPSEEK_API_KEY"],
		defaultModel: "deepseek-flash",
		hints: ["deepseek-flash", "deepseek-v4-pro"],
		quirks: { maxTokensField: "max_tokens" },
	},
	{
		id: "moonshot",
		name: "Moonshot / Kimi（国内）",
		wire: "openai-chat",
		baseUrl: "https://api.moonshot.cn/v1",
		env: ["MOONSHOT_API_KEY"],
		hints: ["kimi-k2.6", "kimi-k3", "kimi-k3.1-pro"],
		// Moonshot 老接口把 usage 放在 choice 里。
		quirks: { usageInChoice: true },
	},
	{
		id: "moonshot-global",
		name: "Moonshot / Kimi（国际）",
		wire: "openai-chat",
		baseUrl: "https://api.moonshot.ai/v1",
		env: ["MOONSHOT_API_KEY"],
		hints: ["kimi-k2.6", "kimi-k3"],
	},
	{
		id: "kimi-coding",
		name: "Kimi For Coding（订阅端点）",
		wire: "openai-chat",
		baseUrl: "https://api.kimi.com/coding/v1",
		env: ["KIMI_API_KEY"],
	},
	{
		id: "qwen",
		name: "通义千问 / DashScope（国内）",
		wire: "openai-chat",
		baseUrl: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		env: ["DASHSCOPE_API_KEY"],
		hints: ["qwen3-max", "qwen3-coder-plus", "qwq-plus"],
	},
	{
		id: "qwen-intl",
		name: "通义千问 / DashScope（国际）",
		wire: "openai-chat",
		baseUrl: "https://dashscope-intl.aliyuncs.com/compatible-mode/v1",
		env: ["DASHSCOPE_API_KEY"],
		hints: ["qwen3-max", "qwen3-coder-plus"],
	},
	{
		id: "zhipu",
		name: "智谱 GLM",
		wire: "openai-chat",
		baseUrl: "https://open.bigmodel.cn/api/paas/v4",
		env: ["ZHIPU_API_KEY"],
		hints: ["glm-5", "glm-4.6"],
	},
	{
		id: "volcengine",
		name: "火山方舟 / 豆包",
		wire: "openai-chat",
		baseUrl: "https://ark.cn-beijing.volces.com/api/v3",
		env: ["ARK_API_KEY"],
	},

	// —— 国外 ——
	{
		id: "openai",
		name: "OpenAI",
		wire: "openai-responses",
		baseUrl: "https://api.openai.com/v1",
		env: ["OPENAI_API_KEY"],
		hints: ["gpt-4.1", "gpt-4.1-mini", "gpt-5"],
	},
	{
		id: "anthropic",
		name: "Anthropic",
		wire: "anthropic-messages",
		baseUrl: "https://api.anthropic.com",
		env: ["ANTHROPIC_API_KEY"],
		defaultModel: "claude-haiku-4-5",
		hints: ["claude-haiku-4-5", "claude-fable-5", "claude-sonnet-4-5"],
	},
	{
		id: "google",
		name: "Google Gemini",
		wire: "gemini",
		baseUrl: "https://generativelanguage.googleapis.com/v1beta",
		env: ["GEMINI_API_KEY"],
		defaultModel: "gemini-2.5-flash",
		hints: ["gemini-2.5-flash", "gemini-2.5-pro"],
	},
	{
		id: "xai",
		name: "xAI",
		wire: "openai-chat",
		baseUrl: "https://api.x.ai/v1",
		env: ["XAI_API_KEY"],
		hints: ["grok-4.7", "grok-4.6"],
	},
	{
		id: "mistral",
		name: "Mistral",
		wire: "openai-chat",
		baseUrl: "https://api.mistral.ai/v1",
		env: ["MISTRAL_API_KEY"],
		hints: ["devstral-latest", "codestral-latest"],
	},

	// —— 服务商 / 聚合 ——
	{
		id: "openrouter",
		name: "OpenRouter",
		wire: "openai-chat",
		baseUrl: "https://openrouter.ai/api/v1",
		env: ["OPENROUTER_API_KEY"],
		hints: ["anthropic/claude-fable-5", "openai/gpt-4.1", "deepseek/deepseek-flash"],
	},
	{
		// OpenRouter 同时提供 Anthropic 形状：base 要去掉 /v1，因为它自己会拼 /v1/messages。
		id: "openrouter-anthropic",
		name: "OpenRouter（Anthropic 形状）",
		wire: "anthropic-messages",
		baseUrl: "https://openrouter.ai/api",
		env: ["OPENROUTER_API_KEY"],
		hints: ["anthropic/claude-fable-5"],
		quirks: { anthropicAuth: "bearer" },
	},
	{
		id: "siliconflow",
		name: "硅基流动",
		wire: "openai-chat",
		baseUrl: "https://api.siliconflow.cn/v1",
		env: ["SILICONFLOW_API_KEY"],
	},
	{
		id: "groq",
		name: "Groq",
		wire: "openai-chat",
		baseUrl: "https://api.groq.com/openai/v1",
		env: ["GROQ_API_KEY"],
		hints: ["openai/gpt-oss-120b", "qwen/qwen3.6-27b"],
	},
	{
		id: "together",
		name: "Together AI",
		wire: "openai-chat",
		baseUrl: "https://api.together.xyz/v1",
		env: ["TOGETHER_API_KEY"],
		hints: ["deepseek-ai/DeepSeek-V4-Pro-0813", "moonshotai/Kimi-K3"],
	},
	{
		id: "cerebras",
		name: "Cerebras",
		wire: "openai-chat",
		baseUrl: "https://api.cerebras.ai/v1",
		env: ["CEREBRAS_API_KEY"],
	},
];

export function findVendor(id: string): Vendor | undefined {
	return VENDORS.find((vendor) => vendor.id === id);
}

export function vendorIds(): readonly string[] {
	return VENDORS.map((vendor) => vendor.id);
}

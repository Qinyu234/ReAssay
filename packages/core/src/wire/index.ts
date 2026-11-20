// 协议注册表。新增一家厂商不该动这里——只有新增一种「形状」才动这里。

import { anthropicMessages } from "./anthropic.ts";
import { gemini } from "./gemini.ts";
import { openAIChat } from "./openai-chat.ts";
import { openAIResponses } from "./openai-responses.ts";
import type { Wire } from "./types.ts";

export const WIRES = {
	"openai-chat": openAIChat,
	"openai-responses": openAIResponses,
	"anthropic-messages": anthropicMessages,
	gemini,
} as const satisfies Record<string, Wire>;

export type WireId = keyof typeof WIRES;

export function wireOf(id: WireId): Wire {
	return WIRES[id];
}

export * from "./types.ts";
export { HttpRefused } from "./http.ts";

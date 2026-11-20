// 四个协议共用的 HTTP 层：超时、错误体截断、密钥擦除。
//
// 密钥擦除是最后一刀而不是唯一一刀：请求头里带密钥，任何回显头部/查询串的
// 错误信息都可能在报错里把密钥吐出来。既然一定会打印错误，就在这里先擦。

import type { WireRequest } from "./types.ts";

const BODY_SNIPPET = 400;
const DEFAULT_TIMEOUT_MS = 120_000;

export class HttpRefused extends Error {
	readonly status: number;
	readonly body: string;

	constructor(url: string, status: number, body: string) {
		super(`${url} 返回 ${status}：${body}`);
		this.name = "HttpRefused";
		this.status = status;
		this.body = body;
	}
}

export function scrub(text: string, secret: string): string {
	if (secret.length === 0) return text;
	return text.split(secret).join("***");
}

export interface JsonResponse {
	readonly status: number;
	readonly body: unknown;
}

export async function postJson(
	url: string,
	request: WireRequest,
	headers: Record<string, string>,
	body: unknown,
): Promise<JsonResponse> {
	const doFetch = request.fetchImpl ?? fetch;
	const signal = AbortSignal.timeout(request.timeoutMs ?? DEFAULT_TIMEOUT_MS);

	let response: Response;
	try {
		response = await doFetch(url, {
			method: "POST",
			headers: { "content-type": "application/json", ...headers },
			body: JSON.stringify(body),
			signal,
		});
	} catch (error) {
		throw new Error(`${url} 请求失败：${scrub(describe(error), request.apiKey)}`);
	}

	const text = await response.text();
	if (!response.ok) {
		throw new HttpRefused(url, response.status, scrub(text, request.apiKey).slice(0, BODY_SNIPPET));
	}

	try {
		return { status: response.status, body: JSON.parse(text) as unknown };
	} catch {
		throw new HttpRefused(url, response.status, `不是 JSON：${scrub(text, request.apiKey).slice(0, BODY_SNIPPET)}`);
	}
}

function describe(error: unknown): string {
	if (error instanceof Error) {
		if (error.name === "TimeoutError") return "超时";
		const cause = (error as { cause?: { code?: string } }).cause;
		return cause?.code === undefined ? `${error.name}: ${error.message}` : `${error.name}: ${cause.code}`;
	}
	return String(error);
}

export function asRecord(value: unknown): Record<string, unknown> | undefined {
	return typeof value === "object" && value !== null && !Array.isArray(value)
		? (value as Record<string, unknown>)
		: undefined;
}

export function asArray(value: unknown): readonly unknown[] {
	return Array.isArray(value) ? value : [];
}

export function asString(value: unknown): string | undefined {
	return typeof value === "string" ? value : undefined;
}

export function asNumber(value: unknown): number {
	return typeof value === "number" && Number.isFinite(value) ? value : 0;
}

export function joinUrl(base: string, path: string): string {
	return `${base.replace(/\/+$/, "")}${path}`;
}

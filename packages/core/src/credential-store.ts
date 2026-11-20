// CredentialStore 的契约。形状抄袭 PI（@earendil-works/pi-ai 的 auth/types.ts），
// 但我们自己写一份：类型是我们的，实现是我们的，换掉 PI 不用改这里。

/** 当前只有 API key。OAuth 是以后的事，先不给它留半成品的位置。 */
export interface ApiKeyCredential {
	readonly type: "api_key";
	readonly key?: string;
}

export type Credential = ApiKeyCredential;

/** 枚举用：只说有什么，不说是什么。 */
export interface CredentialInfo {
	readonly providerId: string;
	readonly type: Credential["type"];
}

export interface AuthOperationOptions {
	readonly signal?: AbortSignal;
}

/**
 * 应用自有的凭据存储，按 provider 一个条目。
 *
 * read   缺条目返回 undefined，不抛（抛只留给存储本身坏了）
 * list   不解密、不执行任何命令
 * modify 唯一的写路径，按 provider 串行；回调看得到当前值
 * delete 与 modify 同样串行
 */
export interface CredentialStore {
	read(providerId: string, options?: AuthOperationOptions): Promise<Credential | undefined>;
	list(options?: AuthOperationOptions): Promise<readonly CredentialInfo[]>;
	modify(
		providerId: string,
		fn: (current: Credential | undefined) => Promise<Credential | undefined>,
		options?: AuthOperationOptions,
	): Promise<Credential | undefined>;
	delete(providerId: string, options?: AuthOperationOptions): Promise<void>;
}

// api_keys 块：磁盘上只有 ECC 密文，内存里才有一瞬间的明文。
//
// 接口照抄 PI 的 CredentialStore（read / list / modify / delete），因为那四个方法
// 是这类存储的好契约：缺条目返回 undefined 而不是抛、枚举不解密、只有一个写路径、
// 写入按 provider 串行。抄契约，不抄实现。

import { mkdirSync, readFileSync, renameSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";
import type { KeyObject } from "node:crypto";
import type { AuthOperationOptions, Credential, CredentialInfo, CredentialStore } from "./credential-store.ts";
import { compile, map, obj, opt, str, type Static } from "@earendil-works/pi-schema";
import { open, seal, Sealed, identityFromPem } from "./secrets.ts";

export const ApiKeyEntry = obj({
	/** 默认用哪个模型；调用时也能覆盖。 */
	model: opt(str({ minLength: 1 })),
	/** 非内置端点（本地服务、代理）时给；内置 provider 留空，走 PI 的目录。 */
	base_url: opt(str({ minLength: 1 })),
	sealed: Sealed,
});
export type ApiKeyEntry = Static<typeof ApiKeyEntry>;

export const ApiKeysFile = obj({ api_keys: map(ApiKeyEntry) });
export type ApiKeysFile = Static<typeof ApiKeysFile>;

const fileValidator = compile(ApiKeysFile);

export class ApiKeysInvalid extends Error {
	readonly problems: readonly string[];

	constructor(source: string, problems: readonly string[]) {
		super(`${source} 不是合法的 api_keys 块：\n  ${problems.join("\n  ")}`);
		this.name = "ApiKeysInvalid";
		this.problems = problems;
	}
}

export class SecretUnusable extends Error {
	constructor(reason: string) {
		super(`这个 key 不能用来发请求：${reason}`);
		this.name = "SecretUnusable";
	}
}

export function parseApiKeys(text: string, source = "<memory>"): ApiKeysFile {
	let raw: unknown;
	try {
		raw = JSON.parse(text);
	} catch (error) {
		throw new ApiKeysInvalid(source, [error instanceof Error ? error.message : String(error)]);
	}

	const result = fileValidator.validate(raw);
	if (!result.ok) {
		throw new ApiKeysInvalid(
			source,
			result.errors.map((e) => `${e.path === "" ? "<root>" : e.path}: ${e.message}`),
		);
	}
	return result.value;
}

/**
 * 密钥要进 HTTP 头，而头只收 Latin-1。带中文或换行的密钥不是「可能出错」，
 * 是必然在请求那一层炸掉，且炸出来的是无关报错。在封的时候就说清楚。
 */
function assertUsableSecret(secret: string): void {
	if (secret.length === 0) throw new SecretUnusable("是空的");
	if (/\s/.test(secret)) throw new SecretUnusable("含空白或换行（粘贴时带了尾巴？）");
	if (!/^[\x21-\x7e]+$/.test(secret)) throw new SecretUnusable("含非 ASCII 字符，HTTP 头放不下");
}

/** 任何可能被打印的东西都先过这里。前 3 后 4 够认出是哪把，不够复原。 */
export function redact(secret: string): string {
	if (secret.length <= 12) return "***";
	return `${secret.slice(0, 3)}…${secret.slice(-4)}`;
}

export interface SealedStoreOptions {
	readonly keysPath: string;
	readonly identityPath: string;
}

export interface SealedStore extends CredentialStore {
	/** 已知的 provider（不解密）。 */
	providers(): readonly string[];
	entry(providerId: string): ApiKeyEntry | undefined;
	/** 唯一的写入入口：先校验形状，再封，再原子落盘。 */
	sealCredential(providerId: string, credential: Credential, meta?: { model?: string; baseUrl?: string }): Promise<void>;
}

/**
 * 四个方法：
 *   read   缺条目返回 undefined，不抛
 *   list   只给元数据，绝不触发解密（枚举不该等于解封）
 *   modify 唯一写路径，按 provider 串行（OAuth 刷新靠这个避免双刷）
 *   delete 登出
 * 加解密发生在 read / modify 里，明文只在内存里活一个调用。
 */
export function createSealedStore(options: SealedStoreOptions): SealedStore {
	const { keysPath, identityPath } = options;
	let queue: Promise<unknown> = Promise.resolve();

	const identity = (): KeyObject => {
		// 每次现读：私钥换掉之后不该还拿旧的内存副本签东西。
		return openIdentity(identityPath);
	};

	const load = (): ApiKeysFile => {
		let text: string;
		try {
			text = readFileSync(keysPath, "utf8");
		} catch {
			return { api_keys: {} };
		}
		return parseApiKeys(text, keysPath);
	};

	const save = (file: ApiKeysFile): void => {
		mkdirSync(dirname(keysPath), { recursive: true });
		const tmp = `${keysPath}.${process.pid}.tmp`;
		writeFileSync(tmp, `${JSON.stringify(file, null, "\t")}\n`, { mode: 0o600 });
		renameSync(tmp, keysPath);
	};

	const decode = (providerId: string, entry: ApiKeyEntry | undefined): Credential | undefined => {
		if (entry === undefined) return undefined;
		const plaintext = open(entry.sealed, identity(), providerId);
		return JSON.parse(plaintext) as Credential;
	};

	const encode = (providerId: string, credential: Credential): Sealed =>
		seal(JSON.stringify(credential), identity(), providerId);

	const store: SealedStore = {
		async read(providerId: string, _options?: AuthOperationOptions): Promise<Credential | undefined> {
			return decode(providerId, load().api_keys[providerId]);
		},

		async list(_options?: AuthOperationOptions): Promise<readonly CredentialInfo[]> {
			return Object.keys(load().api_keys)
				.sort()
				.map((providerId) => ({ providerId, type: "api_key" as const }));
		},

		async modify(
			providerId: string,
			fn: (current: Credential | undefined) => Promise<Credential | undefined>,
			_options?: AuthOperationOptions,
		): Promise<Credential | undefined> {
			const task = async (): Promise<Credential | undefined> => {
				const file = load();
				const current = decode(providerId, file.api_keys[providerId]);
				const next = await fn(current);
				if (next === undefined) return current;
				const previous = file.api_keys[providerId];
				save({
					api_keys: {
						...file.api_keys,
						[providerId]: {
							...previous,
							sealed: encode(providerId, next),
						},
					},
				});
				return next;
			};
			const run = queue.then(task, task);
			queue = run.catch(() => undefined);
			return run;
		},

		async delete(providerId: string, _options?: AuthOperationOptions): Promise<void> {
			const task = async (): Promise<void> => {
				const file = load();
				if (file.api_keys[providerId] === undefined) return;
				const rest = { ...file.api_keys };
				delete rest[providerId];
				save({ api_keys: rest });
			};
			const run = queue.then(task, task);
			queue = run.catch(() => undefined);
			await run;
		},

		providers(): readonly string[] {
			return Object.keys(load().api_keys).sort();
		},

		entry(providerId: string): ApiKeyEntry | undefined {
			return load().api_keys[providerId];
		},

		async sealCredential(
			providerId: string,
			credential: Credential,
			meta?: { model?: string; baseUrl?: string },
		): Promise<void> {
			if (credential.type === "api_key" && credential.key !== undefined) {
				assertUsableSecret(credential.key);
			}
			const task = async (): Promise<void> => {
				const file = load();
				const entry: ApiKeyEntry = {
					...(meta?.model === undefined ? {} : { model: meta.model }),
					...(meta?.baseUrl === undefined ? {} : { base_url: meta.baseUrl }),
					sealed: encode(providerId, credential),
				};
				save({ api_keys: { ...file.api_keys, [providerId]: entry } });
			};
			const run = queue.then(task, task);
			queue = run.catch(() => undefined);
			await run;
		},
	};

	return store;
}

function openIdentity(path: string): KeyObject {
	return identityFromPem(readFileSync(path, "utf8"));
}

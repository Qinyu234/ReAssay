#!/usr/bin/env node
// 原型入口。五个动作，没有第六个：
//   identity    造一把私钥（只造一次）
//   seal        把某个厂商的 key 封进 api_keys 块（明文从 stdin 进）
//   list        看封了哪些厂商（不解密）
//   vendors     看注册了哪些厂商、各用哪种请求形状
//   call        读 message 文件，发出去，拿回文本

import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { parseArgs } from "node:util";
import { createSealedStore, redact } from "../api-keys.ts";
import { findVendor, VENDORS } from "../catalog.ts";
import { createRegistry } from "../gate.ts";
import { callModel, MODEL_CALL_CONTRACT, readMessage } from "../model-call.ts";
import { fingerprint, identityFromPem, newIdentity } from "../secrets.ts";

const DEFAULT_IDENTITY = "secrets/identity.pem";
const DEFAULT_KEYS = "secrets/api_keys.json";

const USAGE = `用法:
  node packages/core/src/bin/call.ts identity [--identity ${DEFAULT_IDENTITY}]
  node packages/core/src/bin/call.ts seal --provider <厂商> [--model <模型>] [--base-url <url>] [--key-env 变量名]
  node packages/core/src/bin/call.ts list
  node packages/core/src/bin/call.ts vendors
  node packages/core/src/bin/call.ts call --message <文件> [--provider <厂商>] [--model <模型>] [--system <文本>] [--max-tokens N] [--json]

key 默认从 stdin 读：echo $KEY | node packages/core/src/bin/call.ts seal --provider deepseek
不放在命令行参数里：命令行会进进程表和 shell 历史。`;

function pathsFrom(values: { identity?: string; keys?: string }): { identityPath: string; keysPath: string } {
	return {
		identityPath: resolve(values.identity ?? DEFAULT_IDENTITY),
		keysPath: resolve(values.keys ?? DEFAULT_KEYS),
	};
}

async function main(argv: readonly string[]): Promise<number> {
	const [command, ...rest] = argv;
	if (command === undefined || command === "--help" || command === "-h") {
		console.log(USAGE);
		return command === undefined ? 2 : 0;
	}

	switch (command) {
		case "identity":
			return cmdIdentity(rest);
		case "seal":
			return cmdSeal(rest);
		case "list":
			return cmdList(rest);
		case "vendors":
			return cmdVendors();
		case "call":
			return cmdCall(rest);
		default:
			console.error(`不认识的动作：${command}\n\n${USAGE}`);
			return 2;
	}
}

function cmdIdentity(argv: readonly string[]): number {
	const { values } = parseArgs({ args: argv, options: { identity: { type: "string" } } });
	const path = resolve(values.identity ?? DEFAULT_IDENTITY);

	if (existsSync(path)) {
		// 覆盖私钥等于让所有已封的信封永久打不开。不提供 --force：换私钥是新的一代，不是覆盖。
		const identity = identityFromPem(readFileSync(path, "utf8"));
		console.error(`${path} 已存在（指纹 ${fingerprint(identity)}）。换私钥要显式换路径，旧的密文不会跟着走。`);
		return 1;
	}

	mkdirSync(dirname(path), { recursive: true });
	const pem = newIdentity();
	writeFileSync(path, pem, { mode: 0o600 });
	console.log(path);
	console.log(`指纹 ${fingerprint(identityFromPem(pem))}`);
	return 0;
}

async function cmdSeal(argv: readonly string[]): Promise<number> {
	const { values } = parseArgs({
		args: argv,
		options: {
			provider: { type: "string" },
			model: { type: "string" },
			"base-url": { type: "string" },
			"key-env": { type: "string" },
			identity: { type: "string" },
			keys: { type: "string" },
		},
	});

	const provider = values.provider;
	if (provider === undefined) {
		console.error(`seal 需要 --provider\n\n${USAGE}`);
		return 2;
	}

	const paths = pathsFrom(values);
	if (!existsSync(paths.identityPath)) {
		console.error(`还没有私钥：${paths.identityPath}。先跑 identity。`);
		return 1;
	}

	const raw = values["key-env"] !== undefined ? process.env[values["key-env"]] : await readStdin();
	const secret = (raw ?? "").trim();
	if (secret === "") {
		console.error("没读到 key：stdin 是空的，或环境变量不存在。");
		return 2;
	}

	const store = createSealedStore(paths);
	if (store.entry(provider) !== undefined) {
		// 覆盖需要显式动作：封错 key 会伪装成「调不通」，是最贵的一类事故。
		console.error(`${provider} 已经有信封了。要换 key 先 delete 再 seal，别让它悄悄被覆盖。`);
		return 1;
	}

	const vendor = findVendor(provider);
	await store.sealCredential(
		provider,
		{ type: "api_key", key: secret },
		{ model: values.model ?? vendor?.defaultModel, baseUrl: values["base-url"] },
	);

	const shape = vendor === undefined ? "未知厂商（仍需 --base-url + --model）" : `${vendor.wire} @ ${values["base-url"] ?? vendor.baseUrl}`;
	console.log(`${paths.keysPath} 已写入 ${provider}（${redact(secret)}，${shape}）`);
	if (vendor?.env[0] !== undefined) {
		console.error(`提示：${vendor.name} 通常用环境变量 ${vendor.env.join(" / ")}。`);
	}
	return 0;
}

function cmdList(argv: readonly string[]): number {
	const { values } = parseArgs({
		args: argv,
		options: { keys: { type: "string" }, identity: { type: "string" } },
	});
	const paths = pathsFrom(values);
	if (!existsSync(paths.keysPath)) {
		console.error(`还没有 api_keys 块：${paths.keysPath}`);
		return 1;
	}

	const store = createSealedStore(paths);
	const providers = store.providers();
	if (providers.length === 0) {
		console.log("（空）");
	} else {
		for (const provider of providers) {
			const entry = store.entry(provider)!;
			const wire = findVendor(provider)?.wire ?? "?";
			console.log(`${provider}\t${wire}\t${entry.model ?? "(未指定模型)"}\t${entry.base_url ?? "(内置端点)"}`);
		}
	}

	if (existsSync(paths.identityPath)) {
		const identity = identityFromPem(readFileSync(paths.identityPath, "utf8"));
		console.log(`\n私钥 ${paths.identityPath} 指纹 ${fingerprint(identity)}`);
	}
	return 0;
}

function cmdVendors(): number {
	for (const vendor of VENDORS) {
		const hints = vendor.hints === undefined ? "" : `\t${vendor.hints.join(", ")}`;
		console.log(`${vendor.id}\t${vendor.wire}\t${vendor.baseUrl}${hints}`);
	}
	return 0;
}

async function cmdCall(argv: readonly string[]): Promise<number> {
	const { values } = parseArgs({
		args: argv,
		options: {
			message: { type: "string" },
			provider: { type: "string" },
			model: { type: "string" },
			system: { type: "string" },
			"max-tokens": { type: "string" },
			"base-url": { type: "string" },
			identity: { type: "string" },
			keys: { type: "string" },
			json: { type: "boolean", default: false },
		},
	});

	if (values.message === undefined) {
		console.error(`call 需要 --message <文件>\n\n${USAGE}`);
		return 2;
	}

	// 先过门槛：合同装不进来，就没有这次调用。顺序不是风格问题——
	// 先解封密钥再检查能力，等于给了未注册能力一次碰密钥的机会。
	const registry = createRegistry();
	registry.register(MODEL_CALL_CONTRACT);
	if (registry.get(MODEL_CALL_CONTRACT.name, MODEL_CALL_CONTRACT.version) === undefined) {
		console.error("model.call@1 没注册上，拒绝调用。");
		return 1;
	}

	const paths = pathsFrom(values);
	if (!existsSync(paths.identityPath)) {
		console.error(`还没有私钥：${paths.identityPath}。先跑 identity。`);
		return 1;
	}
	if (!existsSync(paths.keysPath)) {
		console.error(`还没有 api_keys 块：${paths.keysPath}。先跑 seal。`);
		return 1;
	}

	const store = createSealedStore(paths);
	const providers = store.providers();
	const provider = values.provider ?? (providers.length === 1 ? providers[0]! : undefined);
	if (provider === undefined) {
		console.error(`有多个厂商，要用 --provider 选一个：${providers.join(", ")}`);
		return 2;
	}

	const entry = store.entry(provider);
	const vendor = findVendor(provider) ?? {
		// 未注册的厂商也放行，但必须自己带 base-url 和 model：我们猜不出它说什么形状。
		id: provider,
		name: provider,
		wire: "openai-chat" as const,
		baseUrl: values["base-url"] ?? "",
		env: [],
	};

	const reply = await callModel({
		vendor,
		apiKey: await readKey(store, provider),
		modelId: values.model ?? entry?.model,
		message: readMessage(resolve(values.message)),
		system: values.system,
		maxTokens: values["max-tokens"] === undefined ? undefined : Number(values["max-tokens"]),
		baseUrl: values["base-url"] ?? entry?.base_url,
	});

	if (values.json) {
		console.log(JSON.stringify({ ...reply, raw: undefined }, null, "\t"));
	} else {
		process.stdout.write(`${reply.text}\n`);
		console.error(
			`\n[${reply.vendor}/${reply.wire}/${reply.model} ${reply.stopReason} ${reply.usage.input}→${reply.usage.output} tok]`,
		);
	}
	return 0;
}

async function readKey(store: ReturnType<typeof createSealedStore>, provider: string): Promise<string> {
	const credential = await store.read(provider);
	if (credential?.type !== "api_key" || credential.key === undefined) {
		throw new Error(`${provider} 的信封里没有 api_key`);
	}
	return credential.key;
}

async function readStdin(): Promise<string> {
	const chunks: Buffer[] = [];
	for await (const chunk of process.stdin) chunks.push(Buffer.from(chunk as Uint8Array));
	return Buffer.concat(chunks).toString("utf8");
}

try {
	process.exitCode = await main(process.argv.slice(2));
} catch (error) {
	console.error(error instanceof Error ? error.message : String(error));
	process.exitCode = 1;
}

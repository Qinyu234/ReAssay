// 密钥在磁盘上只有密文；私钥只进进程内存。
//
// 信封 = 一次性 ECDH(P-256) → HKDF-SHA256 → AES-256-GCM。
// 每一步都有原因：
//   - 一次性密钥：同一个 key 封两次，磁盘上两个密文互不关联。
//   - ECDH：只有持私钥的进程能解，磁盘上的 api_keys 文件本身不是凭据。
//   - HKDF：ECDH 出来的共享点不是均匀密钥，先过 KDF 再用。
//   - GCM 的 AAD 绑定 provider：把 deepseek 的信封挪到 openai 名下会解不开，
//     而不是「解开了但用错了」。挪动失败比挪动成功更安全。

import {
	createCipheriv,
	createDecipheriv,
	createHash,
	createPrivateKey,
	createPublicKey,
	diffieHellman,
	generateKeyPairSync,
	hkdfSync,
	randomBytes,
} from "node:crypto";
import type { KeyObject } from "node:crypto";
import { obj, str, type Static } from "@earendil-works/pi-schema";

export const SEAL_ALG = "p256-ecdh+hkdf-sha256+aes-256-gcm" as const;
const SEAL_VERSION = "1" as const;
const KDF_INFO = "reassay.api-keys.v1";
const CURVE = "prime256v1" as const;

export const Sealed = obj({
	v: str(),
	alg: str(),
	/** 一次性公钥，SPKI DER 的 base64。解密只需要它，不需要私钥的对应物。 */
	epk: str(),
	salt: str(),
	iv: str(),
	ct: str(),
	tag: str(),
});
export type Sealed = Static<typeof Sealed>;

/** 私钥文件的内容格式：PKCS8 PEM。写成文本是为了出事时能看懂，不用猜二进制。 */
export function newIdentity(): string {
	const { privateKey } = generateKeyPairSync("ec", { namedCurve: CURVE });
	return privateKey.export({ type: "pkcs8", format: "pem" }).toString();
}

export function identityFromPem(pem: string): KeyObject {
	return createPrivateKey(pem);
}

function publicOf(identity: KeyObject): KeyObject {
	return createPublicKey(identity);
}

/** 公钥指纹：用来判断「这份密文是不是封给我这把私钥的」，不含任何秘密。 */
export function fingerprint(identity: KeyObject): string {
	const der = publicOf(identity).export({ type: "spki", format: "der" });
	return createHash("sha256").update(der).digest("hex").slice(0, 16);
}

function derive(shared: Buffer, salt: Buffer): Buffer {
	return Buffer.from(hkdfSync("sha256", shared, salt, Buffer.from(KDF_INFO), 32));
}

export function seal(plaintext: string, recipient: KeyObject, provider: string): Sealed {
	const ephemeral = generateKeyPairSync("ec", { namedCurve: CURVE });
	const shared = diffieHellman({ privateKey: ephemeral.privateKey, publicKey: publicOf(recipient) });
	const salt = randomBytes(16);
	const iv = randomBytes(12);
	const cipher = createCipheriv("aes-256-gcm", derive(shared, salt), iv);
	cipher.setAAD(Buffer.from(aadFor(provider)));
	const ct = Buffer.concat([cipher.update(plaintext, "utf8"), cipher.final()]);

	return {
		v: SEAL_VERSION,
		alg: SEAL_ALG,
		epk: ephemeral.publicKey.export({ type: "spki", format: "der" }).toString("base64"),
		salt: salt.toString("base64"),
		iv: iv.toString("base64"),
		ct: ct.toString("base64"),
		tag: cipher.getAuthTag().toString("base64"),
	};
}

export function open(sealed: Sealed, identity: KeyObject, provider: string): string {
	if (sealed.v !== SEAL_VERSION || sealed.alg !== SEAL_ALG) {
		throw new Error(`信封格式不认识：v=${sealed.v} alg=${sealed.alg}`);
	}

	const epk = createPublicKey({ key: Buffer.from(sealed.epk, "base64"), format: "der", type: "spki" });
	const shared = diffieHellman({ privateKey: identity, publicKey: epk });
	const decipher = createDecipheriv(
		"aes-256-gcm",
		derive(shared, Buffer.from(sealed.salt, "base64")),
		Buffer.from(sealed.iv, "base64"),
	);
	decipher.setAAD(Buffer.from(aadFor(provider)));
	decipher.setAuthTag(Buffer.from(sealed.tag, "base64"));

	try {
		return Buffer.concat([decipher.update(Buffer.from(sealed.ct, "base64")), decipher.final()]).toString("utf8");
	} catch {
		// 三种失败合并成一句：私钥不匹配 / provider 被换过 / 密文被改过。
		// 区分它们对调试没帮助，对攻击面有帮助。
		throw new Error(`打不开 ${provider} 的信封：私钥不匹配、provider 不符，或密文被改过`);
	}
}

function aadFor(provider: string): string {
	return `${KDF_INFO}/${provider}`;
}

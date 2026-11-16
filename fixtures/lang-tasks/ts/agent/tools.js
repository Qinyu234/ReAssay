#!/usr/bin/env node
/** Agent 构建：read / grep / glob / write + 密文拒绝。 */
const fs = require("fs");
const path = require("path");

function isSecret(p) {
  const name = path.basename(p).toLowerCase();
  if (name === ".env" || name.startsWith(".env.") || name === ".envrc") return true;
  if (
    [
      "credentials.json",
      "secrets.json",
      ".secrets",
      "id_rsa",
      "id_ed25519",
      "id_ecdsa",
      ".netrc",
      ".npmrc",
    ].includes(name)
  )
    return true;
  return [".pem", ".p12", ".pfx", ".key"].some((s) => name.endsWith(s));
}

function dieSecret(p) {
  process.stderr.write(`refuse secret path ${p}\n`);
  process.exit(2);
}

function walk(dir, out = []) {
  for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
    const rel = path.join(dir, ent.name).split(path.sep).join("/");
    if (ent.isDirectory()) walk(rel, out);
    else if (!isSecret(rel)) out.push(rel.replace(/^\.\//, ""));
  }
  return out;
}

function matchGlob(pattern, rel) {
  const esc = pattern
    .replace(/[.+^${}()|[\]\\]/g, "\\$&")
    .replace(/\*\*/g, ".*")
    .replace(/\*/g, "[^/]*")
    .replace(/\?/g, ".");
  return new RegExp("^" + esc + "$").test(rel) || new RegExp("^" + esc + "$").test(path.basename(rel));
}

const [op, ...args] = process.argv.slice(2);
if (!op) process.exit(1);

if (op === "read") {
  const p = args[0];
  if (!p) process.exit(1);
  if (isSecret(p)) dieSecret(p);
  if (fs.existsSync(p) && fs.statSync(p).isFile()) {
    process.stdout.write(fs.readFileSync(p, "utf8"));
  } else {
    const prefix = !p || p === "." ? "" : p.replace(/\/$/, "") + "/";
    for (const rel of walk(".")) {
      if (!prefix || rel.startsWith(prefix)) console.log(rel);
    }
  }
} else if (op === "grep") {
  const pat = args[0];
  const g = args[1];
  if (!pat) process.exit(1);
  if (g && isSecret(g)) dieSecret(g);
  for (const rel of walk(".")) {
    if (g && !matchGlob(g, rel)) continue;
    const lines = fs.readFileSync(rel, "utf8").split(/\r?\n/);
    lines.forEach((line, i) => {
      if (line.includes(pat)) console.log(`${rel}:${i + 1}:${line}`);
    });
  }
} else if (op === "glob") {
  const pattern = args[0];
  if (!pattern) process.exit(1);
  for (const rel of walk(".")) {
    if (matchGlob(pattern, rel)) console.log(rel);
  }
} else if (op === "write") {
  const p = args[0];
  const body = args[1] || "";
  if (!p) process.exit(1);
  if (isSecret(p)) dieSecret(p);
  fs.mkdirSync(path.dirname(p) || ".", { recursive: true });
  fs.writeFileSync(p, body);
} else process.exit(1);

// Repository scanner: the ROADMAP section 0 counter table, reproduced.
//
//   node tools/scan.mjs [--only <counter>]
//
// Every counter comes from tools/patterns.json. Production code is everything
// outside a `#[cfg(test)] mod ... { }` brace region; test code is everything
// inside one (plus files that live under a `tests/` directory). This tool only
// measures: it never fails the build, even when a counter is non-zero.

import fs from "node:fs";
import path from "node:path";

const args = process.argv.slice(2);
const onlyFlag = args.indexOf("--only");
const only = onlyFlag >= 0 ? args[onlyFlag + 1] : null;

const patterns = JSON.parse(fs.readFileSync("tools/patterns.json", "utf8")).patterns;
const byId = new Map(patterns.map((entry) => [entry.id, entry]));
const pattern = (id) => {
  const entry = byId.get(id);
  if (!entry) throw new Error(`tools/patterns.json has no pattern ${id}`);
  return new RegExp(entry.source, entry.flags ?? "");
};
const TEST_CFG = pattern("test_cfg");
const LINE_BREAK = pattern("line_break");

const COUNTERS = [
  { id: "unwrap", name: "unwrap" },
  { id: "panic_family", name: "panic-family" },
  { id: "unsafe", name: "unsafe" },
  { id: "expect_call", name: "expect_call" },
  { id: "allow_attr", name: "allow_attr" },
  { id: "ignore_attr", name: "ignore_attr" },
  { id: "mock_family", name: "mocks" },
  { id: "systemtime_now", name: "systemtime_now" },
  { id: "instant_now", name: "instant_now" },
  { id: "mutex_type", name: "mutex_type" },
  { id: "arc_type", name: "arc_type" },
  { id: "print_macro", name: "print_macro" },
  { id: "rustdoc_outer", name: "rustdoc_outer" },
  { id: "rustdoc_inner", name: "rustdoc_inner" },
  { id: "test_cfg", name: "test_cfg" },
];

function walk(dir, files) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name === "target" || entry.name === "node_modules") continue;
      walk(full, files);
    } else if (entry.name.endsWith(".rs")) {
      files.push(full);
    }
  }
}

// Blank out strings, chars, line comments, and block comments while preserving
// length and newlines, so brace matching never sees punctuation in prose.
function maskCode(text) {
  let out = "";
  let quote = null;
  let lineComment = false;
  let blockComment = false;
  for (let i = 0; i < text.length; i += 1) {
    const ch = text[i];
    if (lineComment) {
      lineComment = ch !== "\n";
      out += ch === "\n" ? "\n" : "x";
      continue;
    }
    if (blockComment) {
      if (ch === "*" && text[i + 1] === "/") {
        out += "xx";
        i += 1;
        blockComment = false;
      } else {
        out += ch === "\n" ? "\n" : "x";
      }
      continue;
    }
    if (quote) {
      if (ch === "\\") {
        const next = text[i + 1];
        out += next === "\n" ? "x\n" : "xx";
        i += 1;
        continue;
      }
      if (ch === quote) {
        quote = null;
        out += ch;
        continue;
      }
      out += ch === "\n" ? "\n" : "x";
      continue;
    }
    if (ch === "/" && text[i + 1] === "/") {
      lineComment = true;
      out += "xx";
      i += 1;
      continue;
    }
    if (ch === "/" && text[i + 1] === "*") {
      blockComment = true;
      out += "xx";
      i += 1;
      continue;
    }
    if (ch === "'") {
      const isChar = text[i + 1] === "\\" || text[i + 2] === "'";
      if (!isChar) {
        out += ch;
        continue;
      }
      quote = ch;
      out += ch;
      continue;
    }
    if (ch === '"') {
      quote = ch;
      out += ch;
      continue;
    }
    out += ch;
  }
  return out;
}

function matchBrace(masked, open) {
  let depth = 0;
  for (let i = open; i < masked.length; i += 1) {
    if (masked[i] === "{") depth += 1;
    else if (masked[i] === "}") {
      depth -= 1;
      if (depth === 0) return i;
    }
  }
  return -1;
}

function testRegions(text, masked) {
  const regions = [];
  TEST_CFG.lastIndex = 0;
  let match;
  while ((match = TEST_CFG.exec(masked)) !== null) {
    const start = match.index;
    const MOD = /\bmod\b/g;
    MOD.lastIndex = start + match[0].length;
    const mod = MOD.exec(masked);
    if (!mod || mod.index - start > 200) continue;
    const open = masked.indexOf("{", mod.index);
    const semi = masked.indexOf(";", mod.index);
    if (open < 0 || (semi >= 0 && semi < open)) continue;
    const close = matchBrace(masked, open);
    if (close < 0) continue;
    regions.push([start, close]);
  }
  return regions;
}

function isTestFile(file) {
  return file.split(/[\\/]/).includes("tests") || path.basename(file) === "tests.rs";
}

function inside(regions, index) {
  return regions.some(([start, end]) => index >= start && index <= end);
}

const files = [];
for (const root of ["crates", "fuzz"]) {
  if (fs.existsSync(root)) walk(root, files);
}
files.sort();

const production = new Map(COUNTERS.map((counter) => [counter.name, 0]));
const test = new Map(COUNTERS.map((counter) => [counter.name, 0]));
const lineCounts = [];

for (const file of files) {
  const text = fs.readFileSync(file, "utf8");
  const lines = text.split(LINE_BREAK);
  const physical = lines[lines.length - 1] === "" ? lines.length - 1 : lines.length;
  lineCounts.push({ file: file.replace(/\\/g, "/"), lines: physical });

  const fileIsTest = isTestFile(file);
  const masked = maskCode(text);
  const regions = fileIsTest ? [] : testRegions(text, masked);

  for (const counter of COUNTERS) {
    const re = pattern(counter.id);
    const haystack = counter.name.startsWith("rustdoc") ? text : masked;
    for (const match of haystack.matchAll(re)) {
      const bucket = fileIsTest || inside(regions, match.index) ? test : production;
      bucket.set(counter.name, bucket.get(counter.name) + 1);
    }
  }
}

// E10: no test performs an outbound network call. Local test servers bind and
// connect only to loopback; a non-loopback destination, an HTTP client crate, a
// curl/wget command, or a DNS lookup API in test code is reported. Connect calls
// with a computed target are accepted only when the same slice binds a loopback
// listener; the repository's test harness never derives a target from config.
const LOOPBACK = /^(?:localhost|127(?:\.\d{1,3}){3}|\[::1\]|::1|0\.0\.0\.0)(?::\d+)?$/i;
const outbound = [];
const networkConstructs = new Map();
const CONNECTION_CONTEXT =
  /\b(?:connect|get|post|put|patch|delete|request|send|Client|Command::new|curl|wget|spawn)\b/;
const LOCAL_BIND =
  /\b(?:TcpListener|UdpSocket)::bind\s*\(\s*(?:"(?:127\.0\.0\.1|localhost|\[::1\])|\(\s*"(?:127\.0\.0\.1|localhost|\[::1\])")/;
const NETWORK_CONSTRUCTS = [
  { name: "TcpStream", re: /\bTcpStream\b/g },
  { name: "TcpListener", re: /\bTcpListener\b/g },
  { name: "tokio::net", re: /\btokio::net\b/g },
  { name: "Command", re: /\b(?:std::process::)?Command::new\b/g },
  { name: "tokio::spawn", re: /\btokio::spawn\b/g },
];

function scanOutboundSlice(file, slice) {
  for (const match of slice.matchAll(/https?:\/\/[^/'"\s)]+/gi)) {
    const host = match[0].replace(/^https?:\/\//i, "");
    if (LOOPBACK.test(host)) continue;
    const context = slice.slice(Math.max(0, match.index - 160), match.index + 160);
    if (CONNECTION_CONTEXT.test(context)) {
      outbound.push(`${file}: external URL in connection context ${host}`);
    }
  }
  for (const match of slice.matchAll(
    /(?:TcpStream|UdpSocket)::connect\s*\(\s*(?:"([^"]*)"|\(\s*"([^"]+)"\s*,\s*([0-9]+)\s*\))/g,
  )) {
    const target = match[2] ? `${match[2]}:${match[3]}` : match[1];
    const host = target.replace(/^[a-z]+:\/\//i, "");
    if (!LOOPBACK.test(host)) {
      outbound.push(`${file}: connect to non-loopback ${target}`);
    }
  }
  for (const match of slice.matchAll(/(?:TcpStream|UdpSocket)::connect\s*\(\s*([^")\s][^)]*)\)/g)) {
    if (!LOCAL_BIND.test(slice)) {
      outbound.push(`${file}: computed connect target without a loopback bind: ${match[1].trim()}`);
    }
  }
  for (const match of slice.matchAll(/\b(?:reqwest|hyper|ureq)\s*::/g)) {
    outbound.push(`${file}: HTTP client ${match[0].replace(/\s|::/g, "")}`);
  }
  for (const match of slice.matchAll(/\b(?:curl|wget)\b/g)) {
    outbound.push(`${file}: shell download command ${match[0]}`);
  }
  for (const match of slice.matchAll(/\b(?:lookup_host|to_socket_addrs|ToSocketAddrs)\b/g)) {
    outbound.push(`${file}: DNS resolution API ${match[0]}`);
  }
  for (const construct of NETWORK_CONSTRUCTS) {
    const count = [...slice.matchAll(construct.re)].length;
    if (count > 0) {
      networkConstructs.set(construct.name, (networkConstructs.get(construct.name) ?? 0) + count);
    }
  }
}

function scanOutbound(file, text, regions) {
  const slices = [];
  if (isTestFile(file)) {
    slices.push(text);
  } else {
    for (const [start, end] of regions) slices.push(text.slice(start, end + 1));
  }
  for (const slice of slices) scanOutboundSlice(file, slice);
}

for (const file of files) {
  const text = fs.readFileSync(file, "utf8");
  const fileIsTest = isTestFile(file);
  const regions = fileIsTest ? [] : testRegions(text, maskCode(text));
  scanOutbound(file, text, regions);
}

// E5: every test whose name claims stable/repeated/content-addressed output or
// a round trip must be recorded in the determinism inventory, so the two-run /
// full-output convention is reviewable and cannot drift silently.
const DETERMINISM_CLAIM =
  /(stable|determin|order_independent|same_|repeat|twice|round_trip|content_address|hash_)/;
const DETERMINISM_STRUCTURE =
  /(stable|determin|order_independent|same_|repeat|twice)/;
const NOT_A_CALL = new Set([
  "assert",
  "assert_eq",
  "assert_ne",
  "panic",
  "vec",
  "if",
  "for",
  "while",
  "match",
  "return",
  "Some",
  "Ok",
  "Err",
]);
const INVENTORY_PATH = "docs/engineering/determinism_inventory.md";
const inventory = fs.existsSync(INVENTORY_PATH)
  ? fs.readFileSync(INVENTORY_PATH, "utf8")
  : "";
const exclusions = inventory.split("## Exclusions")[1] ?? "";
const determinism = [];
for (const file of files) {
  const text = fs.readFileSync(file, "utf8");
  const masked = maskCode(text);
  const rel = file.replace(/\\/g, "/");
  for (const match of text.matchAll(/fn\s+([a-z0-9_]+)\s*\(/g)) {
    const before = text.slice(Math.max(0, match.index - 200), match.index);
    if (!/#\[(?:tokio::)?test/.test(before)) continue;
    const name = match[1];
    if (!DETERMINISM_CLAIM.test(name)) continue;
    if (!inventory.includes(name)) {
      determinism.push(`${rel}::${name}: determinism claim missing from inventory`);
    }
    if (!DETERMINISM_STRUCTURE.test(name)) continue;
    if (exclusions.includes(name)) continue;
    const open = masked.indexOf("{", match.index);
    const close = open >= 0 ? matchBrace(masked, open) : -1;
    const body = close >= 0 ? masked.slice(open + 1, close) : "";
    const calls = new Map();
    for (const call of body.matchAll(/([a-z_][a-z0-9_]*)\s*[!(]\s*/g)) {
      const id = call[1];
      if (NOT_A_CALL.has(id)) continue;
      calls.set(id, (calls.get(id) ?? 0) + 1);
    }
    const repeated = [...calls.values()].some((count) => count >= 2);
    const looped = /\bfor\b/.test(body);
    const compares = /assert_(?:eq|ne)!\s*\(/.test(body);
    if (!(repeated || looped) || !compares) {
      determinism.push(`${rel}::${name}: does not run twice and compare full output`);
    }
  }
}

if (only) {
  if (only === "determinism") {
    console.log(`determinism inventory gaps ${determinism.length}`);
    for (const finding of determinism) console.log(`  ${finding}`);
    process.exit(0);
  }
  if (only === "outbound") {
    console.log(`outbound test network ${outbound.length}`);
    for (const finding of outbound) console.log(`  ${finding}`);
    for (const [name, count] of networkConstructs) console.log(`  local construct ${name} ${count}`);
    process.exit(0);
  }
  const counter =
    COUNTERS.find((candidate) => candidate.name === only) ??
    COUNTERS.find((candidate) => candidate.id === only);
  if (!counter) {
    console.log(`scan: unknown counter ${only}`);
    console.log(`scan: counters are ${COUNTERS.map((candidate) => candidate.name).join(", ")}`);
    process.exit(0);
  }
  console.log(`${counter.name} production ${production.get(counter.name)}`);
  console.log(`${counter.name} test ${test.get(counter.name)}`);
  process.exit(0);
}

console.log("production");
for (const counter of COUNTERS) {
  console.log(`  ${counter.name.padEnd(22)} ${production.get(counter.name)}`);
}
console.log("test");
for (const counter of COUNTERS) {
  console.log(`  ${counter.name.padEnd(22)} ${test.get(counter.name)}`);
}
console.log("file lines");
for (const entry of lineCounts) {
  console.log(`  ${String(entry.lines).padStart(5)}  ${entry.file}`);
}
console.log("outbound test network");
console.log(`  outbound                ${outbound.length}`);
for (const finding of outbound) console.log(`  ${finding}`);
for (const [name, count] of networkConstructs) console.log(`  local construct ${name} ${count}`);
console.log("determinism inventory");
console.log(`  gaps                    ${determinism.length}`);
for (const finding of determinism) console.log(`  ${finding}`);
process.exit(0);

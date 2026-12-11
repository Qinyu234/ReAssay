import fs from "node:fs";
import path from "node:path";

const ROOTS = ["crates", "fuzz"];
const TIME_LIMITS = { Small: 60, Medium: 300, Large: 900 };
const PYRAMID_TARGET = { Small: 70, Medium: 20, Large: 10 };

function walk(dir, out = []) {
  if (!fs.existsSync(dir)) return out;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      const skipped =
        ["target", "node_modules", "mutants.out", "mutants.out.old"].includes(entry.name) ||
        entry.name.endsWith(".old");
      if (skipped) continue;
      walk(full, out);
    } else if (entry.name.endsWith(".rs")) out.push(full);
  }
  return out;
}

function matchBrace(text, open) {
  let depth = 0;
  let quote = null;
  let lineComment = false;
  let blockCommentDepth = 0;
  for (let i = open; i < text.length; i += 1) {
    const ch = text[i];
    const next = text[i + 1] ?? "";
    if (lineComment) {
      if (ch === "\n") lineComment = false;
      continue;
    }
    if (blockCommentDepth > 0) {
      if (ch === "/" && next === "*") {
        blockCommentDepth += 1;
        i += 1;
      } else if (ch === "*" && next === "/") {
        blockCommentDepth -= 1;
        i += 1;
      }
      continue;
    }
    if (quote) {
      if (ch === "\\") i += 1;
      else if (ch === quote) quote = null;
      continue;
    }
    if (ch === "/" && next === "/") {
      lineComment = true;
      i += 1;
      continue;
    }
    if (ch === "/" && next === "*") {
      blockCommentDepth = 1;
      i += 1;
      continue;
    }
    if (ch === "r") {
      let hashes = 0;
      while (text[i + 1 + hashes] === "#") hashes += 1;
      if (text[i + 1 + hashes] === '"') {
        const terminator = `"${"#".repeat(hashes)}`;
        const end = text.indexOf(terminator, i + 2 + hashes);
        if (end < 0) return -1;
        i = end + terminator.length - 1;
        continue;
      }
    }
    if (ch === '"') {
      quote = ch;
      continue;
    }
    if (ch === "'") {
      const isChar = text[i + 1] === "\\" || text[i + 2] === "'";
      if (isChar) quote = ch;
      continue;
    }
    if (ch === "{") depth += 1;
    else if (ch === "}") {
      depth -= 1;
      if (depth === 0) return i;
    }
  }
  return -1;
}

function testsIn(file) {
  const text = fs.readFileSync(file, "utf8");
  const tests = [];
  const testAttr = /#\[(?:test|tokio::test[^\]]*)\]/g;
  let match;
  while ((match = testAttr.exec(text)) !== null) {
    let cursor = match.index + match[0].length;
    while (cursor < text.length) {
      const attr = /^\s*#\[[^\]]+\]/.exec(text.slice(cursor));
      if (!attr) break;
      cursor += attr[0].length;
    }
    const fnMatch = /^\s*(?:pub\s+)?(?:async\s+)?fn\s+([A-Za-z_][A-Za-z0-9_]*)[\s\S]*?\{/.exec(
      text.slice(cursor),
    );
    if (!fnMatch) continue;
    const open = cursor + fnMatch[0].lastIndexOf("{");
    const close = matchBrace(text, open);
    if (close < 0) continue;
    testAttr.lastIndex = close;
    tests.push({
      file: path.relative(process.cwd(), file).replace(/\\/g, "/"),
      name: fnMatch[1],
      body: text.slice(open + 1, close),
    });
  }
  return tests;
}

function flags(body, file = "") {
  const checks = {
    network:
      /\b(?:TcpStream|TcpListener|tokio::net|reqwest|hyper|ureq|websocket|WebSocket)\b/.test(body) ||
      /\b(?:curl|wget)\b/.test(body),
    database: /\b(?:Store::open|Store::open_memory|rusqlite|sqlx|Connection::open|sqlite)\b/i.test(body),
    filesystem:
      /\b(?:std::fs|fs::|tokio::fs|File::|TempDir|ScratchDir|scratch\(|create_dir|create_dir_all|remove_dir_all)\b/.test(
        body,
      ),
    threads: /\b(?:std::thread|thread::|tokio::spawn|spawn\(|mpsc::|Mutex::|Arc::|AtomicU)\b/.test(body),
    sleep: /\b(?:sleep|recv_timeout|set_read_timeout|set_write_timeout|timeout\()\b/.test(body),
    external_process:
      /\b(?:Command::new|std::process::Command|spawnSync|wsl\.exe|wsl_bash\s*\()\b/.test(body) ||
      /\.(?:spawn|output)\s*\(/.test(body) ||
      file.replace(/\\/g, "/").endsWith("crates/reassayd/tests/process.rs"),
  };
  return checks;
}

function classify(testFlags) {
  if (testFlags.sleep) return "Large";
  if (
    testFlags.network ||
    testFlags.database ||
    testFlags.filesystem ||
    testFlags.threads ||
    testFlags.external_process
  )
    return "Medium";
  return "Small";
}

const tests = ROOTS.flatMap((root) => walk(root)).flatMap(testsIn);
const rows = tests.map((test) => {
  const testFlags = flags(test.body, test.file);
  return {
    ...test,
    flags: testFlags,
    classification: classify(testFlags),
    time_limit_seconds: TIME_LIMITS[classify(testFlags)],
  };
});

const total = rows.length;
const counts = { Small: 0, Medium: 0, Large: 0 };
for (const row of rows) counts[row.classification] += 1;
const percentages = Object.fromEntries(
  Object.entries(counts).map(([name, count]) => [name, total === 0 ? 0 : (count * 100) / total]),
);
let pyramid = "inverted-pyramid";
if (percentages.Small >= 50 && percentages.Medium <= 30 && percentages.Large <= 20) pyramid = "pyramid";
else if (percentages.Medium < 15 && percentages.Small > 25 && percentages.Large > 25) pyramid = "hourglass";
else if (percentages.Small >= 50) pyramid = "not-inverted";
let shapeFinding = `${pyramid}; target approximately 70% Small / 20% Medium / 10% Large`;
if (pyramid === "pyramid") shapeFinding = `pyramid; compare target 70% Small / 20% Medium / 10% Large`;

let report = `# Test size classification report

Generated by \`node tools/test-size.mjs\`.

## Policy

- **Small:** no network, database, filesystem, threads, or sleep checks; timeout ${TIME_LIMITS.Small}s.
- **Medium:** network, database, filesystem, threads, or external process; timeout ${TIME_LIMITS.Medium}s.
- **Large:** sleep / synchronization timing or other heavy external checks; timeout ${TIME_LIMITS.Large}s.
- Classification precedence: **Large** if \`sleep\`; else **Medium** if network/database/filesystem/threads/external process; else **Small**.
- Target pyramid: roughly **${PYRAMID_TARGET.Small}% Small / ${PYRAMID_TARGET.Medium}% Medium / ${PYRAMID_TARGET.Large}% Large**.

## Distribution

- Total tests: **${total}**
- Small: **${counts.Small}** (${percentages.Small.toFixed(1)}%); limit ${TIME_LIMITS.Small}s
- Medium: **${counts.Medium}** (${percentages.Medium.toFixed(1)}%); limit ${TIME_LIMITS.Medium}s
- Large: **${counts.Large}** (${percentages.Large.toFixed(1)}%); limit ${TIME_LIMITS.Large}s
- Shape finding: **${shapeFinding}**

## Per-test classification

| Test | Size | Network | Database | Filesystem | Threads | Sleep | External process | Limit |
|---|---|---:|---:|---:|---:|---:|---:|---:|
`;

for (const row of rows.sort((a, b) => `${a.file}::${a.name}`.localeCompare(`${b.file}::${b.name}`))) {
  const testName = `${row.file}::${row.name}`.replace(/\|/g, "\\|");
  report += `| \`${testName}\` | ${row.classification} | ${row.flags.network} | ${row.flags.database} | ${row.flags.filesystem} | ${row.flags.threads} | ${row.flags.sleep} | ${row.flags.external_process} | ${row.time_limit_seconds}s |\n`;
}

if (process.argv.includes("--check")) {
  if (total === 0) process.exit(1);
} else {
  fs.writeFileSync("docs/engineering/test_size_report.md", report);
}
console.log(`tests=${total} small=${counts.Small} medium=${counts.Medium} large=${counts.Large}`);
console.log(shapeFinding);

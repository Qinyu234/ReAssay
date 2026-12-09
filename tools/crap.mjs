// CRAP = complexity^2 * (1 - coverage)^3 + complexity
//
//   node tools/crap.mjs <cov.lcov> [--threshold 12]
//
// Input is an lcov report (`cargo llvm-cov --lcov`). lcov carries per-function
// records (FN/FNDA) and per-line hits (DA), so coverage is measured rather than
// guessed. Complexity is counted from source over each function's line span,
// which avoids brace matching errors around macros.
//
// Every expression comes from tools/patterns.json, the single place where this
// repository keeps regular expressions, all of them inside the subset Rust's
// linear time `regex` crate accepts.

import fs from "node:fs";
import path from "node:path";

const lcovPath = process.argv[2];
if (!lcovPath) {
  console.error("usage: node tools/crap.mjs <cov.lcov> [--threshold N]");
  process.exit(2);
}
let threshold = 12;
const flag = process.argv.indexOf("--threshold");
if (flag > 0) threshold = Number(process.argv[flag + 1]);

const patterns = JSON.parse(fs.readFileSync("tools/patterns.json", "utf8")).patterns;
const pattern = (id) => {
  const entry = patterns.find((candidate) => candidate.id === id);
  if (!entry) throw new Error(`tools/patterns.json has no pattern ${id}`);
  return new RegExp(entry.source, entry.flags ?? "");
};
const DECISION = pattern("decision");
const ARM = pattern("match_arm");
const SPACE_RUN = pattern("space_run");
const LINE_BREAK = pattern("line_break");

const sources = new Map();
let current = null;
for (const rawLine of fs.readFileSync(lcovPath, "utf8").split(LINE_BREAK)) {
  if (rawLine.startsWith("SF:")) {
    current = { functions: [], lines: new Map() };
    sources.set(rawLine.slice(3), current);
  } else if (rawLine.startsWith("FN:") && current) {
    const [line, ...name] = rawLine.slice(3).split(",");
    current.functions.push({ line: Number(line), name: name.join(","), hits: 0 });
  } else if (rawLine.startsWith("FNDA:") && current) {
    const [hits, ...name] = rawLine.slice(5).split(",");
    const target = current.functions.find((fn) => fn.name === name.join(","));
    if (target) target.hits = Number(hits);
  } else if (rawLine.startsWith("DA:") && current) {
    const [line, hits] = rawLine.slice(3).split(",");
    current.lines.set(Number(line), Number(hits));
  }
}

function complexityOf(lines) {
  let decisions = 0;
  let matches = 0;
  for (const line of lines) {
    for (const hit of line.match(DECISION) ?? []) decisions += hit ? 1 : 0;
    for (const hit of line.match(ARM) ?? []) matches += hit ? 1 : 0;
  }
  return 1 + decisions + matches;
}

/// lcov points at the region start, which is often a `{` or a statement. Walk
/// back to the enclosing `fn` line so the table stays readable.
function signatureOf(source, start) {
  for (let line = start; line > Math.max(0, start - 16); line -= 1) {
    const text = (source[line - 1] ?? "").trim();
    if (text.includes("fn ") || text.includes("=>") || text.includes("|")) {
      return text.replace(SPACE_RUN, " ").slice(0, 44);
    }
  }
  return (source[start - 1] ?? "").trim().replace(SPACE_RUN, " ").slice(0, 44);
}

const rows = [];
for (const [file, data] of sources) {
  let source;
  try {
    source = fs.readFileSync(file, "utf8").split(LINE_BREAK);
  } catch {
    continue;
  }
  const ordered = [...data.functions].sort((left, right) => left.line - right.line);
  ordered.forEach((fn, index) => {
    const start = fn.line;
    const end = index + 1 < ordered.length ? ordered[index + 1].line - 1 : source.length;
    let covered = 0;
    let total = 0;
    for (let line = start; line <= end; line += 1) {
      const hits = data.lines.get(line);
      if (hits === undefined) continue;
      total += 1;
      if (hits > 0) covered += 1;
    }
    if (total === 0) return;
    const coverage = covered / total;
    const complexity = complexityOf(source.slice(start - 1, end));
    const crap = complexity * complexity * Math.pow(1 - coverage, 3) + complexity;
    const label = signatureOf(source, start);
    rows.push({
      file: path.relative(process.cwd(), file),
      name: label,
      line: start,
      complexity,
      coverage,
      crap,
      hits: fn.hits,
    });
  });
}

rows.sort((left, right) => right.crap - left.crap);
console.log("   CRAP  function                           file:line                                     comp   cov");
for (const row of rows.slice(0, 20)) {
  const where = `${row.file}:${row.line}`.padEnd(46);
  console.log(
    `${row.crap.toFixed(1).padStart(7)}  ${row.name.padEnd(36)}  ${where}${String(row.complexity).padStart(4)}  ${(row.coverage * 100).toFixed(0).padStart(4)}%`,
  );
}

const over = rows.filter((row) => row.crap > threshold);
const zeroHit = rows.filter((row) => row.hits === 0);
console.log(
  `\nfunctions=${rows.length} over=${over.length} never-called=${zeroHit.length} threshold=${threshold}`,
);
for (const row of over) {
  console.log(
    `OVER ${row.crap.toFixed(1)} ${row.name} ${row.file}:${row.line} comp=${row.complexity} cov=${(row.coverage * 100).toFixed(0)}%`,
  );
}
process.exit(over.length > 0 ? 1 : 0);

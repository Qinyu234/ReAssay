// Project lint: the rules clippy and rustfmt do not enforce.
//
//   node tools/lint.mjs [--max-width 100]
//
// Rules, all hard failures:
//   1. no source line longer than --max-width
//   2. no `//` comments: code is the comment. `///` and `//!` stay, they are the
//      published contract (rustdoc), read by users rather than maintainers.
//   3. no tabs, no trailing whitespace, no trailing blank line at end of file
//   4. file names snake_case, crate directories kebab-case
//   5. every regular expression used here comes from tools/patterns.json and must
//      stay inside the subset Rust's `regex` crate accepts (linear time)
//   6. no dependency may pull in a backtracking regex engine
//   7. a source file longer than --max-lines must be split into modules
//
// clippy owns everything else (see [workspace.lints] in Cargo.toml).

import fs from "node:fs";
import path from "node:path";

const args = process.argv.slice(2);
let maxWidth = 100;
let maxLines = 500;
const widthFlag = args.indexOf("--max-width");
if (widthFlag >= 0) maxWidth = Number(args[widthFlag + 1]);
const linesFlag = args.indexOf("--max-lines");
if (linesFlag >= 0) maxLines = Number(args[linesFlag + 1]);

const patterns = JSON.parse(fs.readFileSync("tools/patterns.json", "utf8")).patterns;
const byId = new Map(patterns.map((entry) => [entry.id, entry]));
const compiled = new Map(
  patterns.map((entry) => [entry.id, new RegExp(entry.source, entry.flags ?? "")]),
);

// Constructs Rust's regex crate rejects: each one either backtracks or needs a
// feature the crate deliberately omits.
const NON_LINEAR = [
  ["lookahead", new RegExp("\\(\\?=")],
  ["negative lookahead", new RegExp("\\(\\?!")],
  ["lookbehind", new RegExp("\\(\\?<=")],
  ["negative lookbehind", new RegExp("\\(\\?<!")],
  ["atomic group", new RegExp("\\(\\?>")],
  ["conditional group", new RegExp("\\(\\?\\(")],
  ["recursion", new RegExp("\\(\\?R")],
  ["backreference", new RegExp("\\\\[1-9]")],
  ["named backreference", new RegExp("\\\\k<")],
  ["possessive quantifier", new RegExp("[*+?]\\+\\}")],
];

const BACKTRACKING_ENGINES = ["fancy-regex", "onig", "onigmo", "pcre2", "regexp2"];

const LINE_BREAK = compiled.get("line_break");
const roots = ["crates"];
const problems = [];

function auditPatterns() {
  for (const entry of patterns) {
    for (const [name, probe] of NON_LINEAR) {
      if (probe.test(entry.source)) {
        problems.push(`tools/patterns.json: ${entry.id} uses ${name}, which Rust regex rejects`);
      }
    }
    if (!entry.why) problems.push(`tools/patterns.json: ${entry.id} has no stated purpose`);
  }
  for (const required of ["backslash", "snake_case", "kebab_case", "tab", "trailing_space"]) {
    if (!byId.has(required)) problems.push(`tools/patterns.json: ${required} is missing`);
  }
}

function auditEngines() {
  for (const entry of fs.readdirSync("crates", { withFileTypes: true })) {
    if (!entry.isDirectory()) continue;
    const manifest = path.join("crates", entry.name, "Cargo.toml");
    if (!fs.existsSync(manifest)) continue;
    const text = fs.readFileSync(manifest, "utf8");
    for (const engine of BACKTRACKING_ENGINES) {
      if (text.includes(engine)) {
        problems.push(`${manifest}: depends on ${engine}, a backtracking regex engine`);
      }
    }
  }
}

function walk(dir) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name === "target" || entry.name === "node_modules") continue;
      walk(full);
    } else if (entry.name.endsWith(".rs") || entry.name.endsWith(".toml")) {
      check(full);
    }
  }
}

function check(file) {
  const where = file.replace(compiled.get("backslash"), "/");
  const text = fs.readFileSync(file, "utf8");
  const lines = text.split(LINE_BREAK);
  const masked = maskStringsAndChars(text).split(LINE_BREAK);
  const isRust = file.endsWith(".rs");

  if (isRust) {
    const base = path.basename(file, ".rs");
    if (!compiled.get("snake_case").test(base)) {
      problems.push(`${where}: file name must be snake_case`);
    }
    const physical = lines[lines.length - 1] === "" ? lines.length - 1 : lines.length;
    if (physical > maxLines) {
      problems.push(`${where}: ${physical} lines (max ${maxLines}); split into modules`);
    }
    if (compiled.get("tab").test(text)) {
      problems.push(`${where}: tabs are not allowed`);
    }
    if (text.endsWith("\n\n")) problems.push(`${where}: trailing blank line at EOF`);
    const crateDir = where.split("/")[1];
    if (crateDir && !compiled.get("kebab_case").test(crateDir)) {
      problems.push(`crates/${crateDir}: crate directory must be kebab-case`);
    }
  }

  lines.forEach((line, index) => {
    const n = index + 1;
    if (line.length > maxWidth) {
      problems.push(`${where}:${n}: ${line.length} chars (max ${maxWidth})`);
    }
    if (!isRust) return;
    if (compiled.get("trailing_space").test(line)) {
      problems.push(`${where}:${n}: trailing whitespace`);
    }
    const trimmed = line.trimStart();
    const isDoc = trimmed.startsWith("///") || trimmed.startsWith("//!");
    if ((masked[index] ?? "").includes("//") && !isDoc) {
      problems.push(`${where}:${n}: remove the comment (code must explain itself)`);
    }
  });
}

// Blank out string and char literal bodies, keeping length and line breaks, so
// later rules never mistake `http://` inside a literal for a comment.
function maskStringsAndChars(text) {
  let out = "";
  let quote = null;
  for (let i = 0; i < text.length; i += 1) {
    const ch = text[i];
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

auditPatterns();
auditEngines();
for (const root of roots) walk(root);
walk("tools");

if (problems.length === 0) {
  console.log(
    `lint: clean (${maxWidth} chars, no stray comments, ${patterns.length} linear patterns)`,
  );
  process.exit(0);
}
for (const problem of problems) console.log(problem);
console.log(`\nlint: ${problems.length} problem(s)`);
process.exit(1);

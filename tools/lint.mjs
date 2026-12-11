// Project lint: the rules clippy and rustfmt do not enforce.
//
//   node tools/lint.mjs [--max-width 100] [--file <path>]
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
//   8. no `#[allow(...)]` (use `#[expect(..., reason = "...")]`), no `#[ignore]`
//   9. printing is allowed only in crates/reassayd/src/main.rs
//  10. function length <= 80 lines, complexity <= 15, nesting depth <= 3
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
const fileFlag = args.indexOf("--file");
const onlyFile = fileFlag >= 0 ? args[fileFlag + 1] : null;

const patterns = JSON.parse(fs.readFileSync("tools/patterns.json", "utf8")).patterns;
const byId = new Map(patterns.map((entry) => [entry.id, entry]));
const compiled = new Map(
  patterns.map((entry) => [entry.id, new RegExp(entry.source, entry.flags ?? "")]),
);

function pattern(id) {
  const entry = byId.get(id);
  if (!entry) throw new Error(`tools/patterns.json has no pattern ${id}`);
  return new RegExp(entry.source, entry.flags ?? "");
}

function fires(id, text) {
  const entry = byId.get(id);
  return new RegExp(entry.source, (entry.flags ?? "").replace("g", "")).test(text);
}

function countMatches(re, text) {
  let count = 0;
  for (const _ of text.matchAll(re)) count += 1;
  return count;
}

const FUNCTION_LIMIT = 80;
const COMPLEXITY_LIMIT = 15;
const DEPTH_LIMIT = 3;
const PRINT_HOME = "crates/reassayd/src/main.rs";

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
const roots = ["crates", "fuzz"];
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
  const where = path.relative(process.cwd(), path.resolve(file)).replace(/\\/g, "/");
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
    if (where.startsWith("crates/")) {
      const crateDir = where.split("/")[1];
      if (crateDir && !compiled.get("kebab_case").test(crateDir)) {
        problems.push(`crates/${crateDir}: crate directory must be kebab-case`);
      }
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
    const isOuterDoc = trimmed.startsWith("///") && !trimmed.startsWith("////");
    const isInnerDoc = trimmed.startsWith("//!");
    const isDoc = isOuterDoc || isInnerDoc;
    if ((masked[index] ?? "").includes("//") && !isDoc) {
      problems.push(`${where}:${n}: remove the comment (code must explain itself)`);
    }
    if (fires("allow_attr", line)) {
      problems.push(`${where}:${n}: #[allow] is banned; use #[expect(<lint>, reason = "...")]`);
    }
    if (fires("ignore_attr", line)) {
      problems.push(`${where}:${n}: #[ignore] is banned; report NOT_RUN with a reason instead`);
    }
    if (fires("print_macro", line) && where !== PRINT_HOME) {
      problems.push(`${where}:${n}: printing is allowed only in ${PRINT_HOME}`);
    }
  });

  if (isRust) {
    const blockLine = findBlockCommentLine(text);
    if (blockLine !== null) {
      problems.push(`${where}:${blockLine}: remove block comment (only rustdoc is allowed)`);
    }
    auditStructure(where, text);
  }
}

function findBlockCommentLine(text) {
  let quote = null;
  let lineComment = false;
  let inBlockComment = false;
  let line = 1;
  for (let i = 0; i < text.length; i += 1) {
    const ch = text[i];
    const next = text[i + 1] ?? "";
    if (ch === "\n") {
      line += 1;
      lineComment = false;
      continue;
    }
    if (inBlockComment) {
      if (ch === "*" && next === "/") {
        inBlockComment = false;
        i += 1;
      }
      continue;
    }
    if (lineComment) continue;
    if (quote) {
      if (ch === "\\") i += 1;
      else if (ch === quote) quote = null;
      continue;
    }
    if (ch === "/" && next === "*") return line;
    if (ch === "/" && next === "/") {
      lineComment = true;
      i += 1;
      continue;
    }
    if (ch === '"') quote = ch;
    if (ch === "'") {
      const isChar = text[i + 1] === "\\" || text[i + 2] === "'";
      if (isChar) quote = ch;
    }
  }
  return null;
}

// Blank out strings, chars, and comments while preserving length and newlines,
// so brace matching never sees punctuation inside prose or literals.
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

function lineStarts(text) {
  const starts = [0];
  for (let i = 0; i < text.length; i += 1) {
    if (text[i] === "\n") starts.push(i + 1);
  }
  return starts;
}

function lineOf(starts, index) {
  let low = 0;
  let high = starts.length - 1;
  while (low <= high) {
    const mid = (low + high) >> 1;
    if (starts[mid] <= index) low = mid + 1;
    else high = mid - 1;
  }
  return low;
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

function bodyOpen(masked, from) {
  let parens = 0;
  let brackets = 0;
  for (let i = from; i < masked.length; i += 1) {
    const ch = masked[i];
    if (ch === "(") parens += 1;
    else if (ch === ")") parens = Math.max(0, parens - 1);
    else if (ch === "[") brackets += 1;
    else if (ch === "]") brackets = Math.max(0, brackets - 1);
    else if (ch === "{" && parens === 0 && brackets === 0) return i;
    else if (ch === ";" && parens === 0 && brackets === 0) return -1;
  }
  return -1;
}

function maxBraceDepth(text) {
  let depth = 0;
  let deepest = 0;
  for (const ch of text) {
    if (ch === "{") {
      depth += 1;
      if (depth > deepest) deepest = depth;
    } else if (ch === "}") {
      depth -= 1;
    }
  }
  return deepest;
}

function auditStructure(where, text) {
  const masked = maskCode(text);
  const starts = lineStarts(text);
  const FN = /\bfn\b/g;
  const NAME = /\bfn\s+([A-Za-z_][A-Za-z0-9_]*)/;
  let match;
  while ((match = FN.exec(masked)) !== null) {
    const open = bodyOpen(masked, match.index + 2);
    if (open < 0) continue;
    const close = matchBrace(masked, open);
    if (close < 0) continue;
    const startLine = lineOf(starts, match.index);
    const endLine = lineOf(starts, close);
    const length = endLine - startLine + 1;
    const nameMatch = NAME.exec(masked.slice(match.index, match.index + 256));
    const name = nameMatch ? nameMatch[1] : "<anonymous>";
    if (length > FUNCTION_LIMIT) {
      problems.push(`${where}:${startLine}: ${name} is ${length} lines (max ${FUNCTION_LIMIT})`);
    }
    const body = masked.slice(open + 1, close);
    const complexity =
      1 + countMatches(pattern("decision"), body) + countMatches(pattern("match_arm"), body);
    if (complexity > COMPLEXITY_LIMIT) {
      problems.push(
        `${where}:${startLine}: ${name} complexity ${complexity} (max ${COMPLEXITY_LIMIT})`,
      );
    }
    const depth = maxBraceDepth(body);
    if (depth > DEPTH_LIMIT) {
      problems.push(`${where}:${startLine}: ${name} nesting depth ${depth} (max ${DEPTH_LIMIT})`);
    }
  }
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
if (onlyFile) {
  if (!fs.existsSync(onlyFile)) {
    console.log(`${onlyFile}: no such file`);
    process.exit(1);
  }
  check(onlyFile);
} else {
  for (const root of roots) walk(root);
  walk("tools");
}

if (problems.length === 0) {
  console.log(
    `lint: clean (${maxWidth} chars, no stray comments, ${patterns.length} linear patterns)`,
  );
  process.exit(0);
}
for (const problem of problems) console.log(problem);
console.log(`\nlint: ${problems.length} problem(s)`);
process.exit(1);

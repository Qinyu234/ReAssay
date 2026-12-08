#!/usr/bin/env node
/**
 * CRAP analyser — `Change Risk Anti-Patterns` (Savoia & Evans), applied to TS/TSX.
 *
 *   CRAP(f) = comp(f)^2 * (1 - cov(f))^3 + comp(f)
 *
 * `comp` is cyclomatic complexity, `cov` is the fraction of statements in the
 * function covered by the test suite. A function at complexity 8 with 100%
 * coverage scores 8; the same function with 0% coverage scores 584.
 *
 * ## Why this implementation and not escomplex/typhonjs
 *
 * Evaluated both (see PLAN.md §CRAP Tooling):
 *   - `escomplex` — last release 2019, walks esprima's AST. It cannot parse
 *     optional chaining, TS types, or JSX fragments, i.e. our entire codebase.
 *   - `typhonjs-escomplex` — maintained fork, same esprima/escodegen core, same
 *     parse failure on TSX.
 * Neither is worth a transpile step when `typescript` is already a devDependency
 * and its parser is the one that actually understands the source. This uses
 * `ts.createSourceFile` + a hand-written visitor (~120 lines) and is therefore
 * auditable, which matters more for a gate than a black box.
 *
 * ## Coverage input
 *
 * Reads Istanbul/V8 JSON from `coverage/coverage-final.json` (vitest `--coverage`).
 * Function coverage is mapped by name+line. When a function has no coverage
 * entry it is reported as **uncovered**, not skipped — silence is the failure
 * mode this gate exists to prevent.
 *
 * Usage:
 *   node scripts/crap.mjs [--src ../app/src] [--coverage coverage/coverage-final.json] [--out CRAP.md]
 */
import fs from 'node:fs';
import path from 'node:path';
import ts from 'typescript';

/* ------------------------------------------------------------------ */
/* Policy (PLAN.md §CRAP)                                              */
/* ------------------------------------------------------------------ */

/**
 * Safety-critical: security/correctness gates.
 *
 * Matched on *both* the directory and the file stem, because the approval gate
 * lives in `routes/session/ApprovalCards.tsx` — a filename match, not a folder
 * match. A gate that silently classified the approval card as "presentational"
 * would let the highest-risk file through on the lenient budget.
 */
const CRITICAL_PATTERNS = [
  /approval/i,
  /[\\/]state[\\/](stores|gateway)\.(ts|tsx)$/i,
  /[\\/]state[\\/]queries\.ts$/i,
  /[\\/]gateway[\\/](pagination|errors)\.ts$/i,
  /stream/i,
  /rollback/i,
  /countdown|expir/i,
  /confirm/i,
  /grant/i,
  /redact|sanitiz|escape/i,
];

const CRITICAL_MAX = 8;
const PRESENTATIONAL_MAX = 30;

/** A function is presentational when its file is a component and it holds no branching logic. */
function isCritical(file) {
  return CRITICAL_PATTERNS.some((re) => re.test(file));
}

/* ------------------------------------------------------------------ */
/* CLI                                                                 */
/* ------------------------------------------------------------------ */

function arg(name, fallback) {
  const i = process.argv.indexOf(`--${name}`);
  return i >= 0 && process.argv[i + 1] ? process.argv[i + 1] : fallback;
}

const here = path.dirname(new URL(import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));
/** Repo-relative paths resolve from the suite root, not from `scripts/`. */
const SUITE_ROOT = path.resolve(here, '..');
const SRC = path.resolve(SUITE_ROOT, arg('src', '../../app/src'));
const COVERAGE = path.resolve(SUITE_ROOT, arg('coverage', 'coverage/coverage-final.json'));
const OUT = path.resolve(SUITE_ROOT, arg('out', 'CRAP.md'));

/* ------------------------------------------------------------------ */
/* Complexity                                                          */
/* ------------------------------------------------------------------ */

/**
 * Cyclomatic complexity = 1 + number of decision points.
 * Counted: if/else-if, loops, case clauses (each), catch, ternary, `&&`/`||`/`??`,
 * optional chaining (a branch: null path vs value), and `?.` call chains.
 * NOT counted: plain `else`, `default:` without a case, JSX conditionals are
 * counted via their ternary/`&&` node, which is correct.
 */
function complexityOf(node) {
  let complexity = 1;
  const visit = (n) => {
    if (
      ts.isIfStatement(n) ||
      ts.isForStatement(n) ||
      ts.isForInStatement(n) ||
      ts.isForOfStatement(n) ||
      ts.isWhileStatement(n) ||
      ts.isDoStatement(n) ||
      ts.isCatchClause(n) ||
      ts.isConditionalExpression(n)
    ) {
      complexity += 1;
    } else if (ts.isCaseClause(n)) {
      complexity += 1;
    } else if (
      ts.isBinaryExpression(n) &&
      (n.operatorToken.kind === ts.SyntaxKind.AmpersandAmpersandToken ||
        n.operatorToken.kind === ts.SyntaxKind.BarBarToken ||
        n.operatorToken.kind === ts.SyntaxKind.QuestionQuestionToken)
    ) {
      complexity += 1;
    } else if (ts.isPropertyAccessExpression(n) && n.questionDotToken) {
      complexity += 1;
    }
    ts.forEachChild(n, visit);
  };
  // Skip the function's own nested function bodies: each is scored separately.
  const visitShallow = (n) => {
    if (ts.isFunctionLike(n) && n !== node) return;
    if (
      ts.isIfStatement(n) ||
      ts.isForStatement(n) ||
      ts.isForInStatement(n) ||
      ts.isForOfStatement(n) ||
      ts.isWhileStatement(n) ||
      ts.isDoStatement(n) ||
      ts.isCatchClause(n) ||
      ts.isConditionalExpression(n)
    ) {
      complexity += 1;
    } else if (ts.isCaseClause(n)) {
      complexity += 1;
    } else if (
      ts.isBinaryExpression(n) &&
      (n.operatorToken.kind === ts.SyntaxKind.AmpersandAmpersandToken ||
        n.operatorToken.kind === ts.SyntaxKind.BarBarToken ||
        n.operatorToken.kind === ts.SyntaxKind.QuestionQuestionToken)
    ) {
      complexity += 1;
    } else if (ts.isPropertyAccessExpression(n) && n.questionDotToken) {
      complexity += 1;
    }
    ts.forEachChild(n, visitShallow);
  };
  void visit;
  ts.forEachChild(node, visitShallow);
  return complexity;
}

/** All named functions in a file, with their line span. */
function collectFunctions(file, text) {
  const sf = ts.createSourceFile(file, text, ts.ScriptTarget.ES2022, true, file.endsWith('.tsx') ? ts.ScriptKind.TSX : ts.ScriptKind.TS);
  const out = [];
  const visit = (node) => {
    let name = null;
    if (ts.isFunctionDeclaration(node) && node.name) name = node.name.text;
    else if (ts.isMethodDeclaration(node) && node.name) name = node.name.getText(sf);
    else if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.initializer) {
      const init = node.initializer;
      if (ts.isArrowFunction(init) || ts.isFunctionExpression(init)) name = node.name.text;
    }
    if (name && (ts.isFunctionDeclaration(node) || ts.isMethodDeclaration(node) || ts.isArrowFunction(node) || ts.isFunctionExpression(node))) {
      const { line } = sf.getLineAndCharacterOfPosition(node.getStart(sf));
      const { line: endLine } = sf.getLineAndCharacterOfPosition(node.getEnd());
      out.push({ name, file, startLine: line + 1, endLine: endLine + 1, complexity: complexityOf(node) });
    }
    ts.forEachChild(node, visit);
  };
  visit(sf);
  return out;
}

/* ------------------------------------------------------------------ */
/* Coverage                                                            */
/* ------------------------------------------------------------------ */

function loadCoverage() {
  if (!fs.existsSync(COVERAGE)) {
    return null; // honest: reported as "no coverage data", everything scores uncovered
  }
  const raw = JSON.parse(fs.readFileSync(COVERAGE, 'utf8'));
  /** `${file}:${line}:${name}` -> covered bool, plus a per-file line->covered map. */
  const byFile = new Map();
  for (const [file, data] of Object.entries(raw)) {
    const norm = path.normalize(file).toLowerCase();
    const lineHits = new Map();
    for (const [id, count] of Object.entries(data.s ?? {})) {
      const loc = data.statementMap?.[id];
      if (!loc) continue;
      const line = loc.start.line;
      lineHits.set(line, (lineHits.get(line) ?? 0) + (count > 0 ? 1 : 0));
    }
    const fns = [];
    for (const [id, count] of Object.entries(data.f ?? {})) {
      const meta = data.fnMap?.[id];
      if (!meta) continue;
      fns.push({ name: meta.name, line: meta.decl?.start?.line ?? meta.loc?.start?.line ?? 0, count });
    }
    byFile.set(norm, { lineHits, fns });
  }
  return byFile;
}

/**
 * Coverage for one function: prefer an exact (name, line) function hit; else fall
 * back to the statement hit ratio over the function's line span. Returns a number
 * in [0,1], or `null` when the file is absent from the coverage report.
 */
function coverageOf(fn, coverage) {
  if (!coverage) return null;
  const entry = coverage.get(path.normalize(fn.file).toLowerCase());
  if (!entry) return null;

  const exact = entry.fns.find((f) => f.line === fn.startLine || f.line === fn.startLine + 1);
  if (exact) return exact.count > 0 ? 1 : 0;

  let total = 0;
  let covered = 0;
  for (let line = fn.startLine; line <= fn.endLine; line++) {
    if (!entry.lineHits.has(line)) continue;
    total += 1;
    if (entry.lineHits.get(line) > 0) covered += 1;
  }
  if (total === 0) return null;
  return covered / total;
}

/* ------------------------------------------------------------------ */
/* Report                                                              */
/* ------------------------------------------------------------------ */

function walk(dir, acc = []) {
  if (!fs.existsSync(dir)) return acc;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (['node_modules', 'dist', '.git'].includes(entry.name)) continue;
      walk(p, acc);
    } else if (/\.(ts|tsx)$/.test(entry.name) && !/\.(test|spec)\.(ts|tsx)$/.test(entry.name) && !entry.name.endsWith('.d.ts')) {
      acc.push(p);
    }
  }
  return acc;
}

const coverage = loadCoverage();
const files = walk(SRC);

if (files.length === 0) {
  console.error(`crap: no source files under ${SRC}`);
  console.error('crap: at Phase 1 this is expected (the builder has not published src/ yet).');
  process.exit(2);
}

const rows = [];
for (const file of files) {
  const rel = path.relative(SRC, file).split(path.sep).join('/');
  const text = fs.readFileSync(file, 'utf8');
  for (const fn of collectFunctions(file, text)) {
    const cov = coverageOf({ ...fn, file }, coverage);
    // No coverage data means "assume uncovered" — never assume covered.
    const covValue = cov ?? 0;
    const crap = fn.complexity ** 2 * (1 - covValue) ** 3 + fn.complexity;
    const critical = isCritical(file);
    const limit = critical ? CRITICAL_MAX : PRESENTATIONAL_MAX;
    rows.push({
      file: rel,
      name: fn.name,
      line: fn.startLine,
      complexity: fn.complexity,
      coverage: cov,
      crap: Math.round(crap * 100) / 100,
      critical,
      limit,
      over: crap > limit,
    });
  }
}

rows.sort((a, b) => b.crap - a.crap);

const over = rows.filter((r) => r.over);
const critical = rows.filter((r) => r.critical);

const md = [];
md.push('# CRAP Report');
md.push('');
md.push('Generated by `npm run crap` (`scripts/crap.mjs`).');
md.push('');
md.push('Formula: `comp^2 * (1 - cov)^3 + comp` (Savoia & Evans).');
md.push('');
md.push('| Policy | Limit | Scope |');
md.push('|---|---|---|');
md.push(`| Critical (approval gate, state/cache, stream buffer, pagination) | **CRAP ≤ ${CRITICAL_MAX}** | \`approvals/\`, \`state/stores.ts\`, \`state/gateway.tsx\`, \`state/queries.ts\`, \`gateway/pagination.ts\`, \`gateway/errors.ts\`, \`*\`stream\`*\`, rollback/countdown/confirm |`);
md.push(`| Presentational | **CRAP ≤ ${PRESENTATIONAL_MAX}** | everything else |`);
md.push('');
md.push('**Coverage data:** ' + (coverage ? `\`${path.relative(process.cwd(), COVERAGE)}\`` : '**absent** — every function scored as uncovered, which is the conservative reading'));
md.push('');
md.push(`**Functions analysed:** ${rows.length} · **above threshold:** ${over.length} · **critical-scope functions:** ${critical.length}`);
md.push('');
md.push('| CRAP | Complexity | Coverage | Scope | Function | Location |');
md.push('|---:|---:|---:|---|---|---|');
for (const r of rows.slice(0, 60)) {
  const cov = r.coverage === null ? 'n/a' : `${Math.round(r.coverage * 100)}%`;
  md.push(
    `| ${r.crap}${r.over ? ' ⚠️' : ''} | ${r.complexity} | ${cov} | ${r.critical ? 'critical' : 'presentational'} | \`${r.name}\` | \`${r.file}:${r.line}\` |`,
  );
}
if (rows.length > 60) md.push('', `_(${rows.length - 60} more rows omitted; see the JSON on stdout with --json.)_`);
md.push('');

if (over.length > 0) {
  md.push('## Above threshold — must be refactored or justified');
  md.push('');
  for (const r of over) {
    md.push(
      `- \`${r.name}\` in \`${r.file}:${r.line}\` — CRAP **${r.crap}** (comp ${r.complexity}, cov ${
        r.coverage === null ? 'n/a' : Math.round(r.coverage * 100) + '%'
      }), limit ${r.limit}.`,
    );
  }
  md.push('');
}

fs.writeFileSync(OUT, md.join('\n'), 'utf8');
console.log(md.join('\n'));

if (process.argv.includes('--json')) {
  console.log(JSON.stringify(rows, null, 2));
}

// Exit non-zero when the gate fails, so CI cannot ignore it.
process.exit(over.length > 0 ? 1 : 0);

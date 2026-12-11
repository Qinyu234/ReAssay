// Single gate entry point.
//
//   node tools/gates.mjs [--only <gate>]
//
// Gates run in this order: fmt, lint, clippy, test, fuzz, mutants, crap.
// Each gate prints exactly one line: PASS, FAIL, or NOT_RUN <reason>. A missing
// binary or path is NOT_RUN, never a silent skip. Any FAIL or NOT_RUN exits 1.

import fs from "node:fs";
import path from "node:path";
import { spawnSync } from "node:child_process";

const GATES = ["fmt", "lint", "clippy", "test", "fuzz", "mutants", "crap"];

const args = process.argv.slice(2);
const onlyFlag = args.indexOf("--only");
const only = onlyFlag >= 0 ? args[onlyFlag + 1] : null;

function works(command, commandArgs) {
  const result = spawnSync(command, commandArgs, { stdio: "ignore" });
  return !result.error && result.status === 0;
}

function run(command, commandArgs, cwd) {
  const result = spawnSync(command, commandArgs, {
    cwd,
    stdio: "ignore",
    env: process.env,
  });
  if (result.error) return { status: null, missing: result.error.code === "ENOENT" };
  return { status: result.status, missing: false };
}

const pass = { status: "PASS" };
const fail = { status: "FAIL" };
const notRun = (reason) => ({ status: "NOT_RUN", reason });

function gateFmt() {
  if (!works("cargo", ["--version"])) return notRun("cargo not found");
  if (!works("cargo", ["fmt", "--version"])) return notRun("cargo-fmt unavailable");
  const result = run("cargo", ["fmt", "--all", "--", "--check"]);
  if (result.missing) return notRun("cargo not found");
  return result.status === 0 ? pass : fail;
}

function gateLint() {
  if (!fs.existsSync("tools/lint.mjs")) return notRun("tools/lint.mjs missing");
  if (!works("node", ["--version"])) return notRun("node not found");
  const result = run("node", ["tools/lint.mjs"]);
  if (result.missing) return notRun("node not found");
  return result.status === 0 ? pass : fail;
}

function gateClippy() {
  if (!works("cargo", ["--version"])) return notRun("cargo not found");
  if (!works("cargo", ["clippy", "--version"])) return notRun("cargo-clippy unavailable");
  const result = run("cargo", ["clippy", "--workspace", "--all-targets"]);
  if (result.missing) return notRun("cargo not found");
  return result.status === 0 ? pass : fail;
}

function gateTest() {
  if (!works("cargo", ["--version"])) return notRun("cargo not found");
  if (args.includes("--sized")) {
    const generated = run("node", ["tools/test-size.mjs"]);
    if (generated.missing) return notRun("node not found");
    if (generated.status !== 0) return fail;
    const result = run("node", ["tools/run-sized-tests.mjs"]);
    if (result.missing) return notRun("node not found");
    return result.status === 0 ? pass : fail;
  }
  const result = run("cargo", ["test", "--workspace"]);
  if (result.missing) return notRun("cargo not found");
  return result.status === 0 ? pass : fail;
}

function gateFuzz() {
  const root = path.join("fuzz", "fuzz_targets");
  if (!fs.existsSync(root)) return notRun(`${root.replace(/\\/g, "/")} missing`);
  const targets = fs
    .readdirSync(root)
    .filter((name) => name.endsWith(".rs"))
    .map((name) => path.basename(name, ".rs"))
    .sort();
  if (targets.length === 0) return notRun("no fuzz targets");
  const corpusRoot = path.join("fuzz", "corpus");
  for (const target of targets) {
    const corpus = path.join(corpusRoot, target);
    if (!fs.existsSync(corpus)) return notRun(`${corpus.replace(/\\/g, "/")} missing`);
  }
  if (!works("cargo", ["--version"])) return notRun("cargo not found");
  if (!works("cargo", ["+nightly", "fuzz", "--version"])) {
    return notRun("cargo +nightly fuzz unavailable");
  }
  for (const target of targets) {
    const result = run(
      "cargo",
      ["+nightly", "fuzz", "run", target, "--", "-max_total_time=30"],
      "fuzz",
    );
    if (result.missing) return notRun("cargo not found");
    if (result.status !== 0) return fail;
  }
  return pass;
}

function gateMutants() {
  if (!works("cargo", ["--version"])) return notRun("cargo not found");
  if (!works("cargo", ["mutants", "--version"])) return notRun("cargo-mutants unavailable");
  const result = run("cargo", ["mutants", "--workspace"]);
  if (result.missing) return notRun("cargo not found");
  return result.status === 0 ? pass : fail;
}

function gateCrap() {
  if (!fs.existsSync("tools/crap.mjs")) return notRun("tools/crap.mjs missing");
  if (!works("cargo", ["--version"])) return notRun("cargo not found");
  if (!works("cargo", ["llvm-cov", "--version"])) return notRun("cargo-llvm-cov unavailable");
  const coverage = run("cargo", [
    "llvm-cov",
    "--workspace",
    "--lcov",
    "--output-path",
    "cov.lcov",
  ]);
  if (coverage.missing) return notRun("cargo not found");
  if (coverage.status !== 0) return fail;
  if (!fs.existsSync("cov.lcov")) return notRun("cov.lcov was not produced");
  if (!works("node", ["--version"])) return notRun("node not found");
  const result = run("node", ["tools/crap.mjs", "cov.lcov", "--threshold", "12"]);
  if (result.missing) return notRun("node not found");
  return result.status === 0 ? pass : fail;
}

const RUNNERS = {
  fmt: gateFmt,
  lint: gateLint,
  clippy: gateClippy,
  test: gateTest,
  fuzz: gateFuzz,
  mutants: gateMutants,
  crap: gateCrap,
};

let selected = GATES;
if (only) {
  if (!RUNNERS[only]) {
    console.log(`NOT_RUN ${only} unknown gate`);
    console.log(`gates are ${GATES.join(", ")}`);
    process.exit(1);
  }
  selected = [only];
}

let failed = false;
for (const name of selected) {
  const outcome = RUNNERS[name]();
  const suffix = outcome.reason ? ` ${outcome.reason}` : "";
  console.log(`${outcome.status} ${name}${suffix}`);
  if (outcome.status !== "PASS") failed = true;
}
process.exit(failed ? 1 : 0);

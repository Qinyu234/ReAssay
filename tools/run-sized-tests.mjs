import { spawnSync } from "node:child_process";
import fs from "node:fs";

const reportPath = "docs/engineering/test_size_report.md";
if (!fs.existsSync(reportPath)) {
  console.error("test-sized: run node tools/test-size.mjs first");
  process.exit(2);
}

const args = process.argv.slice(2);
const onlyFlag = args.indexOf("--only");
const only = onlyFlag >= 0 ? args[onlyFlag + 1] : null;
const timeoutFlag = args.indexOf("--timeout-ms");
const timeoutOverride = timeoutFlag >= 0 ? Number(args[timeoutFlag + 1]) : null;
if (timeoutOverride !== null && (!Number.isInteger(timeoutOverride) || timeoutOverride < 1)) {
  console.error("test-sized: --timeout-ms must be a positive integer");
  process.exit(2);
}
const report = fs.readFileSync(reportPath, "utf8");
const tests = [];
for (const line of report.split(/\r?\n/)) {
  const name = /^\| `([^`]+)` \|/.exec(line)?.[1];
  if (!name || !name.includes("::")) continue;
  const classification = /\| (Small|Medium|Large) \|/.exec(line)?.[1];
  const seconds = /\| (\d+)s \|\s*$/.exec(line)?.[1];
  if (!classification || !seconds) continue;
  tests.push({ name, filter: name.split("::").pop(), timeout: Number(seconds) * 1000 });
}

const selected = only
  ? tests.filter((test) => test.name.includes(only) || test.filter?.includes(only))
  : tests;
if (selected.length === 0) {
  console.error(`test-sized: no test selected${only ? ` by ${only}` : ""}`);
  process.exit(2);
}

for (const test of selected) {
  const timeout = timeoutOverride ?? test.timeout;
  const result = spawnSync("cargo", ["test", "--workspace", test.filter ?? ""], {
    timeout,
    killSignal: "SIGKILL",
    stdio: "inherit",
  });
  if (result.error || result.status !== 0) {
    const timedOut = result.error?.code === "ETIMEDOUT";
    console.error(
      `test-sized: FAIL ${test.name} timeout=${timeout}ms${timedOut ? " (timed out)" : ""}${
        result.error ? ` ${result.error.message}` : ` status=${result.status}`
      }`,
    );
    process.exit(1);
  }
  console.log(`test-sized: PASS ${test.name} timeout=${timeout}ms`);
}

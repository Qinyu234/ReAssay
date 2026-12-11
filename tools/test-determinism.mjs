// E5 enforcement: every determinism/round-trip claim is inventoried.
//
//   node tools/test-determinism.mjs
//
// The scan lives in tools/scan.mjs so there is one detector. This wrapper turns
// that report into a gate: an uninventoried determinism claim exits 1.

import { spawnSync } from "node:child_process";

const result = spawnSync("node", ["tools/scan.mjs", "--only", "determinism"], {
  encoding: "utf8",
});

if (result.error) {
  console.error(`test-determinism: could not run scan: ${result.error.message}`);
  process.exit(2);
}

const lines = String(result.stdout).split(/\r?\n/).filter(Boolean);
const header = lines.find((line) => line.startsWith("determinism inventory gaps "));
if (!header) {
  console.error("test-determinism: scan did not report a gap count");
  process.exit(2);
}
const count = Number(header.slice("determinism inventory gaps ".length));
if (!Number.isInteger(count) || count < 0) {
  console.error(`test-determinism: unreadable count in ${JSON.stringify(header)}`);
  process.exit(2);
}
if (count !== 0) {
  for (const line of lines.slice(1)) console.error(line);
  console.error(`test-determinism: ${count} uninventoried claim(s)`);
  process.exit(1);
}
console.log("test-determinism: clean");
process.exit(0);

// E10 enforcement: no test performs an outbound network call.
//
//   node tools/test-outbound.mjs
//
// The scan lives in tools/scan.mjs so there is one detector. This wrapper turns
// that report into a gate: a non-zero finding exits 1. Local loopback test
// servers are permitted and are not findings.

import { spawnSync } from "node:child_process";

const result = spawnSync("node", ["tools/scan.mjs", "--only", "outbound"], {
  encoding: "utf8",
});

if (result.error) {
  console.error(`test-outbound: could not run scan: ${result.error.message}`);
  process.exit(2);
}

const lines = String(result.stdout).split(/\r?\n/).filter(Boolean);
const header = lines.find((line) => line.startsWith("outbound test network "));
if (!header) {
  console.error("test-outbound: scan did not report an outbound count");
  process.exit(2);
}
const count = Number(header.slice("outbound test network ".length));
if (!Number.isInteger(count) || count < 0) {
  console.error(`test-outbound: unreadable count in ${JSON.stringify(header)}`);
  process.exit(2);
}
if (count !== 0) {
  for (const line of lines.slice(1)) console.error(line);
  console.error(`test-outbound: ${count} outbound test finding(s)`);
  process.exit(1);
}
console.log("test-outbound: clean");
process.exit(0);

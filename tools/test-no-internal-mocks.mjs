import { spawnSync } from "node:child_process";

const result = spawnSync("node", ["tools/scan.mjs", "--only", "mocks"], { encoding: "utf8" });
if (result.error || result.status !== 0) {
  console.error(result.error?.message ?? result.stderr ?? "test-no-internal-mocks: scan failed");
  process.exit(2);
}
const lines = result.stdout.split(/\r?\n/);
const production = Number(lines.find((line) => line.startsWith("mocks production "))?.slice(17));
const test = Number(lines.find((line) => line.startsWith("mocks test "))?.slice(11));
if (!Number.isInteger(production) || !Number.isInteger(test)) {
  console.error("test-no-internal-mocks: could not read scan counts");
  process.exit(2);
}
if (production !== 0 || test !== 0) {
  console.error(lines.join("\n"));
  console.error("test-no-internal-mocks: prohibited mock/fake/stub constructs found");
  process.exit(1);
}
console.log("test-no-internal-mocks: clean");

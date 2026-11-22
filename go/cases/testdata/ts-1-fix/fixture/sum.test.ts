import { test } from "node:test";
import assert from "node:assert/strict";

import { sum } from "./sum.ts";

test("空数组是 0", () => {
  assert.equal(sum([]), 0);
});

test("三个数都要算进去", () => {
  assert.equal(sum([1, 2, 3]), 6);
});

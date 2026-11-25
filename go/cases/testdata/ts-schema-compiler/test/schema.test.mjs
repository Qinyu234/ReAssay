import assert from "node:assert/strict";
import test from "node:test";

import { compile, compileAll, DslError } from "../src/compiler.mjs";

const addressSchema = `
schema Address {
  string zip required pattern="^[0-9]{5}$"
  string label default="home"
}
`;

const userSchema = `
schema User {
  string name required minLength=2 maxLength=40
  integer age required min=0 max=130
  boolean active default=true
  string? nickname
  list<Address> addresses required
}
`;

test("compiles nested schemas and preserves valid input", () => {
  const schemas = compileAll(`${addressSchema}\n${userSchema}`);
  assert.deepEqual([...schemas.keys()], ["Address", "User"]);
  const user = schemas.get("User");
  const value = user.parse('{"name":"Ada","age":36,"addresses":[{"zip":"12345"}]}');
  assert.deepEqual(user.check(value), []);
  assert.deepEqual(user.validate(value), { ok: true, value });
  assert.equal(value.addresses[0].label, undefined);
});

test("reports stable nested type and constraint issues", () => {
  const schemas = compileAll(`${addressSchema}\n${userSchema}`);
  const result = schemas.get("User").validate({
    name: "Ada",
    age: 36,
    addresses: [{ zip: "bad" }],
  });
  assert.equal(result.ok, false);
  assert.deepEqual(result.issues, [{ path: "$.addresses[0].zip", message: 'must match ^[0-9]{5}$' }]);
  assert.throws(() => compileAll(userSchema), /unknown schema Address/);
});

test("validates ranges, patterns, required fields, and unknown keys", () => {
  const schemas = compileAll(`${addressSchema}\n${userSchema}`);
  const result = schemas.get("User").validate({
    name: "A",
    age: 131,
    active: "yes",
    addresses: [{ zip: "bad", extra: 1 }],
    unexpected: true,
  });
  assert.equal(result.ok, false);
  assert.deepEqual(result.issues.map((issue) => issue.path), [
    "$.active",
    "$.age",
    "$.addresses[0].extra",
    "$.addresses[0].zip",
    "$.name",
    "$.unexpected",
  ]);
});

test("checker rejects duplicate and cyclic definitions", () => {
  assert.throws(() => compile("schema A { string x } schema A { string y }"), DslError);
  assert.throws(() => compile("schema A { A child }"), /cyclic schema reference/);
  assert.throws(() => compile("schema A { Missing child }"), /unknown schema Missing/);
  assert.throws(() => compile("schema A { string x }"), (error) => error instanceof DslError && error.name === "DslError");
});

test("checker rejects invalid constraints and defaults", () => {
  assert.throws(() => compile("schema A { number x min=5 max=1 }"), /min greater than max/);
  assert.throws(() => compile("schema A { string x min=1 }"), /numeric constraint/);
  assert.throws(() => compile("schema A { string x pattern=\"[\" }"), /invalid pattern/);
  assert.throws(() => compile("schema A { integer x default=1.5 }"), /expected integer/);
});

test("parser reports malformed token positions", () => {
  assert.throws(() => compile("schema A {\n string x\n"), /line 3, column 1/);
  assert.throws(() => compile("schema A { string x @ }"), /unexpected character/);
  assert.throws(() => compile(""), /schema source is empty/);
  assert.throws(() => compile(`${addressSchema}\n${userSchema}`), /exactly one schema/);
});
